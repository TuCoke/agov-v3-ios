package store

import (
	"context"
	"crypto/rand"
	"database/sql"
	"errors"
	"strings"

	"autogov1/v2/core/devices"
	"autogov1/v2/core/execution"
)

// AcquireControlLease 供普通流程、AI、MCP 和人工会话共享，和派发租约占用同一物理设备槽。
func (d *DB) AcquireControlLease(ctx context.Context, tenant, device, owner, session string) (execution.DispatchLease, error) {
	lease := execution.DispatchLease{}
	if tenant == "" || device == "" || owner == "" || session == "" || len(session) > 80 {
		return lease, execution.ErrConflict
	}
	tx, err := d.db.BeginTx(ctx, nil)
	if err != nil {
		return lease, err
	}
	defer tx.Rollback()
	if err := d.dispatchGuard(ctx, tx); err != nil {
		return lease, err
	}
	if err := d.requireDeviceOwnerTx(ctx, tx, tenant, device); err != nil {
		return lease, err
	}
	if err := d.waitingReservationTx(ctx, tx, device, "", ""); err != nil {
		return lease, err
	}
	now, err := d.dispatchNow(ctx, tx)
	if err != nil {
		return lease, err
	}
	// 【过期租约必须能被接管】。原来这里只看 token 非空就判"忙",不看 lease_until,
	// 结果一个被中断的任务(或崩掉的实例)留下的租约会把设备永久锁死:后来的
	// 控制会话永远拿不到租约、所有写命令都失败,而且没有任何自愈路径 ——
	// 实测就是这样把整台设备卡住的。租约到点即失效,与 token 是否清空无关。
	var previous string
	var previousUntil int64
	err = tx.QueryRowContext(ctx, `SELECT token,lease_until FROM execution_device_leases WHERE device_id=?`, device).Scan(&previous, &previousUntil)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return lease, err
	}
	exists := err == nil
	if previous != "" && previousUntil > now {
		return lease, execution.ErrDispatchBusy
	}
	var hold string
	err = tx.QueryRowContext(ctx, `SELECT state FROM device_execution_holds WHERE device_id=?`, device).Scan(&hold)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return lease, err
	}
	if hold != "" && hold != "released" {
		// 【这里不是"忙"】设备被隔离(上一次写的结果未确认)时,原来返回
		// ErrDispatchBusy,调用方就报"派发执行权正在使用",人以为有别的任务在跑,
		// 实际是设备在等人核对。隔离必须有独立语义,否则排查方向必错。
		return lease, devices.ErrDeviceHeld
	}
	var total, owned int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*),COALESCE(SUM(CASE WHEN tenant_id=? THEN 1 ELSE 0 END),0) FROM execution_device_leases WHERE token<>''`, tenant).Scan(&total, &owned); err != nil {
		return lease, err
	}
	if total >= 32 || owned >= 8 {
		return lease, execution.ErrDispatchCapacity
	}
	tracked := ""
	if run, ok := execution.RunFromContext(ctx); ok && run.TenantID == tenant {
		tracked = run.RunID
	}
	lease = execution.DispatchLease{TrackedRunID: tracked, TenantID: tenant, DeviceID: device, RunID: "control:" + session, Owner: owner, Token: "cl" + rand.Text(), Until: now + 45000}
	if exists {
		_, err = tx.ExecContext(ctx, `UPDATE execution_device_leases SET tenant_id=?,run_id=?,owner=?,token=?,lease_until=?,cancel_requested=0,tracked_run_id=? WHERE device_id=?`, tenant, lease.RunID, owner, lease.Token, lease.Until, tracked, device)
	} else {
		_, err = tx.ExecContext(ctx, `INSERT INTO execution_device_leases(device_id,tenant_id,run_id,owner,token,lease_until,tracked_run_id) VALUES(?,?,?,?,?,?,?)`, device, tenant, lease.RunID, owner, lease.Token, lease.Until, tracked)
	}
	if err != nil {
		return lease, err
	}
	return lease, tx.Commit()
}

func (d *DB) RenewControlLease(ctx context.Context, lease execution.DispatchLease) (bool, error) {
	if !strings.HasPrefix(lease.RunID, "control:") {
		return false, execution.ErrConflict
	}
	tx, err := d.db.BeginTx(ctx, nil)
	if err != nil {
		return false, err
	}
	defer tx.Rollback()
	if err := d.dispatchGuard(ctx, tx); err != nil {
		return false, err
	}
	now, err := d.dispatchNow(ctx, tx)
	if err != nil {
		return false, err
	}
	result, err := tx.ExecContext(ctx, `UPDATE execution_device_leases SET lease_until=? WHERE device_id=? AND tenant_id=? AND run_id=? AND owner=? AND token=? AND lease_until>?`, now+45000, lease.DeviceID, lease.TenantID, lease.RunID, lease.Owner, lease.Token, now)
	if err != nil {
		return false, err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return false, err
	}
	if n != 1 {
		return false, execution.ErrDispatchLeaseLost
	}
	var requested int
	if err := tx.QueryRowContext(ctx, `SELECT cancel_requested FROM execution_device_leases WHERE device_id=? AND token=?`, lease.DeviceID, lease.Token).Scan(&requested); err != nil {
		return false, err
	}
	return requested != 0, tx.Commit()
}

func (d *DB) ReleaseControlLease(ctx context.Context, lease execution.DispatchLease) error {
	if !strings.HasPrefix(lease.RunID, "control:") {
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
	now, err := d.dispatchNow(ctx, tx)
	if err != nil {
		return err
	}
	result, err := tx.ExecContext(ctx, `UPDATE execution_device_leases SET token='',lease_until=0 WHERE device_id=? AND tenant_id=? AND run_id=? AND owner=? AND token=? AND lease_until>?`, lease.DeviceID, lease.TenantID, lease.RunID, lease.Owner, lease.Token, now)
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if n != 1 {
		return execution.ErrDispatchLeaseLost
	}
	// 控制会话结束（用户退出投屏/关控制台/超时）时，把它留下的锁一起收掉：
	// 会话已经结束，它那条命令的结果再也不会有人来核对。
	if _, err := releaseHoldsForRunTx(ctx, tx, lease.TenantID, lease.RunID, "", "control_end"); err != nil {
		return err
	}
	return tx.Commit()
}

func (d *DB) reapControlLeasesTx(ctx context.Context, tx *sql.Tx, now int64, limit int) error {
	rows, err := tx.QueryContext(ctx, `SELECT device_id,tenant_id,run_id,owner,token,lease_until,tracked_run_id FROM execution_device_leases WHERE run_id LIKE 'control:%' AND token<>'' AND lease_until<=? LIMIT ?`, now, limit)
	if err != nil {
		return err
	}
	items := []execution.DispatchLease{}
	for rows.Next() {
		var value execution.DispatchLease
		if err := rows.Scan(&value.DeviceID, &value.TenantID, &value.RunID, &value.Owner, &value.Token, &value.Until, &value.TrackedRunID); err != nil {
			rows.Close()
			return err
		}
		items = append(items, value)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return err
	}
	for _, lease := range items {
		if lease.TrackedRunID != "" {
			run, err := scanRun(tx.QueryRowContext(ctx, `SELECT `+runColumns+` FROM execution_runs WHERE tenant_id=? AND id=?`, lease.TenantID, lease.TrackedRunID), lease.TenantID)
			if err != nil && !errors.Is(err, execution.ErrNotFound) {
				return err
			}
			if err == nil && !execution.Terminal(run.State) {
				outcome := execution.Outcome{StopReason: "control_lease_expired", SuccessBy: "none"}
				if err := d.transitionRunTx(ctx, tx, lease.TenantID, lease.TrackedRunID, execution.Interrupted, run.Step, &outcome); err != nil {
					return err
				}
			}
		}
		// 【只有"确实有动作在途"才隔离设备】tracked_run_id 为空说明这张租约
		// 只是"某个会话持有设备",没有任何写在途 —— 过期了就只是残留。
		// 原来无条件隔离,后果是一次服务重启(内存里的 worker 没了、DB 租约到期)
		// 就会留下一条 control_lease_lost 隔离,把设备锁死,而且没人知道该核对什么。
		if lease.TrackedRunID != "" {
			if err := d.quarantineDispatchTx(ctx, tx, lease, now); err != nil {
				return err
			}
		}
		if err := d.releaseDispatchTx(ctx, tx, lease); err != nil {
			return err
		}
	}
	return nil
}
