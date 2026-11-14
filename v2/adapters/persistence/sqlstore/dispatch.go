package store

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"autogov1/v2/core/devices"
	"autogov1/v2/core/execution"
)

func (d *DB) initDispatches(ctx context.Context) error {
	for _, statement := range []string{
		`CREATE TABLE IF NOT EXISTS execution_dispatch_guard(id INT PRIMARY KEY,version BIGINT NOT NULL)`,
		`CREATE TABLE IF NOT EXISTS execution_dispatches(tenant_id VARCHAR(64) NOT NULL,run_id VARCHAR(96) NOT NULL,device_id VARCHAR(128) NOT NULL,kind VARCHAR(24) NOT NULL,origin VARCHAR(96) NOT NULL,expires_at BIGINT NOT NULL,owner VARCHAR(96) NOT NULL,token VARCHAR(96) NOT NULL,lease_until BIGINT NOT NULL,body LONGBLOB NOT NULL,PRIMARY KEY(tenant_id,run_id))`,
		`CREATE TABLE IF NOT EXISTS execution_device_leases(device_id VARCHAR(128) PRIMARY KEY,tenant_id VARCHAR(64) NOT NULL,run_id VARCHAR(96) NOT NULL,owner VARCHAR(96) NOT NULL,token VARCHAR(96) NOT NULL,lease_until BIGINT NOT NULL,cancel_requested INTEGER NOT NULL DEFAULT 0,tracked_run_id VARCHAR(96) NOT NULL DEFAULT '')`,
	} {
		if _, err := d.db.ExecContext(ctx, statement); err != nil {
			return err
		}
	}
	if err := d.ensureRuntimeColumn(ctx, "execution_device_leases", "cancel_requested", "INTEGER NOT NULL DEFAULT 0"); err != nil {
		return err
	}
	if err := d.ensureRuntimeColumn(ctx, "execution_device_leases", "tracked_run_id", "VARCHAR(96) NOT NULL DEFAULT ''"); err != nil {
		return err
	}
	for _, index := range []struct{ table, name, columns string }{
		{"execution_dispatches", "dispatch_device_pending", "device_id,token,expires_at"},
		{"execution_dispatches", "dispatch_expiry", "lease_until,expires_at"},
		{"execution_dispatches", "dispatch_tenant_tokens", "tenant_id,token"},
		{"execution_device_leases", "control_lease_expiry", "lease_until"},
	} {
		if err := d.ensureRuntimeIndex(ctx, index.table, index.name, index.columns); err != nil {
			return err
		}
	}
	_, err := d.db.ExecContext(ctx, `INSERT INTO execution_dispatch_guard(id,version) SELECT 1,0 WHERE NOT EXISTS (SELECT 1 FROM execution_dispatch_guard WHERE id=1)`)
	if err != nil {
		var version int64
		if e := d.db.QueryRowContext(ctx, `SELECT version FROM execution_dispatch_guard WHERE id=1`).Scan(&version); e != nil {
			return err
		}
	}
	return nil
}

// dispatchGuard 对领取、额度和设备执行权变更串行化；不在事务中等待设备或网络。
func (d *DB) dispatchGuard(ctx context.Context, tx *sql.Tx) error {
	result, err := tx.ExecContext(ctx, `UPDATE execution_dispatch_guard SET version=version+1 WHERE id=1`)
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err == nil && n != 1 {
		return execution.ErrDispatchLeaseLost
	}
	return err
}

// dispatchNow 统一使用数据库时钟，实例本地时钟偏差不能提前接管执行权。
func (d *DB) dispatchNow(ctx context.Context, tx *sql.Tx) (int64, error) {
	statement := `SELECT CAST(UNIX_TIMESTAMP(CURRENT_TIMESTAMP(3))*1000 AS SIGNED)`
	if d.Driver() == "sqlite" {
		statement = `SELECT CAST((julianday('now')-2440587.5)*86400000 AS INTEGER)`
	}
	var now int64
	err := tx.QueryRowContext(ctx, statement).Scan(&now)
	return now, err
}

func (d *DB) insertDispatch(ctx context.Context, tx *sql.Tx, run execution.Run) error {
	if run.Dispatch == nil {
		return nil
	}
	spec := *run.Dispatch
	if len(spec.Verifications) > 1 || (len(spec.Verifications) > 0 && (spec.Kind != "workflow" || spec.Principal.ActorID == "" || spec.Principal.Anonymous)) {
		return execution.ErrConflict
	}
	for _, plan := range spec.Verifications {
		if err := validateVerificationPlan(plan); err != nil {
			return err
		}
	}
	if spec.Principal.TenantID != run.TenantID || spec.Owner == "" || len(spec.Owner) > 96 || (spec.Kind != "workflow" && spec.Kind != "work" && spec.Kind != "ephemeral") || spec.ExpiresAt <= 0 || len(spec.Payload) > 4<<20 {
		return execution.ErrConflict
	}
	now, err := d.dispatchNow(ctx, tx)
	if err != nil {
		return err
	}
	spec.ExpiresAt = now + 24*60*60*1000
	body, err := json.Marshal(struct {
		Tenant string
		Run    string
		Spec   execution.DispatchSpec
	}{run.TenantID, run.ID, spec})
	if err != nil {
		return err
	}
	sealed := SealSecret(string(body))
	if len(sealed) == 0 {
		return fmt.Errorf("派发信封加密未装配")
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO execution_dispatches(tenant_id,run_id,device_id,kind,origin,expires_at,owner,token,lease_until,body) VALUES(?,?,?,?,?,?,?,'',0,?)`, run.TenantID, run.ID, run.DeviceID, spec.Kind, spec.Owner, spec.ExpiresAt, "", sealed)
	return err
}

func (d *DB) PendingDispatches(ctx context.Context, owner, device string, limit int) ([]execution.PendingDispatch, error) {
	items := []execution.PendingDispatch{}
	if owner == "" || device == "" {
		return items, execution.ErrConflict
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}
	clock := `CAST(UNIX_TIMESTAMP(CURRENT_TIMESTAMP(3))*1000 AS SIGNED)`
	if d.Driver() == "sqlite" {
		clock = `CAST((julianday('now')-2440587.5)*86400000 AS INTEGER)`
	}
	rows, err := d.db.QueryContext(ctx, `SELECT q.tenant_id,q.run_id,q.body FROM execution_dispatches q JOIN execution_runs r ON r.tenant_id=q.tenant_id AND r.id=q.run_id WHERE q.device_id=? AND (r.state='queued' OR (r.state='waiting' AND EXISTS(SELECT 1 FROM workflow_checkpoints c JOIN workflow_waits w ON w.tenant_id=c.tenant_id AND w.id=c.wait_id AND w.run_id=c.run_id WHERE c.tenant_id=r.tenant_id AND c.run_id=r.id AND c.phase='waiting' AND (w.state<>'pending' OR w.expires_at<=`+clock+`)))) AND q.token='' AND (q.kind IN ('workflow','work') OR q.origin=?) ORDER BY CASE WHEN r.state='waiting' THEN 0 ELSE 1 END,r.created_at,q.run_id LIMIT ?`, device, owner, limit)
	if err != nil {
		return items, err
	}
	type entry struct {
		tenant, run string
		body        []byte
	}
	entries := []entry{}
	for rows.Next() {
		var item entry
		if err := rows.Scan(&item.tenant, &item.run, &item.body); err != nil {
			rows.Close()
			return items, err
		}
		entries = append(entries, item)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return items, err
	}
	for _, item := range entries {
		plain, err := OpenSecret(item.body)
		if err != nil {
			return items, err
		}
		var envelope struct {
			Tenant string
			Run    string
			Spec   execution.DispatchSpec
		}
		if json.Unmarshal([]byte(plain), &envelope) != nil || envelope.Tenant != item.tenant || envelope.Run != item.run || envelope.Spec.Principal.TenantID != item.tenant {
			return items, execution.ErrConflict
		}
		run, err := d.GetRun(ctx, item.tenant, item.run)
		if err != nil {
			return items, err
		}
		if run.State == execution.Queued || run.State == execution.Waiting {
			items = append(items, execution.PendingDispatch{Run: run, Spec: envelope.Spec})
		}
	}
	return items, nil
}

func (d *DB) ClaimDispatch(ctx context.Context, tenant, runID, owner string, global, perTenant int) (execution.DispatchLease, error) {
	lease := execution.DispatchLease{}
	if tenant == "" || owner == "" || global < 1 || perTenant < 1 {
		return lease, execution.ErrConflict
	}
	// 集群共享上限作为硬边界，单实例配置只允许进一步收紧。
	if global > 32 {
		global = 32
	}
	if perTenant > 8 {
		perTenant = 8
	}
	tx, err := d.db.BeginTx(ctx, nil)
	if err != nil {
		return lease, err
	}
	defer tx.Rollback()
	if err := d.dispatchGuard(ctx, tx); err != nil {
		return lease, err
	}
	now, err := d.dispatchNow(ctx, tx)
	if err != nil {
		return lease, err
	}
	var kind, origin, device, token string
	var expiry int64
	if err := tx.QueryRowContext(ctx, `SELECT kind,origin,device_id,expires_at,token FROM execution_dispatches WHERE tenant_id=? AND run_id=?`, tenant, runID).Scan(&kind, &origin, &device, &expiry, &token); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return lease, execution.ErrConflict
		}
		return lease, err
	}
	run, err := scanRun(tx.QueryRowContext(ctx, `SELECT `+runColumns+` FROM execution_runs WHERE tenant_id=? AND id=?`, tenant, runID), tenant)
	if err != nil {
		return lease, err
	}
	if (run.State != execution.Queued && run.State != execution.Waiting) || token != "" || (kind != "workflow" && kind != "work" && origin != owner) || expiry <= now {
		return lease, execution.ErrConflict
	}
	if err := d.waitingReservationTx(ctx, tx, device, tenant, runID); err != nil {
		return lease, err
	}
	if run.State == execution.Waiting {
		saved, err := readWorkflowCheckpoint(ctx, tx, tenant, runID)
		if err != nil {
			return lease, err
		}
		if kind != "workflow" || saved.Phase != "waiting" || saved.DeviceID != device {
			return lease, execution.ErrConflict
		}
		var ready int
		if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM workflow_waits WHERE tenant_id=? AND id=? AND run_id=? AND (state<>'pending' OR expires_at<=?)`, tenant, saved.WaitID, runID, now).Scan(&ready); err != nil {
			return lease, err
		}
		if ready != 1 {
			return lease, execution.ErrDispatchBusy
		}
	}
	var count int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM execution_device_leases WHERE token<>''`).Scan(&count); err != nil {
		return lease, err
	}
	if count >= global {
		return lease, execution.ErrDispatchBusy
	}
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM execution_device_leases WHERE tenant_id=? AND token<>''`, tenant).Scan(&count); err != nil {
		return lease, err
	}
	if count >= perTenant {
		return lease, execution.ErrDispatchBusy
	}
	var previous string
	err = tx.QueryRowContext(ctx, `SELECT token FROM execution_device_leases WHERE device_id=?`, device).Scan(&previous)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return lease, err
	}
	exists := err == nil
	if previous != "" {
		return lease, execution.ErrDispatchBusy
	}
	var hold string
	err = tx.QueryRowContext(ctx, `SELECT state FROM device_execution_holds WHERE device_id=?`, device).Scan(&hold)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return lease, err
	}
	if hold != "" && hold != "released" {
		return lease, execution.ErrDispatchBusy
	}
	lease = execution.DispatchLease{TenantID: tenant, RunID: runID, DeviceID: device, Owner: owner, Token: "dl" + rand.Text(), Until: now + 45000}
	if exists {
		_, err = tx.ExecContext(ctx, `UPDATE execution_device_leases SET tenant_id=?,run_id=?,owner=?,token=?,lease_until=?,cancel_requested=0 WHERE device_id=?`, tenant, runID, owner, lease.Token, lease.Until, device)
	} else {
		_, err = tx.ExecContext(ctx, `INSERT INTO execution_device_leases(device_id,tenant_id,run_id,owner,token,lease_until) VALUES(?,?,?,?,?,?)`, device, tenant, runID, owner, lease.Token, lease.Until)
	}
	if err != nil {
		return lease, err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE execution_dispatches SET owner=?,token=?,lease_until=? WHERE tenant_id=? AND run_id=?`, owner, lease.Token, lease.Until, tenant, runID); err != nil {
		return lease, err
	}
	if err := d.transitionRunTx(ctx, tx, tenant, runID, execution.Running, run.Step, nil); err != nil {
		return lease, err
	}
	return lease, tx.Commit()
}

func (d *DB) validateDispatchLease(ctx context.Context, tx *sql.Tx, lease execution.DispatchLease, now int64) error {
	var count int
	err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM execution_dispatches q JOIN execution_device_leases l ON l.device_id=q.device_id WHERE q.tenant_id=? AND q.run_id=? AND q.owner=? AND q.token=? AND q.lease_until>? AND l.tenant_id=q.tenant_id AND l.run_id=q.run_id AND l.owner=q.owner AND l.token=q.token AND l.lease_until>?`, lease.TenantID, lease.RunID, lease.Owner, lease.Token, now, now).Scan(&count)
	if err != nil {
		return err
	}
	if count != 1 {
		return execution.ErrDispatchLeaseLost
	}
	return nil
}

func (d *DB) RenewDispatch(ctx context.Context, lease execution.DispatchLease) (bool, error) {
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
	if err := d.validateDispatchLease(ctx, tx, lease, now); err != nil {
		return false, err
	}
	var state execution.State
	if err := tx.QueryRowContext(ctx, `SELECT state FROM execution_runs WHERE tenant_id=? AND id=?`, lease.TenantID, lease.RunID).Scan(&state); err != nil {
		return false, err
	}
	if state != execution.Running && state != execution.Canceling {
		return false, execution.ErrDispatchLeaseLost
	}
	if _, err := tx.ExecContext(ctx, `UPDATE execution_dispatches SET lease_until=? WHERE tenant_id=? AND run_id=? AND token=?`, now+45000, lease.TenantID, lease.RunID, lease.Token); err != nil {
		return false, err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE execution_device_leases SET lease_until=? WHERE device_id=? AND token=?`, now+45000, lease.DeviceID, lease.Token); err != nil {
		return false, err
	}
	return state == execution.Canceling, tx.Commit()
}

// checkDispatchAccessTx 必须在发送前的持久预约事务中调用，租约失效不能继续发送新命令。
func (d *DB) checkDispatchAccessTx(ctx context.Context, tx *sql.Tx, device string) error {
	var tenant, run, owner, token string
	var until int64
	var canceled int
	err := tx.QueryRowContext(ctx, `SELECT tenant_id,run_id,owner,token,lease_until,cancel_requested FROM execution_device_leases WHERE device_id=?`, device).Scan(&tenant, &run, &owner, &token, &until, &canceled)
	lease, owns := execution.DispatchLeaseFromContext(ctx)
	if errors.Is(err, sql.ErrNoRows) || (err == nil && token == "") {
		if owns {
			return execution.ErrDispatchLeaseLost
		}
		return d.waitingReservationTx(ctx, tx, device, "", "")
	}
	if err != nil {
		return err
	}
	now, err := d.dispatchNow(ctx, tx)
	if err != nil {
		return err
	}
	if !owns || lease.DeviceID != device || lease.TenantID != tenant || lease.RunID != run || lease.Owner != owner || lease.Token != token || until <= now {
		return execution.ErrDispatchLeaseLost
	}
	if strings.HasPrefix(run, "control:") {
		// 控制会话的取消交给续租循环:它观察到 cancel_requested 后会结束会话
		// (CancelSession),之后写入自然拿不到控制权。
		//
		// 【这里不能再拿这个标志拒绝写入】
		// 一是原来它返回 context.Canceled,把"被取消"伪装成上下文过期,排查方向全错;
		// 二是标志一旦残留(例如人工接管误标),该设备所有写入会被永久拒绝且无法自愈。
		_ = canceled
		return nil
	}
	var state execution.State
	if err := tx.QueryRowContext(ctx, `SELECT state FROM execution_runs WHERE tenant_id=? AND id=?`, tenant, run).Scan(&state); err != nil {
		return err
	}
	// 停止中的根任务只允许可信会话执行受限收尾，租约身份和有效期仍须匹配。
	if state != execution.Running && !(state == execution.Canceling && devices.IsCleanup(ctx, device)) {
		return fmt.Errorf("%w: 关联运行已不在执行中(%s)", execution.ErrDispatchLeaseLost, state)
	}
	return nil
}

func (d *DB) CheckDispatchAccess(ctx context.Context, device string) error {
	tx, err := d.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	return d.checkDispatchAccessTx(ctx, tx, device)
}

func (d *DB) FinishDispatch(ctx context.Context, lease execution.DispatchLease, state execution.State, step int, outcome execution.Outcome) error {
	if !execution.Terminal(state) || !outcome.Valid() {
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
	if err := d.validateDispatchLease(ctx, tx, lease, now); err != nil {
		return err
	}
	var current execution.State
	if err := tx.QueryRowContext(ctx, `SELECT state FROM execution_runs WHERE tenant_id=? AND id=?`, lease.TenantID, lease.RunID).Scan(&current); err != nil {
		return err
	}
	if current == execution.Canceling && state != execution.Interrupted {
		state = execution.Canceled
	}
	if err := d.transitionRunTx(ctx, tx, lease.TenantID, lease.RunID, state, step, &outcome); err != nil {
		return err
	}
	if state == execution.Completed {
		if err := d.enqueueDispatchVerificationsTx(ctx, tx, lease, now); err != nil {
			return err
		}
	}
	if state == execution.Interrupted {
		if err := d.quarantineDispatchTx(ctx, tx, lease, now); err != nil {
			return err
		}
	}
	if err := d.releaseDispatchTx(ctx, tx, lease); err != nil {
		return err
	}
	// 【任务结束就释放它自己留下的设备锁】。
	// 成功、失败、取消、中断都算结束 —— 结束之后这台设备不该再被这次任务锁着，
	// 否则下一条命令只会拿到 execution_resource_unavailable，而且没人会去核对。
	// 只按本次 run_id 匹配，不碰别的任务。
	if _, err := releaseHoldsForRunTx(ctx, tx, lease.TenantID, lease.RunID, "", "run_end"); err != nil {
		return err
	}
	return tx.Commit()
}

func (d *DB) releaseDispatchTx(ctx context.Context, tx *sql.Tx, lease execution.DispatchLease) error {
	if _, err := tx.ExecContext(ctx, `DELETE FROM execution_dispatches WHERE tenant_id=? AND run_id=? AND token=?`, lease.TenantID, lease.RunID, lease.Token); err != nil {
		return err
	}
	_, err := tx.ExecContext(ctx, `UPDATE execution_device_leases SET token='',lease_until=0 WHERE device_id=? AND token=?`, lease.DeviceID, lease.Token)
	return err
}

func (d *DB) quarantineDispatchTx(ctx context.Context, tx *sql.Tx, lease execution.DispatchLease, now int64) error {
	runID, command := lease.RunID, "dispatch_lease_lost"
	if strings.HasPrefix(runID, "control:") {
		runID = lease.TrackedRunID
		command = "control_lease_lost"
	}
	operationID := ""
	if strings.HasPrefix(runID, "operation:") {
		operationID = strings.TrimPrefix(runID, "operation:")
		runID = ""
		command = "operation_deadline_expired"
	}
	previous, err := scanDeviceHold(tx.QueryRowContext(ctx, `SELECT `+holdColumns+` FROM device_execution_holds WHERE device_id=?`, lease.DeviceID))
	if errors.Is(err, sql.ErrNoRows) {
		_, err = tx.ExecContext(ctx, `INSERT INTO device_execution_holds(`+holdColumns+`) VALUES(?,?,?,?,?,?,?,?,?)`, lease.DeviceID, lease.TenantID, "dq"+rand.Text(), 1, "unknown", command, runID, operationID, now)
	} else if err == nil && previous.State == "released" {
		_, err = tx.ExecContext(ctx, `UPDATE device_execution_holds SET tenant_id=?,token=?,state='unknown',command=?,run_id=?,operation_id=?,version=version+1,updated_at=? WHERE device_id=?`, lease.TenantID, "dq"+rand.Text(), command, runID, operationID, now, lease.DeviceID)
	} else if err == nil {
		_, err = tx.ExecContext(ctx, `UPDATE device_execution_holds SET state='unknown',version=version+1,updated_at=? WHERE device_id=?`, now, lease.DeviceID)
	}
	return err
}

// ReapDispatches 只接续等待边界；已经消费等待结果的动作失联仍须中断隔离。
func (d *DB) ReapDispatches(ctx context.Context, limit int) error {
	if limit < 1 || limit > 100 {
		limit = 50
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
	rows, err := tx.QueryContext(ctx, `SELECT q.tenant_id,q.run_id,q.device_id,q.owner,q.token,q.lease_until FROM execution_dispatches q JOIN execution_runs r ON r.tenant_id=q.tenant_id AND r.id=q.run_id WHERE (q.token<>'' AND q.lease_until<=?) OR (q.token='' AND r.state IN ('queued','waiting') AND q.expires_at<=?) ORDER BY q.expires_at,q.run_id LIMIT ?`, now, now, limit)
	if err != nil {
		return err
	}
	leases := []execution.DispatchLease{}
	for rows.Next() {
		var lease execution.DispatchLease
		if err := rows.Scan(&lease.TenantID, &lease.RunID, &lease.DeviceID, &lease.Owner, &lease.Token, &lease.Until); err != nil {
			rows.Close()
			return err
		}
		leases = append(leases, lease)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return err
	}
	for _, lease := range leases {
		run, err := scanRun(tx.QueryRowContext(ctx, `SELECT `+runColumns+` FROM execution_runs WHERE tenant_id=? AND id=?`, lease.TenantID, lease.RunID), lease.TenantID)
		if err != nil {
			return err
		}
		if lease.Token != "" {
			parked, err := d.reclaimWaitingTx(ctx, tx, lease, run)
			if err != nil {
				return err
			}
			if parked {
				continue
			}
		}
		if !execution.Terminal(run.State) {
			state, reason := execution.Interrupted, "dispatch_lease_expired"
			if lease.Token == "" {
				state, reason = execution.Canceled, "queued_dispatch_expired"
				if run.State == execution.Waiting {
					reason = "waiting_dispatch_expired"
				}
			}
			outcome := execution.Outcome{StopReason: reason, SuccessBy: "none"}
			if err := d.transitionRunTx(ctx, tx, lease.TenantID, lease.RunID, state, run.Step, &outcome); err != nil {
				return err
			}
		}
		if lease.Token != "" {
			if err := d.quarantineDispatchTx(ctx, tx, lease, now); err != nil {
				return err
			}
		}
		if err := d.releaseDispatchTx(ctx, tx, lease); err != nil {
			return err
		}
	}
	if err := d.reapControlLeasesTx(ctx, tx, now, limit); err != nil {
		return err
	}
	return tx.Commit()
}

var _ execution.DurableDispatchStore = (*DB)(nil)

// RequestCancelDispatch 由授权入口调用，执行者续租或下一条命令前会观察到取消。
func (d *DB) RequestCancelDispatch(ctx context.Context, tenant, runID, actor string) error {
	if tenant == "" || actor == "" {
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
	existing, readErr := scanRun(tx.QueryRowContext(ctx, `SELECT `+runColumns+` FROM execution_runs WHERE tenant_id=? AND id=?`, tenant, runID), tenant)
	if readErr != nil {
		return readErr
	}
	if execution.Terminal(existing.State) {
		return nil
	}
	var managed int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM execution_dispatches WHERE tenant_id=? AND run_id=?`, tenant, runID).Scan(&managed); err != nil {
		return err
	}
	if managed != 1 {
		return execution.ErrNotFound
	}
	run, err := scanRun(tx.QueryRowContext(ctx, `SELECT `+runColumns+` FROM execution_runs WHERE tenant_id=? AND id=?`, tenant, runID), tenant)
	if err != nil {
		return err
	}
	if execution.Terminal(run.State) || run.State == execution.Canceling {
		return nil
	}
	state := execution.Canceling
	if run.State == execution.Queued || run.State == execution.Waiting {
		state = execution.Canceled
	}
	if err := d.transitionRunTx(ctx, tx, tenant, runID, state, run.Step, nil); err != nil {
		return err
	}
	if state == execution.Canceled {
		if _, err := tx.ExecContext(ctx, `DELETE FROM execution_dispatches WHERE tenant_id=? AND run_id=?`, tenant, runID); err != nil {
			return err
		}
	}
	now, err := d.dispatchNow(ctx, tx)
	if err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO interaction_events(tenant_id,id,actor_id,source,action,target_kind,target_id,run_id,phase,at_ms) VALUES(?,?,?,?,?,?,?,?,?,?)`, tenant, "ev"+rand.Text(), actor, "dispatch", "run.cancel", "run", runID, runID, "requested", now); err != nil {
		return err
	}
	return tx.Commit()
}
