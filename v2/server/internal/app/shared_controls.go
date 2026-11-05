package app

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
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
	// failures 是连续续期失败次数。一次数据库抖动就把设备隔离、并把用户正在按的
	// 动作取消掉,是实测过的故障形态;只有连续失败到阈值才认定租约真的丢了。
	failures int
}

// controlRenewFailures 连续续期失败多少次才判定租约丢失。3 次约等于 3 秒,
// 足够扛过一次抖动,又不至于让过期租约长期被当成有效。
const controlRenewFailures = 3

// controlLeasePrepareTimeout 认领租约这次数据库写的独立上限。
const controlLeasePrepareTimeout = 5 * time.Second

var sharedControls = struct {
	sync.Mutex
	entries map[string]*sharedControl
	owner   string
}{entries: map[string]*sharedControl{}, owner: "control-worker-" + rand.Text()}

// ensureSharedControl 用准备通道合并同一会话的并发认领，数据库调用期间不持有进程全局锁。
func ensureSharedControl(ctx context.Context, session devices.ControlSession) (context.Context, error) {
	// 【凭据登记不被业务取消打断】认领租约是"落一个事实"的写操作,不是可取消的业务动作。
	// 实测故障:调用方的 ctx 在准备阶段被取消,租约没登记、命令也没发出,而错误只有一个
	// context canceled —— 排查时完全看不出是"凭据没准备好"还是"命令发失败"。
	// 这里给它独立的超时边界:取消只决定"还要不要发命令",由后续发送阶段检查。
	workCtx, cancelWork := context.WithTimeout(context.WithoutCancel(ctx), controlLeasePrepareTimeout)
	defer cancelWork()

	sharedControls.Lock()
	entry := sharedControls.entries[session.ID]
	create := entry == nil
	if create {
		entry = &sharedControl{ready: make(chan struct{})}
		sharedControls.entries[session.ID] = entry
	}
	sharedControls.Unlock()
	if create {
		// 【设备忙时短暂等待,不要立刻失败】。人工在控制台上点一下,会话会持有设备
		// 约 2 秒(空闲宽限)+ 最多 1 秒(回收线程周期)。这段时间里 AI/工具来抢,
		// 原来直接报"派发执行权正在使用"结束 —— 表现就是"经常一发起就失败",
		// 而设备其实一秒后就空了。这里按 200ms 退避重试,最多等到的边界由 workCtx 定。
		var lease execution.DispatchLease
		var err error
		for attempt := 0; ; attempt++ {
			lease, err = db.AcquireControlLease(workCtx, session.TenantID, session.DeviceID, sharedControls.owner, session.ID)
			if err == nil || !errors.Is(err, execution.ErrDispatchBusy) {
				break
			}
			if attempt >= 25 { // 25 * 200ms ≈ 5s,和 workCtx 上限对齐
				break
			}
			select {
			case <-workCtx.Done():
			case <-time.After(200 * time.Millisecond):
			}
			if workCtx.Err() != nil {
				break
			}
		}
		sharedControls.Lock()
		entry.lease, entry.err, entry.lastRenew = lease, err, time.Now()
		close(entry.ready)
		if err != nil && sharedControls.entries[session.ID] == entry {
			delete(sharedControls.entries, session.ID)
		}
		sharedControls.Unlock()
	}
	select {
	case <-workCtx.Done():
		return nil, fmt.Errorf("设备写入凭据准备超时: %w", workCtx.Err())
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
	if lease, ok := execution.DispatchLeaseFromContext(ctx); ok {
		if lease.TenantID != tenant || lease.DeviceID != device {
			return execution.ErrDispatchLeaseLost
		}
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
					lost := false
					sharedControls.Lock()
					if sharedControls.entries[item.id] == item.entry {
						switch {
						case item.release:
							delete(sharedControls.entries, item.id)
						case err != nil:
							// 续期失败只记账,不立刻判死:一次抖动不该让设备被隔离、
							// 更不该把用户正在按的动作取消掉(那会表现为"点了没反应",
							// 且只有一个 context canceled 可查)。
							item.entry.failures++
							if item.entry.failures >= controlRenewFailures {
								item.entry.lost = true
								lost = true
							}
						default:
							item.entry.failures = 0
							item.entry.lastRenew = time.Now()
						}
					}
					sharedControls.Unlock()
					if requested && !item.release {
						// 明确的取消请求(操作者点了停止)才掐断会话。
						h.Controls.CancelSession(item.lease.DeviceID, item.id)
					}
					if lost {
						// 租约确实丢了:只让后续写命令拿到明确错误,不隔离设备、
						// 不取消在途命令 —— 已经发出去的写持有栅栏,让它自己收敛。
						h.Logf(item.lease.DeviceID, "warn", "设备控制凭据已失效，后续操作需要重新连接后再试")
					}
				}(item)
			}
			workers.Wait()
		}
	}()
	return done
}
