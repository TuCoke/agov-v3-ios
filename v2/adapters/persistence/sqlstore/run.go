package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"autogov1/v2/core/execution"
)

// InitRuns 安装独立运行日志表；两种后端使用相同的基础 SQL 类型。
// 恢复只标记中断，不自动重放可能已产生外部副作用的步骤。
func (d *DB) InitRuns(ctx context.Context) error {
	statements := []string{
		`CREATE TABLE IF NOT EXISTS execution_batches (tenant_id VARCHAR(64) NOT NULL, batch_id VARCHAR(64) NOT NULL, idem_key VARCHAR(96) NOT NULL, fingerprint VARCHAR(64) NOT NULL, PRIMARY KEY(tenant_id,idem_key), UNIQUE(tenant_id,batch_id))`,
		`CREATE TABLE IF NOT EXISTS execution_runs (tenant_id VARCHAR(64) NOT NULL, id VARCHAR(96) NOT NULL, batch_id VARCHAR(64) NOT NULL, device_id VARCHAR(64) NOT NULL, material_id VARCHAR(128) NOT NULL, title TEXT NOT NULL, flow_name VARCHAR(128) NOT NULL, state VARCHAR(24) NOT NULL, step_no INT NOT NULL, total_steps INT NOT NULL, version BIGINT NOT NULL, created_at BIGINT NOT NULL, updated_at BIGINT NOT NULL, PRIMARY KEY(tenant_id,id))`,
		`CREATE TABLE IF NOT EXISTS execution_events (tenant_id VARCHAR(64) NOT NULL, run_id VARCHAR(96) NOT NULL, seq BIGINT NOT NULL, state VARCHAR(24) NOT NULL, step_no INT NOT NULL, at_ms BIGINT NOT NULL, PRIMARY KEY(tenant_id,run_id,seq))`,
		`CREATE TABLE IF NOT EXISTS execution_run_outcomes (tenant_id VARCHAR(64) NOT NULL,run_id VARCHAR(96) NOT NULL,body TEXT NOT NULL,PRIMARY KEY(tenant_id,run_id))`,
		`CREATE TABLE IF NOT EXISTS execution_run_snapshots (tenant_id VARCHAR(64) NOT NULL,run_id VARCHAR(96) NOT NULL,digest VARCHAR(64) NOT NULL,body LONGBLOB NOT NULL,PRIMARY KEY(tenant_id,run_id))`,
	}
	for _, statement := range statements {
		if _, err := d.db.ExecContext(ctx, statement); err != nil {
			return fmt.Errorf("初始化运行表失败: %w", err)
		}
	}
	if err := d.initDispatches(ctx); err != nil {
		return err
	}
	if err := d.ensureRuntimeIndex(ctx, "execution_runs", "execution_material_active", "tenant_id,device_id,material_id,state"); err != nil {
		return err
	}
	return d.ensureRuntimeIndex(ctx, "execution_runs", "execution_state_created", "state,tenant_id,created_at")
}

func (d *DB) CreateBatch(ctx context.Context, runs []execution.Run, key, fingerprint string) (string, bool, error) {
	if len(runs) == 0 || runs[0].TenantID == "" || runs[0].BatchID == "" || key == "" || len(key) > 96 || len(fingerprint) != 64 {
		return "", false, execution.ErrConflict
	}
	tenant, batch := runs[0].TenantID, runs[0].BatchID
	tx, err := d.db.BeginTx(ctx, nil)
	if err != nil {
		return "", false, err
	}
	defer tx.Rollback()
	_, err = tx.ExecContext(ctx, `INSERT INTO execution_batches(tenant_id,batch_id,idem_key,fingerprint) VALUES(?,?,?,?)`, tenant, batch, key, fingerprint)
	if err != nil {
		// 先结束失败事务，再查询唯一键；不能吞掉真实的数据库错误。
		_ = tx.Rollback()
		var existing, digest string
		queryErr := d.db.QueryRowContext(ctx, `SELECT batch_id,fingerprint FROM execution_batches WHERE tenant_id=? AND idem_key=?`, tenant, key).Scan(&existing, &digest)
		if queryErr != nil {
			return "", false, err
		}
		if digest != fingerprint {
			return "", false, execution.ErrConflict
		}
		return existing, false, nil
	}
	managed := 0
	for _, run := range runs {
		if run.Dispatch != nil {
			managed++
		}
	}
	if managed > 0 {
		if err := d.dispatchGuard(ctx, tx); err != nil {
			return "", false, err
		}
		var total, owned int
		if err := tx.QueryRowContext(ctx, `SELECT COUNT(*),COALESCE(SUM(CASE WHEN q.tenant_id=? THEN 1 ELSE 0 END),0) FROM execution_dispatches q JOIN execution_runs r ON r.tenant_id=q.tenant_id AND r.id=q.run_id WHERE r.state IN ('queued','running','canceling','waiting')`, tenant).Scan(&total, &owned); err != nil {
			return "", false, err
		}
		if total+managed > 2000 || owned+managed > 500 {
			return "", false, execution.ErrDispatchCapacity
		}
	}
	if managed == 0 {
		for _, run := range runs {
			if run.MaterialID != "" {
				if err := d.dispatchGuard(ctx, tx); err != nil {
					return "", false, err
				}
				break
			}
		}
	}
	now := time.Now().UnixMilli()
	for _, run := range runs {
		if run.TenantID != tenant || run.BatchID != batch || run.ID == "" || run.DeviceID == "" || run.Steps < 0 {
			return "", false, execution.ErrConflict
		}
		// 不同幂等键也不能同时预约同一素材和设备；终态后可由用户显式再次发起。
		if run.MaterialID != "" {
			var active int
			if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM execution_runs WHERE tenant_id=? AND device_id=? AND material_id=? AND state IN ('queued','running','canceling','waiting')`, tenant, run.DeviceID, run.MaterialID).Scan(&active); err != nil {
				return "", false, err
			}
			if active > 0 {
				return "", false, execution.ErrMaterialBusy
			}
		}
		_, err = tx.ExecContext(ctx, `INSERT INTO execution_runs(tenant_id,id,batch_id,device_id,material_id,title,flow_name,state,step_no,total_steps,version,created_at,updated_at) VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?)`, tenant, run.ID, batch, run.DeviceID, run.MaterialID, run.Title, run.Flow, execution.Queued, 0, run.Steps, 1, now, now)
		if err != nil {
			return "", false, err
		}
		if _, err = tx.ExecContext(ctx, `INSERT INTO execution_events(tenant_id,run_id,seq,state,step_no,at_ms) VALUES(?,?,?,?,?,?)`, tenant, run.ID, 1, execution.Queued, 0, now); err != nil {
			return "", false, err
		}
		if err := d.insertDispatch(ctx, tx, run); err != nil {
			return "", false, err
		}
		if err := d.insertRunSnapshot(ctx, tx, run); err != nil {
			return "", false, err
		}
	}
	return batch, true, tx.Commit()
}

// FindBatch 在容量检查之前识别重放，避免队列满时把已预约请求误判成新的任务。
func (d *DB) FindBatch(ctx context.Context, tenant, key, fingerprint string) (string, bool, error) {
	var id, digest string
	err := d.db.QueryRowContext(ctx, `SELECT batch_id,fingerprint FROM execution_batches WHERE tenant_id=? AND idem_key=?`, tenant, key).Scan(&id, &digest)
	if errors.Is(err, sql.ErrNoRows) {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	if digest != fingerprint {
		return "", false, execution.ErrConflict
	}
	return id, true, nil
}

const runColumns = `id,batch_id,device_id,material_id,title,flow_name,state,step_no,total_steps,version,created_at,updated_at`

func scanRun(row interface{ Scan(...any) error }, tenant string, withOutcome ...bool) (execution.Run, error) {
	run := execution.Run{TenantID: tenant}
	targets := []any{&run.ID, &run.BatchID, &run.DeviceID, &run.MaterialID, &run.Title, &run.Flow, &run.State, &run.Step, &run.Steps, &run.Version, &run.CreatedAt, &run.UpdatedAt}
	var outcomeBody sql.NullString
	if len(withOutcome) > 0 && withOutcome[0] {
		targets = append(targets, &outcomeBody)
	}
	err := row.Scan(targets...)
	if errors.Is(err, sql.ErrNoRows) {
		return run, execution.ErrNotFound
	}
	if err == nil && outcomeBody.Valid {
		var outcome execution.Outcome
		if decodeErr := json.Unmarshal([]byte(outcomeBody.String), &outcome); decodeErr != nil {
			return run, decodeErr
		}
		run.Outcome = &outcome
	}
	return run, err
}

func (d *DB) GetRun(ctx context.Context, tenant, id string) (execution.Run, error) {
	if tenant == "" {
		return execution.Run{}, execution.ErrNotFound
	}
	return scanRun(d.db.QueryRowContext(ctx, `SELECT `+runColumns+`,o.body FROM execution_runs r LEFT JOIN execution_run_outcomes o ON o.tenant_id=r.tenant_id AND o.run_id=r.id WHERE r.tenant_id=? AND r.id=?`, tenant, id), tenant, true)
}

func (d *DB) ListRuns(ctx context.Context, tenant string, limit int) ([]execution.Run, error) {
	if tenant == "" {
		return nil, execution.ErrNotFound
	}
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	rows, err := d.db.QueryContext(ctx, `SELECT `+runColumns+`,o.body FROM execution_runs r LEFT JOIN execution_run_outcomes o ON o.tenant_id=r.tenant_id AND o.run_id=r.id WHERE r.tenant_id=? ORDER BY r.created_at DESC,r.id DESC LIMIT ?`, tenant, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []execution.Run{}
	for rows.Next() {
		run, err := scanRun(rows, tenant, true)
		if err != nil {
			return nil, err
		}
		out = append(out, run)
	}
	return out, rows.Err()
}

func (d *DB) Transition(ctx context.Context, tenant, id string, to execution.State, step int) error {
	return d.transitionRun(ctx, tenant, id, to, step, nil)
}

func (d *DB) FinishRun(ctx context.Context, tenant, id string, to execution.State, step int, outcome execution.Outcome) error {
	if !execution.Terminal(to) || len(outcome.StopReason) > 64 || len(outcome.SuccessBy) > 32 {
		return execution.ErrConflict
	}
	return d.transitionRun(ctx, tenant, id, to, step, &outcome)
}

func (d *DB) transitionRun(ctx context.Context, tenant, id string, to execution.State, step int, outcome *execution.Outcome) error {
	if tenant == "" {
		return execution.ErrNotFound
	}
	tx, err := d.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := d.dispatchGuard(ctx, tx); err != nil {
		return err
	}
	var token string
	dispatchErr := tx.QueryRowContext(ctx, `SELECT token FROM execution_dispatches WHERE tenant_id=? AND run_id=?`, tenant, id).Scan(&token)
	if dispatchErr != nil && !errors.Is(dispatchErr, sql.ErrNoRows) {
		return dispatchErr
	}
	if dispatchErr == nil && token == "" {
		if _, owned := execution.DispatchLeaseFromContext(ctx); owned {
			return execution.ErrDispatchLeaseLost
		}
		if to == execution.Running {
			var current execution.State
			if err := tx.QueryRowContext(ctx, `SELECT state FROM execution_runs WHERE tenant_id=? AND id=?`, tenant, id).Scan(&current); err != nil {
				return err
			}
			if current == execution.Waiting {
				return execution.ErrDispatchLeaseLost
			}
		}
	}
	if token != "" {
		lease, ok := execution.DispatchLeaseFromContext(ctx)
		if !ok || lease.TenantID != tenant || lease.RunID != id || execution.Terminal(to) {
			return execution.ErrDispatchLeaseLost
		}
		now, err := d.dispatchNow(ctx, tx)
		if err != nil {
			return err
		}
		if err := d.validateDispatchLease(ctx, tx, lease, now); err != nil {
			return err
		}
	}
	if err := d.transitionRunTx(ctx, tx, tenant, id, to, step, outcome); err != nil {
		return err
	}
	if dispatchErr == nil && execution.Terminal(to) {
		if _, err := tx.ExecContext(ctx, `DELETE FROM execution_dispatches WHERE tenant_id=? AND run_id=?`, tenant, id); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (d *DB) transitionRunTx(ctx context.Context, tx *sql.Tx, tenant, id string, to execution.State, step int, outcome *execution.Outcome) error {
	run, err := scanRun(tx.QueryRowContext(ctx, `SELECT `+runColumns+` FROM execution_runs WHERE tenant_id=? AND id=?`, tenant, id), tenant)
	if err != nil {
		return err
	}
	if run.State == to && run.Step == step {
		return nil
	}
	if !execution.CanTransition(run.State, to) || step < run.Step || step > run.Steps {
		return execution.ErrConflict
	}
	now := time.Now().UnixMilli()
	result, err := tx.ExecContext(ctx, `UPDATE execution_runs SET state=?,step_no=?,version=version+1,updated_at=? WHERE tenant_id=? AND id=? AND version=?`, to, step, now, tenant, id, run.Version)
	if err != nil {
		return err
	}
	count, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if count != 1 {
		return execution.ErrConflict
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO execution_events(tenant_id,run_id,seq,state,step_no,at_ms) VALUES(?,?,?,?,?,?)`, tenant, id, run.Version+1, to, step, now); err != nil {
		return err
	}
	if outcome != nil {
		body, err := json.Marshal(outcome)
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO execution_run_outcomes(tenant_id,run_id,body) VALUES(?,?,?)`, tenant, id, string(body)); err != nil {
			return err
		}
	}
	return nil
}

func (d *DB) RunEvents(ctx context.Context, tenant, id string) ([]execution.Event, error) {
	run, err := d.GetRun(ctx, tenant, id)
	if err != nil {
		return nil, err
	}
	rows, err := d.db.QueryContext(ctx, `SELECT seq,state,step_no,at_ms FROM execution_events WHERE tenant_id=? AND run_id=? ORDER BY seq`, tenant, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []execution.Event{}
	for rows.Next() {
		event := execution.Event{RunID: id}
		if err := rows.Scan(&event.Sequence, &event.State, &event.Step, &event.At); err != nil {
			return nil, err
		}
		if event.Sequence == run.Version && execution.Terminal(event.State) {
			event.Outcome = run.Outcome
		}
		out = append(out, event)
	}
	return out, rows.Err()
}

// InterruptRuns 用于单实例启动恢复；多实例必须先引入执行者租约，不能复用本方法全局扫描。
func (d *DB) InterruptRuns(ctx context.Context) error {
	rows, err := d.db.QueryContext(ctx, `SELECT tenant_id,id,step_no FROM execution_runs WHERE state IN (?,?,?,?) AND NOT EXISTS (SELECT 1 FROM execution_dispatches q WHERE q.tenant_id=execution_runs.tenant_id AND q.run_id=execution_runs.id)`, execution.Queued, execution.Running, execution.Canceling, execution.Waiting)
	if err != nil {
		return err
	}
	type unfinished struct {
		tenant, id string
		step       int
	}
	pending := []unfinished{}
	for rows.Next() {
		var item unfinished
		if err := rows.Scan(&item.tenant, &item.id, &item.step); err != nil {
			rows.Close()
			return err
		}
		pending = append(pending, item)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return err
	}
	for _, item := range pending {
		if err := d.Transition(ctx, item.tenant, item.id, execution.Interrupted, item.step); err != nil {
			return err
		}
	}
	return nil
}

var _ execution.Store = (*DB)(nil)
