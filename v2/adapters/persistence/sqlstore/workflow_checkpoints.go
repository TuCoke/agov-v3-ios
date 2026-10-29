package store

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"errors"

	"autogov1/v2/core/execution"
	"autogov1/v2/core/operation"
)

func (d *DB) initWorkflowCheckpoints(ctx context.Context) error {
	_, err := d.db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS workflow_checkpoints(tenant_id VARCHAR(64) NOT NULL,run_id VARCHAR(96) NOT NULL,step_no INT NOT NULL,wait_id VARCHAR(96) NOT NULL,phase VARCHAR(24) NOT NULL,body LONGBLOB NOT NULL,PRIMARY KEY(tenant_id,run_id))`)
	return err
}

func readWorkflowCheckpoint(ctx context.Context, tx *sql.Tx, tenant, run string) (execution.WorkflowCheckpoint, error) {
	var saved execution.WorkflowCheckpoint
	var sealed []byte
	var step int
	var wait, phase string
	err := tx.QueryRowContext(ctx, `SELECT step_no,wait_id,phase,body FROM workflow_checkpoints WHERE tenant_id=? AND run_id=?`, tenant, run).Scan(&step, &wait, &phase, &sealed)
	if errors.Is(err, sql.ErrNoRows) {
		return saved, execution.ErrCheckpointMissing
	}
	if err != nil {
		return saved, err
	}
	body, err := OpenSecret(sealed)
	if err != nil {
		return saved, err
	}
	if json.Unmarshal([]byte(body), &saved) != nil || saved.TenantID != tenant || saved.RunID != run || saved.Step != step || saved.WaitID != wait || (phase != "waiting" && phase != "active") || saved.Phase != "waiting" {
		return saved, execution.ErrConflict
	}
	// 密文固定等待时的快照；索引 phase 的 active 只用于阻止自动恢复，不复用旧变量。
	saved.Phase = phase
	return saved, nil
}

func (d *DB) LoadWorkflowCheckpoint(ctx context.Context, lease execution.DispatchLease) (execution.WorkflowCheckpoint, error) {
	tx, err := d.db.BeginTx(ctx, nil)
	if err != nil {
		return execution.WorkflowCheckpoint{}, err
	}
	defer tx.Rollback()
	now, err := d.dispatchNow(ctx, tx)
	if err != nil {
		return execution.WorkflowCheckpoint{}, err
	}
	if err := d.validateDispatchLease(ctx, tx, lease, now); err != nil {
		return execution.WorkflowCheckpoint{}, err
	}
	return readWorkflowCheckpoint(ctx, tx, lease.TenantID, lease.RunID)
}

func (d *DB) checkpointLeaseTx(ctx context.Context, tx *sql.Tx, lease execution.DispatchLease) (int64, error) {
	if err := d.dispatchGuard(ctx, tx); err != nil {
		return 0, err
	}
	now, err := d.dispatchNow(ctx, tx)
	if err != nil {
		return 0, err
	}
	if err := d.validateDispatchLease(ctx, tx, lease, now); err != nil {
		return 0, err
	}
	var state execution.State
	if err := tx.QueryRowContext(ctx, `SELECT state FROM execution_runs WHERE tenant_id=? AND id=?`, lease.TenantID, lease.RunID).Scan(&state); err != nil {
		return 0, err
	}
	if state != execution.Running {
		return 0, context.Canceled
	}
	return now, nil
}

// ParkWorkflow 原子保存完整等待快照、运行事件和审计，再释放短执行租约。
// execution_runs.waiting 同时构成设备逻辑预约，其他任务不能趁挂起期间修改手机现场。
func (d *DB) ParkWorkflow(ctx context.Context, lease execution.DispatchLease, saved execution.WorkflowCheckpoint) error {
	if saved.TenantID != lease.TenantID || saved.RunID != lease.RunID || saved.DeviceID != lease.DeviceID || saved.Step < 0 || saved.WaitID == "" || len(saved.DefinitionDigest) != 64 || saved.Phase != "waiting" || len(saved.Values) > 2048 {
		return execution.ErrConflict
	}
	body, err := json.Marshal(saved)
	if err != nil {
		return err
	}
	if len(body) > 2<<20 {
		return execution.ErrConflict
	}
	sealed := SealSecret(string(body))
	if len(sealed) == 0 {
		return execution.ErrConflict
	}
	tx, err := d.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	now, err := d.checkpointLeaseTx(ctx, tx, lease)
	if err != nil {
		return err
	}
	var kind string
	var total int
	if err := tx.QueryRowContext(ctx, `SELECT q.kind,r.total_steps FROM execution_dispatches q JOIN execution_runs r ON r.tenant_id=q.tenant_id AND r.id=q.run_id WHERE q.tenant_id=? AND q.run_id=?`, lease.TenantID, lease.RunID).Scan(&kind, &total); err != nil {
		return err
	}
	if kind != "workflow" || saved.Step >= total {
		return execution.ErrConflict
	}
	var waitState string
	var expiry int64
	if err := tx.QueryRowContext(ctx, `SELECT state,expires_at FROM workflow_waits WHERE tenant_id=? AND id=? AND run_id=?`, lease.TenantID, saved.WaitID, lease.RunID).Scan(&waitState, &expiry); err != nil {
		return err
	}
	if (waitState != "pending" && waitState != "returned") || (waitState == "pending" && expiry <= now) {
		return execution.ErrConflict
	}
	if err := d.requireNoExecutionHoldTx(ctx, tx, lease.DeviceID); err != nil {
		return err
	}
	var exists int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM workflow_checkpoints WHERE tenant_id=? AND run_id=?`, lease.TenantID, lease.RunID).Scan(&exists); err != nil {
		return err
	}
	if exists == 0 {
		_, err = tx.ExecContext(ctx, `INSERT INTO workflow_checkpoints(tenant_id,run_id,step_no,wait_id,phase,body) VALUES(?,?,?,?,?,?)`, lease.TenantID, lease.RunID, saved.Step, saved.WaitID, "waiting", sealed)
	} else {
		_, err = tx.ExecContext(ctx, `UPDATE workflow_checkpoints SET step_no=?,wait_id=?,phase='waiting',body=? WHERE tenant_id=? AND run_id=?`, saved.Step, saved.WaitID, sealed, lease.TenantID, lease.RunID)
	}
	if err != nil {
		return err
	}
	if err := d.transitionRunTx(ctx, tx, lease.TenantID, lease.RunID, execution.Waiting, saved.Step, nil); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE execution_dispatches SET expires_at=CASE WHEN expires_at<? THEN ? ELSE expires_at END WHERE tenant_id=? AND run_id=?`, expiry+3600000, expiry+3600000, lease.TenantID, lease.RunID); err != nil {
		return err
	}
	if err := d.unclaimWaitingTx(ctx, tx, lease); err != nil {
		return err
	}
	if err := checkpointAuditTx(ctx, tx, lease, "workflow.park", "waiting", now); err != nil {
		return err
	}
	return tx.Commit()
}

func (d *DB) ConsumeWorkflowCheckpoint(ctx context.Context, lease execution.DispatchLease) error {
	tx, err := d.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	now, err := d.checkpointLeaseTx(ctx, tx, lease)
	if err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE workflow_checkpoints SET phase='active' WHERE tenant_id=? AND run_id=?`, lease.TenantID, lease.RunID); err != nil {
		return err
	}
	if err := checkpointAuditTx(ctx, tx, lease, "workflow.wait.consume", "returned", now); err != nil {
		return err
	}
	return tx.Commit()
}

func checkpointAuditTx(ctx context.Context, tx *sql.Tx, lease execution.DispatchLease, action, phase string, now int64) error {
	actor := "system:workflow"
	if principal, ok := operation.PrincipalFromContext(ctx); ok {
		if principal.TenantID != lease.TenantID {
			return execution.ErrConflict
		}
		if principal.ActorID != "" {
			actor = principal.ActorID
		} else if principal.CredentialID != "" {
			actor = "card:" + principal.CredentialID
		}
	}
	_, err := tx.ExecContext(ctx, `INSERT INTO interaction_events(tenant_id,id,actor_id,source,action,target_kind,target_id,run_id,phase,at_ms) VALUES(?,?,?,?,?,?,?,?,?,?)`, lease.TenantID, "ev"+rand.Text(), actor, "workflow", action, "run", lease.RunID, lease.RunID, phase, now)
	return err
}

func (d *DB) unclaimWaitingTx(ctx context.Context, tx *sql.Tx, lease execution.DispatchLease) error {
	if _, err := tx.ExecContext(ctx, `UPDATE execution_dispatches SET token='',owner='',lease_until=0 WHERE tenant_id=? AND run_id=? AND token=?`, lease.TenantID, lease.RunID, lease.Token); err != nil {
		return err
	}
	_, err := tx.ExecContext(ctx, `UPDATE execution_device_leases SET token='',lease_until=0 WHERE device_id=? AND token=?`, lease.DeviceID, lease.Token)
	return err
}

func (d *DB) requireNoExecutionHoldTx(ctx context.Context, tx *sql.Tx, device string) error {
	var state string
	err := tx.QueryRowContext(ctx, `SELECT state FROM device_execution_holds WHERE device_id=?`, device).Scan(&state)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	if state != "released" {
		return execution.ErrDispatchBusy
	}
	return nil
}

func (d *DB) waitingReservationTx(ctx context.Context, tx *sql.Tx, device, tenant, run string) error {
	var count int
	err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM execution_runs r JOIN execution_dispatches q ON q.tenant_id=r.tenant_id AND q.run_id=r.id WHERE r.device_id=? AND r.state='waiting' AND NOT(r.tenant_id=? AND r.id=?)`, device, tenant, run).Scan(&count)
	if err != nil {
		return err
	}
	if count > 0 {
		return execution.ErrWorkflowReserved
	}
	return nil
}

// reclaimWaitingTx 只处理恢复后尚未消费等待结果的执行者失联；一旦 active 就仍按未知隔离。
func (d *DB) reclaimWaitingTx(ctx context.Context, tx *sql.Tx, lease execution.DispatchLease, run execution.Run) (bool, error) {
	if run.State != execution.Running {
		return false, nil
	}
	saved, err := readWorkflowCheckpoint(ctx, tx, lease.TenantID, lease.RunID)
	if errors.Is(err, execution.ErrCheckpointMissing) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if saved.Phase != "waiting" {
		return false, nil
	}
	if err := d.requireNoExecutionHoldTx(ctx, tx, lease.DeviceID); errors.Is(err, execution.ErrDispatchBusy) {
		return false, nil
	} else if err != nil {
		return false, err
	}
	if err := d.transitionRunTx(ctx, tx, lease.TenantID, lease.RunID, execution.Waiting, saved.Step, nil); err != nil {
		return false, err
	}
	return true, d.unclaimWaitingTx(ctx, tx, lease)
}

var _ execution.WorkflowCheckpointStore = (*DB)(nil)
