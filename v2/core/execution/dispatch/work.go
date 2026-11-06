package dispatch

import (
	"context"
	"fmt"
	"time"

	"autogov1/v2/core/execution"
	"autogov1/v2/core/identity/access"
	"autogov1/v2/core/workflow/engine"
)

// WorkJob 是服务端注册的同步执行单元，复用设备队列、运行日志与取消。
// Run 必须传播 ctx 和 gate 错误；凭据只存在闭包中，不进入返回值或持久记录。
type WorkJob struct {
	Recovery                    *RecoverableWork
	Snapshot                    *execution.Snapshot
	DeviceID, MaterialID, Title string
	Steps                       int
	Run                         func(context.Context, flows.Gate) (execution.Outcome, error)
}

func (q *Queue) SubmitWorkForKey(actor perm.Identity, resolve func(string) (string, string), name string, work []WorkJob, key, fingerprint string) (*Batch, error) {
	jobs := make([]Job, 0, len(work))
	for _, input := range work {
		var err error
		input, err = q.bindRegisteredWork(input)
		if err != nil {
			return nil, err
		}
		if input.Run == nil || input.Steps < 1 {
			return nil, fmt.Errorf("后台任务缺少执行器或有效步数")
		}
		copy := input
		jobs = append(jobs, Job{DeviceID: copy.DeviceID, MaterialID: copy.MaterialID, Title: copy.Title, work: &copy})
	}
	if fingerprint == "" {
		return nil, fmt.Errorf("后台任务必须提供稳定请求摘要")
	}
	return q.SubmitForKey(actor, resolve, name, jobs, key, fingerprint)
}

func (q *Queue) runWork(it *Item) error {
	gate := func(step, total int) error {
		if err := it.ctx.Err(); err != nil {
			return err
		}
		if it.canExecute != nil && !it.canExecute(it.DeviceID) {
			return fmt.Errorf("设备授权已变化")
		}
		if flows.AuthorizeRun != nil {
			if err := flows.AuthorizeRun(it.ctx, it.DeviceID); err != nil {
				return err
			}
		}
		if total != it.Steps || step < 0 || step > total {
			return fmt.Errorf("后台任务进度无效")
		}
		if err := q.record(it, execution.Running, step); err != nil {
			return err
		}
		q.mu.Lock()
		it.Step = step
		q.mu.Unlock()
		q.changed()
		return nil
	}
	if err := gate(0, it.Steps); err != nil {
		return err
	}
	outcome, err := it.work.Run(it.ctx, gate)
	q.mu.Lock()
	it.Outcome = &outcome
	q.mu.Unlock()
	return err
}

// CancelDeviceRequests 在人工接管时取消当前租户该设备的排队及执行项，终态由执行器退出后保存。
func (q *Queue) CancelDeviceRequests(actor perm.Identity, resolve func(string) (string, string), device string) error {
	if resolve == nil || !actor.Can(perm.DeviceControl) {
		return fmt.Errorf("无权取消设备任务")
	}
	tenant, group := resolve(device)
	if tenant != actor.TenantID || !actor.CanTouchDevice(tenant, group) {
		return fmt.Errorf("设备不存在或无权访问")
	}
	_, durable := q.Journal.(execution.DurableDispatchStore)
	if store, ok := q.Journal.(execution.DurableDispatchStore); ok {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		err := store.CancelDispatchesForDevice(ctx, tenant, device, "tenant:"+actor.TenantID+":"+actor.UserID)
		cancel()
		if err != nil {
			return fmt.Errorf("设备任务取消记录保存失败: %w", err)
		}
	}
	q.mu.Lock()
	for _, batch := range q.batches {
		if batch.TenantID != actor.TenantID {
			continue
		}
		for _, it := range batch.Items {
			if it.DeviceID == device && (it.State == Waiting || it.State == Working || it.State == Suspended) {
				if !durable && q.Journal != nil {
					state := execution.Canceling
					if it.State != Working {
						state = execution.Canceled
					}
					if err := q.record(it, state, it.Step); err != nil {
						q.mu.Unlock()
						return err
					}
				}
				it.canceled = true
				q.finishPendingCancel(it)
				if it.cancel != nil {
					it.cancel()
				}
			}
		}
	}
	q.mu.Unlock()
	q.changed()
	return nil
}
