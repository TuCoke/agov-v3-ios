package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"autogov1/v2/core/operation"
)

func (d *DB) InitOperations(ctx context.Context) error {
	for _, statement := range []string{
		`CREATE TABLE IF NOT EXISTS operations (tenant_id VARCHAR(64) NOT NULL,id VARCHAR(96) NOT NULL,idem_key VARCHAR(96) NOT NULL,fingerprint VARCHAR(64) NOT NULL,body TEXT NOT NULL,state VARCHAR(24) NOT NULL,version BIGINT NOT NULL,created_at BIGINT NOT NULL,PRIMARY KEY(tenant_id,id),UNIQUE(tenant_id,idem_key))`,
		`CREATE TABLE IF NOT EXISTS operation_events (tenant_id VARCHAR(64) NOT NULL,operation_id VARCHAR(96) NOT NULL,seq BIGINT NOT NULL,body TEXT NOT NULL,PRIMARY KEY(tenant_id,operation_id,seq))`,
		`CREATE TABLE IF NOT EXISTS operation_targets (tenant_id VARCHAR(64) NOT NULL,target_kind VARCHAR(32) NOT NULL,target_id VARCHAR(128) NOT NULL,operation_id VARCHAR(96) NOT NULL,PRIMARY KEY(tenant_id,target_kind,target_id))`,
		`CREATE TABLE IF NOT EXISTS operation_outputs(tenant_id VARCHAR(64) NOT NULL,operation_id VARCHAR(96) NOT NULL,body LONGBLOB NOT NULL,PRIMARY KEY(tenant_id,operation_id))`,
	} {
		if _, err := d.db.ExecContext(ctx, statement); err != nil {
			return fmt.Errorf("操作表初始化失败: %w", err)
		}
	}
	return d.initOperationBudget(ctx)
}

func decodeOperation(row interface{ Scan(...any) error }, tenant string) (operation.Record, error) {
	var body string
	var r operation.Record
	if err := row.Scan(&body); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return r, operation.ErrNotFound
		}
		return r, err
	}
	if err := json.Unmarshal([]byte(body), &r); err != nil {
		return r, err
	}
	r.TenantID = tenant
	return r, nil
}

func (d *DB) ReserveOperation(ctx context.Context, r operation.Record, key, digest string) (operation.Record, bool, error) {
	if r.TenantID == "" || r.ID == "" || key == "" || len(key) > 96 || len(digest) != 64 || r.State != operation.Queued || r.Version != 1 {
		return operation.Record{}, false, operation.ErrInvalid
	}
	body, err := json.Marshal(r)
	if err != nil {
		return r, false, err
	}
	tx, err := d.db.BeginTx(ctx, nil)
	if err != nil {
		return r, false, err
	}
	defer tx.Rollback()
	_, err = tx.ExecContext(ctx, `INSERT INTO operations(tenant_id,id,idem_key,fingerprint,body,state,version,created_at) VALUES(?,?,?,?,?,?,?,?)`, r.TenantID, r.ID, key, digest, string(body), r.State, r.Version, r.CreatedAt)
	if err != nil {
		_ = tx.Rollback()
		var previousBody, previousDigest string
		if queryErr := d.db.QueryRowContext(ctx, `SELECT body,fingerprint FROM operations WHERE tenant_id=? AND idem_key=?`, r.TenantID, key).Scan(&previousBody, &previousDigest); queryErr != nil {
			return r, false, err
		}
		if previousDigest != digest {
			return r, false, operation.ErrConflict
		}
		var previous operation.Record
		if err := json.Unmarshal([]byte(previousBody), &previous); err != nil {
			return r, false, err
		}
		previous.TenantID = r.TenantID
		return previous, false, nil
	}
	if err := d.reserveOperationBudgetTx(ctx, tx, r); err != nil {
		return r, false, err
	}
	if err := insertOperationEvent(ctx, tx, r); err != nil {
		return r, false, err
	}
	return r, true, tx.Commit()
}

func insertOperationEvent(ctx context.Context, tx *sql.Tx, r operation.Record) error {
	event := operation.Event{OperationID: r.ID, Sequence: r.Version, State: r.State, At: r.UpdatedAt, ErrorCode: r.ErrorCode, ActorID: r.ActorID, Note: r.ResolutionNote}
	if r.ResolvedBy != "" {
		event.ActorID = r.ResolvedBy
	}
	body, err := json.Marshal(event)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO operation_events(tenant_id,operation_id,seq,body) VALUES(?,?,?,?)`, r.TenantID, r.ID, r.Version, string(body))
	return err
}

func (d *DB) ChangeOperation(ctx context.Context, tenant, id string, from, to operation.State, code string) (operation.Record, error) {
	return d.changeOperation(ctx, tenant, id, from, to, code, nil)
}

func (d *DB) ChangeOperationResult(ctx context.Context, tenant, id string, from, to operation.State, code string, output json.RawMessage) (operation.Record, error) {
	return d.changeOperation(ctx, tenant, id, from, to, code, output)
}

func (d *DB) changeOperation(ctx context.Context, tenant, id string, from, to operation.State, code string, output json.RawMessage) (operation.Record, error) {
	if tenant == "" || !((from == operation.Queued && (to == operation.Running || to == operation.Failed)) || (from == operation.Running && (to == operation.Succeeded || to == operation.Failed || to == operation.Unknown))) {
		return operation.Record{}, operation.ErrConflict
	}
	tx, err := d.db.BeginTx(ctx, nil)
	if err != nil {
		return operation.Record{}, err
	}
	defer tx.Rollback()
	if err := d.dispatchGuard(ctx, tx); err != nil {
		return operation.Record{}, err
	}
	r, err := decodeOperation(tx.QueryRowContext(ctx, `SELECT body FROM operations WHERE tenant_id=? AND id=?`, tenant, id), tenant)
	if err != nil {
		return r, err
	}
	if r.State != from {
		return r, operation.ErrConflict
	}
	if to == operation.Running {
		if err := d.startOperationBudgetTx(ctx, tx, r); err != nil {
			return r, err
		}
	}
	previousVersion := r.Version
	r.Version++
	r.State = to
	r.ErrorCode = code
	r.UpdatedAt = time.Now().UnixMilli()
	body, err := json.Marshal(r)
	if err != nil {
		return r, err
	}
	result, err := tx.ExecContext(ctx, `UPDATE operations SET body=?,state=?,version=? WHERE tenant_id=? AND id=? AND version=? AND state=?`, string(body), r.State, r.Version, tenant, id, previousVersion, from)
	if err != nil {
		return r, err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return r, err
	}
	if n != 1 {
		return r, operation.ErrConflict
	}
	if err := insertOperationEvent(ctx, tx, r); err != nil {
		return r, err
	}
	if to == operation.Succeeded && len(output) > 0 {
		if len(output) > 2<<20 || !json.Valid(output) {
			return r, operation.ErrInvalid
		}
		body, _ := json.Marshal(struct {
			Tenant    string
			Operation string
			Output    json.RawMessage
		}{tenant, id, output})
		sealed := SealSecret(string(body))
		if len(sealed) == 0 {
			return r, fmt.Errorf("操作结果加密不可用")
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO operation_outputs(tenant_id,operation_id,body) VALUES(?,?,?)`, tenant, id, sealed); err != nil {
			return r, err
		}
	}
	if to == operation.Succeeded || to == operation.Failed {
		if _, err := tx.ExecContext(ctx, `DELETE FROM operation_targets WHERE tenant_id=? AND target_kind=? AND target_id=? AND operation_id=?`, tenant, r.Target.Kind, r.Target.ID, r.ID); err != nil {
			return r, err
		}
	}
	if to != operation.Running {
		if _, err := tx.ExecContext(ctx, `DELETE FROM operation_slots WHERE tenant_id=? AND operation_id=?`, tenant, id); err != nil {
			return r, err
		}
	}
	return r, tx.Commit()
}

// AcquireOperationTarget 不根据时间自行抢占。结果未知或执行进程失联时保留控制权，等待核对。
func (d *DB) AcquireOperationTarget(ctx context.Context, r operation.Record) (bool, error) {
	if r.TenantID == "" || r.ID == "" || r.Target.Kind == "" || r.Target.ID == "" {
		return false, operation.ErrInvalid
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
	var valid int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM operations r JOIN operation_slots s ON s.tenant_id=r.tenant_id AND s.operation_id=r.id WHERE r.tenant_id=? AND r.id=? AND r.state='queued' AND s.expires_at>?`, r.TenantID, r.ID, now).Scan(&valid); err != nil {
		return false, err
	}
	if valid != 1 {
		return false, operation.ErrConflict
	}
	var owner string
	err = tx.QueryRowContext(ctx, `SELECT operation_id FROM operation_targets WHERE tenant_id=? AND target_kind=? AND target_id=?`, r.TenantID, r.Target.Kind, r.Target.ID).Scan(&owner)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return false, err
	}
	if err == nil {
		if owner == r.ID {
			return true, nil
		}
		// 【独占跟着"活着的操作"走】。原来只要这一行存在就判 target_busy,
		// 不管占用它的操作是不是早就卡死/超时了 —— 于是一条卡住的操作(实测是
		// ime_on 在设备侧等输入法就绪)会把整台设备挡到永远,后续每条命令都
		// 立刻返回 target_busy,而且没有任何自愈路径。
		// 这里核对占用者是否仍然是"排队/执行中且名额未过期":不是的话就是残留,
		// 直接接管,和过期租约可接管是同一条原则。
		var alive int
		if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM operations o JOIN operation_slots s ON s.tenant_id=o.tenant_id AND s.operation_id=o.id WHERE o.tenant_id=? AND o.id=? AND o.state IN ('queued','running') AND s.expires_at>?`, r.TenantID, owner, now).Scan(&alive); err != nil {
			return false, err
		}
		if alive == 1 {
			return false, nil
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM operation_targets WHERE tenant_id=? AND target_kind=? AND target_id=? AND operation_id=?`, r.TenantID, r.Target.Kind, r.Target.ID, owner); err != nil {
			return false, err
		}
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO operation_targets(tenant_id,target_kind,target_id,operation_id) VALUES(?,?,?,?)`, r.TenantID, r.Target.Kind, r.Target.ID, r.ID); err != nil {
		return false, err
	}
	return true, tx.Commit()
}

func (d *DB) ReleaseOperationTarget(ctx context.Context, tenant string, target operation.Target, id string) error {
	if tenant == "" || id == "" {
		return operation.ErrInvalid
	}
	tx, err := d.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := d.dispatchGuard(ctx, tx); err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `DELETE FROM operation_targets WHERE tenant_id=? AND target_kind=? AND target_id=? AND operation_id=?`, tenant, target.Kind, target.ID, id)
	if err != nil {
		return err
	}
	return tx.Commit()
}

// ResolveOperation 将人工核对结果和控制权释放原子提交，旧版本请求不能覆盖后续核对。
func (d *DB) ResolveOperation(ctx context.Context, tenant, id string, version int64, to operation.State, actor, note string) (operation.Record, error) {
	if tenant == "" || actor == "" || note == "" || len(note) > 1024 || (to != operation.Succeeded && to != operation.Failed) {
		return operation.Record{}, operation.ErrInvalid
	}
	tx, err := d.db.BeginTx(ctx, nil)
	if err != nil {
		return operation.Record{}, err
	}
	defer tx.Rollback()
	if err := d.dispatchGuard(ctx, tx); err != nil {
		return operation.Record{}, err
	}
	r, err := decodeOperation(tx.QueryRowContext(ctx, `SELECT body FROM operations WHERE tenant_id=? AND id=?`, tenant, id), tenant)
	if err != nil {
		return r, err
	}
	if r.State != operation.Unknown || r.Version != version {
		return r, operation.ErrConflict
	}
	r.State = to
	r.Version++
	r.ErrorCode = "manually_reconciled"
	r.UpdatedAt = time.Now().UnixMilli()
	r.ResolvedBy = actor
	r.ResolutionNote = note
	body, err := json.Marshal(r)
	if err != nil {
		return r, err
	}
	result, err := tx.ExecContext(ctx, `UPDATE operations SET body=?,state=?,version=? WHERE tenant_id=? AND id=? AND version=? AND state=?`, string(body), to, r.Version, tenant, id, version, operation.Unknown)
	if err != nil {
		return r, err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return r, err
	}
	if n != 1 {
		return r, operation.ErrConflict
	}
	if err := insertOperationEvent(ctx, tx, r); err != nil {
		return r, err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM operation_targets WHERE tenant_id=? AND target_kind=? AND target_id=? AND operation_id=?`, tenant, r.Target.Kind, r.Target.ID, id); err != nil {
		return r, err
	}
	return r, tx.Commit()
}

// InterruptOperations 仅用于确认独占后的启动恢复，不重放任何第三方副作用。
func (d *DB) InterruptOperations(ctx context.Context) error {
	rows, err := d.db.QueryContext(ctx, `SELECT tenant_id,body FROM operations WHERE state IN (?,?)`, operation.Queued, operation.Running)
	if err != nil {
		return err
	}
	var pending []operation.Record
	for rows.Next() {
		var tenant, body string
		if err := rows.Scan(&tenant, &body); err != nil {
			rows.Close()
			return err
		}
		var r operation.Record
		if err := json.Unmarshal([]byte(body), &r); err != nil {
			rows.Close()
			return err
		}
		r.TenantID = tenant
		pending = append(pending, r)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return err
	}
	for _, r := range pending {
		state := operation.Unknown
		if r.State == operation.Queued {
			state = operation.Failed
		}
		if _, err := d.ChangeOperation(ctx, r.TenantID, r.ID, r.State, state, "executor_interrupted"); err != nil {
			return err
		}
	}
	return nil
}

func (d *DB) GetOperation(ctx context.Context, tenant, id string) (operation.Record, error) {
	if tenant == "" {
		return operation.Record{}, operation.ErrNotFound
	}
	return decodeOperation(d.db.QueryRowContext(ctx, `SELECT body FROM operations WHERE tenant_id=? AND id=?`, tenant, id), tenant)
}

func (d *DB) ListOperations(ctx context.Context, tenant string, limit int) ([]operation.Record, error) {
	if tenant == "" {
		return nil, operation.ErrNotFound
	}
	if limit < 1 || limit > 500 {
		limit = 100
	}
	rows, err := d.db.QueryContext(ctx, `SELECT body FROM operations WHERE tenant_id=? ORDER BY created_at DESC,id DESC LIMIT ?`, tenant, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []operation.Record{}
	for rows.Next() {
		r, err := decodeOperation(rows, tenant)
		if err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func (d *DB) OperationEvents(ctx context.Context, tenant, id string) ([]operation.Event, error) {
	if _, err := d.GetOperation(ctx, tenant, id); err != nil {
		return nil, err
	}
	rows, err := d.db.QueryContext(ctx, `SELECT body FROM operation_events WHERE tenant_id=? AND operation_id=? ORDER BY seq`, tenant, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []operation.Event{}
	for rows.Next() {
		var body string
		if err := rows.Scan(&body); err != nil {
			return nil, err
		}
		var event operation.Event
		if err := json.Unmarshal([]byte(body), &event); err != nil {
			return nil, err
		}
		out = append(out, event)
	}
	return out, rows.Err()
}

var _ operation.Store = (*DB)(nil)

func (d *DB) OperationOutput(ctx context.Context, tenant, id string) (json.RawMessage, error) {
	var sealed []byte
	err := d.db.QueryRowContext(ctx, `SELECT body FROM operation_outputs WHERE tenant_id=? AND operation_id=?`, tenant, id).Scan(&sealed)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	plain, err := OpenSecret(sealed)
	if err != nil {
		return nil, err
	}
	var bound struct {
		Tenant    string
		Operation string
		Output    json.RawMessage
	}
	if json.Unmarshal([]byte(plain), &bound) != nil || bound.Tenant != tenant || bound.Operation != id {
		return nil, operation.ErrNotFound
	}
	return bound.Output, nil
}
