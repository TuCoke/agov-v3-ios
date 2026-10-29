package app

import (
	"context"
	"crypto/rand"
	"sync"
	"time"

	"autogov1/v2/core/devices"
	"autogov1/v2/core/execution"
)

type sharedControl struct {
	ready     chan struct{}
	lease     execution.DispatchLease
	err       error
	lost      bool
	lastRenew time.Time
}

var sharedControls = struct {
	sync.Mutex
	entries map[string]*sharedControl
	owner   string
}{entries: map[string]*sharedControl{}, owner: "control-worker-" + rand.Text()}

// ensureSharedControl 用准备通道合并同一会话的并发认领，数据库调用期间不持有进程全局锁。
func ensureSharedControl(ctx context.Context, session devices.ControlSession) (context.Context, error) {
	sharedControls.Lock()
	entry := sharedControls.entries[session.ID]
	create := entry == nil
	if create {
		entry = &sharedControl{ready: make(chan struct{})}
		sharedControls.entries[session.ID] = entry
	}
	sharedControls.Unlock()
	if create {
		lease, err := db.AcquireControlLease(ctx, session.TenantID, session.DeviceID, sharedControls.owner, session.ID)
		sharedControls.Lock()
		entry.lease, entry.err, entry.lastRenew = lease, err, time.Now()
		close(entry.ready)
		if err != nil && sharedControls.entries[session.ID] == entry {
			delete(sharedControls.entries, session.ID)
		}
		sharedControls.Unlock()
	}
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-entry.ready:
	}
	sharedControls.Lock()
	lease, err, lost := entry.lease, entry.err, entry.lost
	sharedControls.Unlock()
	if err != nil {
		return nil, err
	}
	if lost {
		return nil, execution.ErrDispatchLeaseLost
	}
	return execution.WithDispatchLease(ctx, lease), nil
}

func beforeSharedControl(ctx context.Context, tenant, device string) error {
	if _, ok := execution.DispatchLeaseFromContext(ctx); ok {
		return db.CheckDispatchAccess(ctx, device)
	}
	for _, session := range h.Controls.Sessions() {
		if session.DeviceID == device && session.TenantID == tenant {
			controlled, err := ensureSharedControl(ctx, session)
			if err != nil {
				return err
			}
			return db.CheckDispatchAccess(controlled, device)
		}
	}
	return devices.ErrControlBusy
}

// attachSharedControl 只接受真实持有的会话，不能凭 HTTP/WS 参数构造租约上下文。
func attachSharedControl(ctx context.Context, device string) (context.Context, error) {
	if lease, ok := execution.DispatchLeaseFromContext(ctx); ok {
		if lease.DeviceID != device {
			return nil, execution.ErrDispatchLeaseLost
		}
		return ctx, nil
	}
	session, ok := h.Controls.OwnedSession(ctx, device)
	if !ok {
		return nil, devices.ErrControlBusy
	}
	return ensureSharedControl(ctx, session)
}

func startSharedControls(ctx context.Context) <-chan struct{} {
	done := make(chan struct{})
	go func() {
		defer close(done)
		ticker := time.NewTicker(time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
			}
			budgetCtx, budgetCancel := context.WithTimeout(ctx, 3*time.Second)
			budgetErr := db.ReapOperationBudget(budgetCtx, 50)
			budgetCancel()
			if budgetErr != nil && ctx.Err() == nil && dispatchQ.OnRecoveryError != nil {
				dispatchQ.OnRecoveryError(budgetErr)
			}
			active := map[string]bool{}
			for _, session := range h.Controls.Sessions() {
				active[session.ID] = true
			}
			type work struct {
				id      string
				entry   *sharedControl
				lease   execution.DispatchLease
				release bool
			}
			pending := []work{}
			sharedControls.Lock()
			for id, entry := range sharedControls.entries {
				select {
				case <-entry.ready:
				default:
					continue
				}
				if entry.err != nil || entry.lost {
					if !active[id] {
						delete(sharedControls.entries, id)
					}
					continue
				}
				if !active[id] || time.Since(entry.lastRenew) >= 10*time.Second {
					pending = append(pending, work{id, entry, entry.lease, !active[id]})
				}
			}
			sharedControls.Unlock()
			var workers sync.WaitGroup
			slots := make(chan struct{}, 8)
		launch:
			for _, item := range pending {
				select {
				case <-ctx.Done():
					break launch
				case slots <- struct{}{}:
				}
				workers.Add(1)
				go func(item work) {
					defer workers.Done()
					defer func() { <-slots }()
					workCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
					var err error
					var requested bool
					if item.release {
						err = db.ReleaseControlLease(workCtx, item.lease)
					} else {
						requested, err = db.RenewControlLease(workCtx, item.lease)
					}
					cancel()
					sharedControls.Lock()
					if sharedControls.entries[item.id] == item.entry {
						if item.release {
							delete(sharedControls.entries, item.id)
						} else if err != nil {
							item.entry.lost = true
						} else {
							item.entry.lastRenew = time.Now()
						}
					}
					sharedControls.Unlock()
					if requested && !item.release {
						h.Controls.CancelSession(item.lease.DeviceID, item.id)
					}
					if err != nil && !item.release && ctx.Err() == nil {
						h.Controls.Block(item.lease.DeviceID)
						h.Controls.CancelSession(item.lease.DeviceID, item.id)
					}
				}(item)
			}
			workers.Wait()
		}
	}()
	return done
}
