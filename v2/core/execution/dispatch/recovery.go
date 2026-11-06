package dispatch

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"time"

	"autogov1/v2/core/execution"
	"autogov1/v2/core/operation"
)

// StartRecovery 恢复未开始任务和已经持久挂起的等待节点，活跃副作用不自动重放。
// 在线设备轮转查询，离线设备积压不能挡住其他设备；关闭时由调用方取消 ctx 并等待返回通道。
func (q *Queue) StartRecovery(ctx context.Context) <-chan struct{} {
	done := make(chan struct{})
	go func() {
		defer close(done)
		ticker := time.NewTicker(2 * time.Second)
		defer ticker.Stop()
		cursor := 0
		for {
			if ctx.Err() != nil {
				return
			}
			store, ok := q.Journal.(execution.DurableDispatchStore)
			online, lists := q.h.(interface{ OnlineDeviceIDs() []string })
			if ok {
				workCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
				err := store.ReapDispatches(workCtx, 50)
				cancel()
				if err != nil && ctx.Err() == nil && q.OnRecoveryError != nil {
					q.OnRecoveryError(err)
				}
				if lists && err == nil {
					devices := online.OnlineDeviceIDs()
					for i := 0; i < len(devices) && i < 16; i++ {
						device := devices[(cursor+i)%len(devices)]
						workCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
						err := q.recoverDevice(workCtx, store, device)
						cancel()
						if err != nil && ctx.Err() == nil && q.OnRecoveryError != nil {
							q.OnRecoveryError(err)
						}
						if ctx.Err() != nil {
							return
						}
					}
					if len(devices) > 0 {
						cursor = (cursor + 16) % len(devices)
					}
				}
			}
			q.kickPending()
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
			}
		}
	}()
	return done
}

func (q *Queue) recoverDevice(ctx context.Context, store execution.DurableDispatchStore, device string) error {
	items, err := store.PendingDispatches(ctx, q.owner, device, 20)
	if err != nil {
		return err
	}
	for _, saved := range items {
		if saved.Spec.Kind != "workflow" && saved.Spec.Kind != "work" {
			continue
		}
		var job Job
		var registered *WorkJob
		if saved.Spec.Kind == "work" {
			var payload savedWork
			if json.Unmarshal(saved.Spec.Payload, &payload) != nil || payload.DeviceID != saved.Run.DeviceID || payload.Steps != saved.Run.Steps {
				return fmt.Errorf("持久任务信封与运行记录不一致")
			}
			bound, err := q.bindRegisteredWork(WorkJob{DeviceID: payload.DeviceID, MaterialID: payload.MaterialID, Title: payload.Title, Steps: payload.Steps, Recovery: &payload.Descriptor})
			if err != nil {
				return err
			}
			registered = &bound
			job = Job{DeviceID: payload.DeviceID, MaterialID: payload.MaterialID, Title: payload.Title}
		} else if json.Unmarshal(saved.Spec.Payload, &job) != nil || job.DeviceID != saved.Run.DeviceID || len(job.Steps) != saved.Run.Steps {
			return fmt.Errorf("持久流程信封与运行记录不一致")
		}
		// 还原的身份只是执行归属，权限在开始和每一步均由当前授权服务重新核对。
		base := operation.WithPrincipal(context.Background(), saved.Spec.Principal)
		base = execution.WithRun(base, saved.Run.TenantID, saved.Run.ID)
		it := &Item{Revision: job.Revision, tenantID: saved.Run.TenantID, ID: saved.Run.ID, DeviceID: job.DeviceID, MaterialID: job.MaterialID, Title: job.Title, Flow: saved.Run.Flow, State: Waiting, Step: saved.Run.Step, Steps: len(job.Steps), Queued: saved.Run.CreatedAt, steps: job.Steps, params: job.Params}
		if registered != nil {
			it.work = registered
			it.Steps = registered.Steps
		}
		it.ctx, it.cancel = context.WithCancel(base)
		q.mu.Lock()
		known := false
		queued, tenantQueued := q.executing, q.perTenant[it.tenantID]
		for _, list := range q.pending {
			queued += len(list)
			for _, value := range list {
				if value.tenantID == it.tenantID {
					tenantQueued++
				}
			}
		}
		var batch *Batch
		for _, value := range q.batches {
			if value.ID == saved.Run.BatchID && value.TenantID == saved.Run.TenantID {
				batch = value
			}
			for _, value := range value.Items {
				if value.ID == it.ID && value.tenantID == it.tenantID && (value.State == Waiting || value.State == Working) {
					known = true
				}
			}
		}
		// 等待已经计入数据库总容量；优先恢复，避免本机队列被同设备后续任务填满后互相阻塞。
		capacityReached := saved.Run.State != execution.Waiting && (queued >= q.limits.MaxQueued || tenantQueued >= q.limits.MaxTenantQueued)
		if q.closed || known || capacityReached {
			q.mu.Unlock()
			it.cancel()
			continue
		}
		if batch == nil {
			batch = &Batch{TenantID: it.tenantID, ID: saved.Run.BatchID, Flow: it.Flow, Created: it.Queued}
			q.batches = append(q.batches, batch)
		}
		replaced := false
		for i, previous := range batch.Items {
			if previous.ID == it.ID && previous.tenantID == it.tenantID {
				batch.Items[i] = it
				replaced = true
				break
			}
		}
		if !replaced {
			batch.Items = append(batch.Items, it)
		}
		if saved.Run.State == execution.Waiting {
			q.pending[device] = append([]*Item{it}, q.pending[device]...)
		} else {
			q.pending[device] = append(q.pending[device], it)
		}
		q.trimHistory()
		q.mu.Unlock()
		q.changed()
	}
	return nil
}

// claimRun 的 false 返回表示本进程暂不执行；失败领取者不能修改其他实例的运行记录。
func (q *Queue) claimRun(it *Item) (bool, func(), error) {
	store, durable := q.Journal.(execution.DurableDispatchStore)
	if !durable || it.tenantID == "" {
		return true, func() {}, nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	lease, err := store.ClaimDispatch(ctx, it.tenantID, it.ID, q.owner, q.limits.MaxActive, q.limits.MaxTenantActive)
	cancel()
	if err != nil {
		return false, func() {}, err
	}
	q.mu.Lock()
	it.lease = &lease
	parent := execution.WithDispatchLease(it.ctx, lease)
	child, cancelRun := context.WithCancel(parent)
	it.ctx = child
	previous := it.cancel
	it.cancel = func() {
		cancelRun()
		if previous != nil {
			previous()
		}
	}
	q.mu.Unlock()
	stop, done := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(done)
		ticker := time.NewTicker(10 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-stop:
				return
			case <-ticker.C:
				ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
				requested, err := store.RenewDispatch(ctx, lease)
				cancel()
				if err != nil || requested {
					q.mu.Lock()
					if err != nil {
						it.leaseLost = true
					} else {
						it.canceled = true
					}
					q.mu.Unlock()
					cancelRun()
					if err != nil {
						return
					}
				}
			}
		}
	}()
	var once sync.Once
	return true, func() { once.Do(func() { close(stop); <-done }) }, nil
}

func (q *Queue) deferUnclaimed(it *Item, err error) {
	q.mu.Lock()
	canceledBeforeClaim := it.canceled && !q.closed
	delete(q.running, it.DeviceID)
	q.executing--
	q.perTenant[it.tenantID]--
	if q.perTenant[it.tenantID] == 0 {
		delete(q.perTenant, it.tenantID)
	}
	if it.canceled && !q.closed {
		// 领取前已持久取消，不能把数据库中已删除的派发误报为结果未知。
		it.State, it.Err, it.Ended = Canceled, "任务已取消", time.Now().UnixMilli()
		it.work, it.steps, it.params = nil, nil, nil
	} else if q.closed || errors.Is(err, execution.ErrConflict) {
		it.State, it.Err, it.Ended = Interrupted, "任务已在其他实例处理或过期，请查持久记录", time.Now().UnixMilli()
		it.work, it.steps, it.params = nil, nil, nil
		if it.cancel != nil {
			it.cancel()
		}
	} else {
		it.State, it.Started = Waiting, 0
		if errors.Is(err, execution.ErrWorkflowReserved) {
			q.pending[it.DeviceID] = append(q.pending[it.DeviceID], it)
		} else {
			q.pending[it.DeviceID] = append([]*Item{it}, q.pending[it.DeviceID]...)
		}
	}
	q.mu.Unlock()
	q.changed()
	if canceledBeforeClaim {
		q.kickPending()
	}
}
