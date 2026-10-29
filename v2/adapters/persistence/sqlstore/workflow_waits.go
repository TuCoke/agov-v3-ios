package store

import (
	"autogov1/v2/core/execution"
	"autogov1/v2/core/workflow"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"time"
)

func (d *DB) initWorkflowWaits(ctx context.Context) error {
	_, err := d.db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS workflow_waits(tenant_id VARCHAR(64) NOT NULL,id VARCHAR(96) NOT NULL,run_id VARCHAR(96) NOT NULL,step_no INT NOT NULL,kind VARCHAR(24) NOT NULL,state VARCHAR(24) NOT NULL,version BIGINT NOT NULL,expires_at BIGINT NOT NULL,token_hash VARCHAR(64) NOT NULL,body LONGBLOB NOT NULL,PRIMARY KEY(tenant_id,id),UNIQUE(tenant_id,run_id,step_no),UNIQUE(token_hash))`)
	return err
}
func (d *DB) CreateWait(ctx context.Context, w workflow.Wait, tokenHash string) error {
	tx, err := d.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := d.dispatchGuard(ctx, tx); err != nil {
		return err
	}
	if lease, ok := execution.DispatchLeaseFromContext(ctx); ok {
		now, err := d.dispatchNow(ctx, tx)
		if err != nil {
			return err
		}
		if lease.TenantID != w.TenantID || lease.RunID != w.RunID {
			return workflow.ErrWait
		}
		if err := d.validateDispatchLease(ctx, tx, lease, now); err != nil {
			return err
		}
	}
	var state string
	if err := tx.QueryRowContext(ctx, `SELECT state FROM execution_runs WHERE tenant_id=? AND id=?`, w.TenantID, w.RunID).Scan(&state); err != nil || state != "running" {
		return workflow.ErrWait
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO workflow_waits(tenant_id,id,run_id,step_no,kind,state,version,expires_at,token_hash,body) VALUES(?,?,?,?,?,?,?,?,?,?)`, w.TenantID, w.ID, w.RunID, w.Step, w.Kind, w.State, w.Version, w.ExpiresAt, tokenHash, []byte{})
	if err != nil {
		return workflow.ErrWait
	}
	return tx.Commit()
}

const waitColumns = `tenant_id,id,run_id,step_no,kind,state,version,expires_at,body`

func scanWait(row interface{ Scan(...any) error }) (workflow.Wait, error) {
	var w workflow.Wait
	var sealed []byte
	err := row.Scan(&w.TenantID, &w.ID, &w.RunID, &w.Step, &w.Kind, &w.State, &w.Version, &w.ExpiresAt, &sealed)
	if err != nil {
		return w, err
	}
	if len(sealed) > 0 {
		plain, err := OpenSecret(sealed)
		if err != nil {
			return w, err
		}
		var bound struct {
			Tenant string
			ID     string
			Output json.RawMessage
		}
		if json.Unmarshal([]byte(plain), &bound) != nil || bound.Tenant != w.TenantID || bound.ID != w.ID {
			return w, workflow.ErrWait
		}
		w.Output = bound.Output
	}
	return w, nil
}
func (d *DB) GetWait(ctx context.Context, tenant, id string) (workflow.Wait, error) {
	return scanWait(d.db.QueryRowContext(ctx, `SELECT `+waitColumns+` FROM workflow_waits WHERE tenant_id=? AND id=?`, tenant, id))
}
func (d *DB) RunWaits(ctx context.Context, tenant, run string) ([]workflow.Wait, error) {
	items := []workflow.Wait{}
	rows, err := d.db.QueryContext(ctx, `SELECT `+waitColumns+` FROM workflow_waits WHERE tenant_id=? AND run_id=? ORDER BY step_no LIMIT 1000`, tenant, run)
	if err != nil {
		return items, err
	}
	defer rows.Close()
	for rows.Next() {
		w, err := scanWait(rows)
		if err != nil {
			return items, err
		}
		items = append(items, w)
	}
	return items, rows.Err()
}
func (d *DB) ResolveWait(ctx context.Context, tenant, id string, expected int64, output json.RawMessage, actor string) (workflow.Wait, error) {
	if tenant == "" || actor == "" || len(actor) > 128 || len(output) > 64<<10 || !json.Valid(output) {
		return workflow.Wait{}, workflow.ErrWait
	}
	tx, err := d.db.BeginTx(ctx, nil)
	if err != nil {
		return workflow.Wait{}, err
	}
	defer tx.Rollback()
	if err := d.dispatchGuard(ctx, tx); err != nil {
		return workflow.Wait{}, err
	}
	now, err := d.dispatchNow(ctx, tx)
	if err != nil {
		return workflow.Wait{}, err
	}
	w, err := scanWait(tx.QueryRowContext(ctx, `SELECT `+waitColumns+` FROM workflow_waits WHERE tenant_id=? AND id=?`+d.forUpdate(), tenant, id))
	if err != nil || w.State != "pending" || w.Version != expected || now >= w.ExpiresAt {
		return w, workflow.ErrWait
	}
	var state string
	if err = tx.QueryRowContext(ctx, `SELECT state FROM execution_runs WHERE tenant_id=? AND id=?`, tenant, w.RunID).Scan(&state); err != nil || (state != "running" && state != "waiting") {
		return w, workflow.ErrWait
	}
	body, _ := json.Marshal(struct {
		Tenant string
		ID     string
		Output json.RawMessage
	}{tenant, id, output})
	sealed := SealSecret(string(body))
	if len(sealed) == 0 {
		return w, workflow.ErrWait
	}
	res, err := tx.ExecContext(ctx, `UPDATE workflow_waits SET state='returned',version=version+1,body=? WHERE tenant_id=? AND id=? AND state='pending' AND version=?`, sealed, tenant, id, expected)
	if err != nil {
		return w, err
	}
	n, err := res.RowsAffected()
	if err != nil || n != 1 {
		return w, workflow.ErrWait
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO interaction_events(tenant_id,id,actor_id,source,action,target_kind,target_id,run_id,phase,at_ms) VALUES(?,?,?,?,?,?,?,?,?,?)`, tenant, "ev"+rand.Text(), actor, "workflow", "wait.resolve", "wait", id, w.RunID, "returned", time.Now().UnixMilli())
	if err != nil {
		return w, err
	}
	w.Version++
	w.State = "returned"
	w.Output = output
	return w, tx.Commit()
}
func (d *DB) CallbackWait(ctx context.Context, token string, output json.RawMessage) (workflow.Wait, error) {
	if len(token) < 40 || len(token) > 128 {
		return workflow.Wait{}, workflow.ErrWait
	}
	hash := sha256.Sum256([]byte(token))
	var tenant, id string
	var version int64
	err := d.db.QueryRowContext(ctx, `SELECT tenant_id,id,version FROM workflow_waits WHERE token_hash=? AND kind='callback' AND state='pending'`, hex.EncodeToString(hash[:])).Scan(&tenant, &id, &version)
	if err == sql.ErrNoRows {
		return workflow.Wait{}, workflow.ErrWait
	}
	if err != nil {
		return workflow.Wait{}, err
	}
	return d.ResolveWait(ctx, tenant, id, version, output, "external-callback")
}
