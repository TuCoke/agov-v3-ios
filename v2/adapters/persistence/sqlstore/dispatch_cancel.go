package store

import (
	"context"
	"crypto/rand"

	"autogov1/v2/core/execution"
)

// CancelDispatchesForDevice 在人工接管前记录跨实例取消，不用进程内批次列表推断全局任务。
func (d *DB) CancelDispatchesForDevice(ctx context.Context, tenant, device, actor string) error {
	if tenant == "" || device == "" || actor == "" {
		return execution.ErrConflict
	}
	tx, err := d.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := d.dispatchGuard(ctx, tx); err != nil {
		return err
	}
	rows, err := tx.QueryContext(ctx, `SELECT r.id,r.state,r.step_no FROM execution_runs r JOIN execution_dispatches q ON q.tenant_id=r.tenant_id AND q.run_id=r.id WHERE r.tenant_id=? AND r.device_id=? AND r.state IN ('queued','running','waiting') LIMIT 500`, tenant, device)
	if err != nil {
		return err
	}
	type pending struct {
		id    string
		state execution.State
		step  int
	}
	items := []pending{}
	for rows.Next() {
		var item pending
		if err := rows.Scan(&item.id, &item.state, &item.step); err != nil {
			rows.Close()
			return err
		}
		items = append(items, item)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return err
	}
	for _, item := range items {
		state := execution.Canceling
		if item.state == execution.Queued || item.state == execution.Waiting {
			state = execution.Canceled
		}
		if err := d.transitionRunTx(ctx, tx, tenant, item.id, state, item.step, nil); err != nil {
			return err
		}
		if state == execution.Canceled {
			if _, err := tx.ExecContext(ctx, `DELETE FROM execution_dispatches WHERE tenant_id=? AND run_id=?`, tenant, item.id); err != nil {
				return err
			}
		}
	}
	// 【只取消自动任务的控制租约，不碰控制会话自己的】。
	//
	// 这张表里 run_id 有两种：自动派发的 run(普通 run id)，以及控制会话租约
	// (control:<session>)。人工接管要停的是"跑在设备上的自动任务"，
	// 不能把控制会话自己的租约也标记成取消 —— 那样下一条人工指令进来时
	// checkDispatchAccessTx 会直接拒绝，而错误还是 context.Canceled，
	// 表现为"第一个动作能用、之后全废"，且排查方向完全被带偏(实测)。
	result, err := tx.ExecContext(ctx, `UPDATE execution_device_leases SET cancel_requested=1 WHERE tenant_id=? AND device_id=? AND run_id NOT LIKE 'control:%' AND token<>'' AND cancel_requested=0`, tenant, device)
	if err != nil {
		return err
	}
	changed, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if len(items) > 0 || changed > 0 {
		now, err := d.dispatchNow(ctx, tx)
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO interaction_events(tenant_id,id,actor_id,source,action,target_kind,target_id,run_id,phase,at_ms) VALUES(?,?,?,?,?,?,?,?,?,?)`, tenant, "ev"+rand.Text(), actor, "dispatch", "device.tasks.cancel", "device", device, "", "requested", now); err != nil {
			return err
		}
	}
	return tx.Commit()
}
