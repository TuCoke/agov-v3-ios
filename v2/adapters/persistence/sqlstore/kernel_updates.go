package store

import (
	"autogov1/v2/core/execution"
	"autogov1/v2/core/operation"
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"
)

func (d *DB) initKernelUpdates(ctx context.Context) error {
	if _, err := d.db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS kernel_updates(tenant_id VARCHAR(64) NOT NULL,run_id VARCHAR(96) NOT NULL,device_id VARCHAR(64) NOT NULL,state VARCHAR(24) NOT NULL,updated_at BIGINT NOT NULL,body TEXT NOT NULL,PRIMARY KEY(tenant_id,run_id))`); err != nil {
		return err
	}
	return d.ensureRuntimeIndex(ctx, "kernel_updates", "kernel_update_recovery", "state,updated_at")
}
func (d *DB) BeginKernelUpdate(ctx context.Context, input execution.KernelUpdate) error {
	// 【OldSession 允许为空】= 设备是旧内核，没有连接代次。
	// 连接代次是 v2 才有的握手字段，而升级正是要把旧内核换成会声明它的新内核 ——
	// 在这里要求它非空，就成了第三处"用新版能力给升新版设门禁"（前两处：写入栅栏、DeviceOnline）。
	// 空值在核对阶段的语义是"旧连接没有代次"，新连接只要带回任何代次就算换了内核。
	if input.TenantID == "" || input.RunID == "" || input.DeviceID == "" || len(input.SHA256) != 64 {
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
	if err := d.checkDispatchAccessTx(ctx, tx, input.DeviceID); err != nil {
		return err
	}
	var body string
	err = tx.QueryRowContext(ctx, `SELECT body FROM kernel_updates WHERE tenant_id=? AND run_id=?`, input.TenantID, input.RunID).Scan(&body)
	if err == nil {
		return execution.ErrConflict
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	var exists int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM execution_runs WHERE tenant_id=? AND id=? AND device_id=? AND state='running'`, input.TenantID, input.RunID, input.DeviceID).Scan(&exists); err != nil {
		return err
	}
	if exists != 1 {
		return execution.ErrConflict
	}
	input.State = "starting"
	input.StartedAt = time.Now().UnixMilli()
	input.UpdatedAt = input.StartedAt
	raw, err := json.Marshal(input)
	if err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO kernel_updates(tenant_id,run_id,device_id,state,updated_at,body) VALUES(?,?,?,?,?,?)`, input.TenantID, input.RunID, input.DeviceID, input.State, input.UpdatedAt, string(raw)); err != nil {
		return err
	}
	if err := d.kernelUpdateAuditTx(ctx, tx, input, "kernel.update.start"); err != nil {
		return err
	}
	return tx.Commit()
}
func decodeKernelUpdate(tenant string, body string) (execution.KernelUpdate, error) {
	var value execution.KernelUpdate
	err := json.Unmarshal([]byte(body), &value)
	value.TenantID = tenant
	return value, err
}
func (d *DB) FinishKernelUpdate(ctx context.Context, tenant, run, state, session string) error {
	switch state {
	case "acknowledged", "verified", "unknown":
	default:
		return execution.ErrConflict
	}
	if state == "verified" && session == "" {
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
	var body string
	if err := tx.QueryRowContext(ctx, `SELECT body FROM kernel_updates WHERE tenant_id=? AND run_id=?`, tenant, run).Scan(&body); err != nil {
		return err
	}
	record, err := decodeKernelUpdate(tenant, body)
	if err != nil {
		return err
	}
	if record.State == "verified" {
		if state == "verified" && record.ConfirmedSession == session {
			return nil
		}
		return execution.ErrConflict
	}
	if state == "verified" && record.OldSession == session {
		return fmt.Errorf("仍是升级前连接，不能确认升级")
	}
	record.State = state
	record.ConfirmedSession = session
	record.UpdatedAt = time.Now().UnixMilli()
	raw, err := json.Marshal(record)
	if err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE kernel_updates SET state=?,updated_at=?,body=? WHERE tenant_id=? AND run_id=?`, state, record.UpdatedAt, string(raw), tenant, run); err != nil {
		return err
	}
	if err := d.kernelUpdateAuditTx(ctx, tx, record, "kernel.update."+state); err != nil {
		return err
	}
	return tx.Commit()
}
func (d *DB) KernelUpdates(ctx context.Context, tenant string, limit int) ([]execution.KernelUpdate, error) {
	if tenant == "" {
		return nil, ErrForbidden
	}
	if limit < 1 || limit > 200 {
		limit = 100
	}
	rows, err := d.db.QueryContext(ctx, `SELECT body FROM kernel_updates WHERE tenant_id=? ORDER BY updated_at DESC,run_id DESC LIMIT ?`, tenant, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []execution.KernelUpdate{}
	for rows.Next() {
		var body string
		if err := rows.Scan(&body); err != nil {
			return nil, err
		}
		record, err := decodeKernelUpdate(tenant, body)
		if err != nil {
			return nil, err
		}
		out = append(out, record)
	}
	return out, rows.Err()
}

func (d *DB) GetKernelUpdate(ctx context.Context, tenant, run string) (execution.KernelUpdate, error) {
	if tenant == "" || run == "" {
		return execution.KernelUpdate{}, ErrNotFound
	}
	var body string
	if err := d.db.QueryRowContext(ctx, `SELECT body FROM kernel_updates WHERE tenant_id=? AND run_id=?`, tenant, run).Scan(&body); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return execution.KernelUpdate{}, ErrNotFound
		}
		return execution.KernelUpdate{}, err
	}
	return decodeKernelUpdate(tenant, body)
}

func (d *DB) kernelUpdateAuditTx(ctx context.Context, tx *sql.Tx, record execution.KernelUpdate, action string) error {
	actor := "system:kernel-update"
	if principal, ok := operation.PrincipalFromContext(ctx); ok {
		if principal.TenantID != record.TenantID {
			return ErrForbidden
		}
		if principal.ActorID != "" {
			actor = principal.ActorID
		} else if principal.CredentialID != "" {
			actor = "card:" + principal.CredentialID
		}
	}
	_, err := tx.ExecContext(ctx, `INSERT INTO interaction_events(tenant_id,id,actor_id,source,action,target_kind,target_id,run_id,phase,at_ms) VALUES(?,?,?,?,?,?,?,?,?,?)`, record.TenantID, "ev"+rand.Text(), actor, "kernel_update", action, "device", record.DeviceID, record.RunID, record.State, time.Now().UnixMilli())
	return err
}
