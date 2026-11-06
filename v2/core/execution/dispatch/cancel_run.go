package dispatch

import (
	"context"
	"fmt"
	"time"

	"autogov1/v2/core/execution"
	perm "autogov1/v2/core/identity/access"
)

// CancelRunFor 同步持久取消与本机等待链；跨实例的执行项由原持有者收到取消后收尾。
// 仅更新数据库会让本机继续领取已删除的派发，误报为执行结果未知。
func (q *Queue) CancelRunFor(ctx context.Context, actor perm.Identity, resolve func(string) (string, string), id string) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if !actor.Can(perm.DeviceControl) || resolve == nil || q.Journal == nil {
		return fmt.Errorf("运行不存在或无权取消")
	}
	run, err := q.Journal.GetRun(ctx, actor.TenantID, id)
	if err != nil {
		return err
	}
	tenant, group := resolve(run.DeviceID)
	if tenant != actor.TenantID || !actor.CanTouchDevice(tenant, group) {
		return fmt.Errorf("运行不存在或无权取消")
	}
	store, ok := q.Journal.(execution.DurableDispatchStore)
	if !ok {
		return execution.ErrNotFound
	}
	q.mu.Lock()
	if err := store.RequestCancelDispatch(ctx, actor.TenantID, id, "tenant:"+actor.TenantID+":"+actor.UserID); err != nil {
		q.mu.Unlock()
		return err
	}
	for _, batch := range q.batches {
		if batch.TenantID != actor.TenantID {
			continue
		}
		for _, item := range batch.Items {
			if item.ID == id && (item.State == Waiting || item.State == Working || item.State == Suspended) {
				item.canceled = true
				q.finishPendingCancel(item)
				if item.cancel != nil {
					item.cancel()
				}
			}
		}
	}
	q.mu.Unlock()
	q.changed()
	return nil
}
