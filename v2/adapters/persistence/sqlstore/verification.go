package store

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"time"

	"autogov1/v2/core/execution"
	"autogov1/v2/core/operation"
)

func (d *DB) initVerifications(ctx context.Context) error {
	_, err := d.db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS execution_verifications(tenant_id VARCHAR(64) NOT NULL,run_id VARCHAR(96) NOT NULL,version BIGINT NOT NULL,body BLOB NOT NULL,PRIMARY KEY(tenant_id,run_id,version))`)
	return err
}

// SaveVerification 将不可变核对版本和审计一同提交；并发修正必须重新读取版本。
func (d *DB) SaveVerification(ctx context.Context, value execution.Verification, expected int64) (execution.Verification, error) {
	if err := d.validateVerification(ctx, value, expected); err != nil {
		return value, err
	}
	tx, err := d.db.BeginTx(ctx, nil)
	if err != nil {
		return value, err
	}
	defer tx.Rollback()
	if err := d.dispatchGuard(ctx, tx); err != nil {
		return value, err
	}
	value, err = d.saveVerificationTx(ctx, tx, value, expected)
	if err != nil {
		return value, err
	}
	if err := stopSupersededVerificationJobsTx(ctx, tx, value); err != nil {
		return value, err
	}
	return value, tx.Commit()
}

func (d *DB) validateVerification(ctx context.Context, value execution.Verification, expected int64) error {
	automatic := value.Source == "tool_rule"
	if value.TenantID == "" || value.RunID == "" || value.ActorID == "" || expected < 0 || expected >= 1000 || (value.Source != "human" && !automatic) || (value.Verdict != "confirmed" && value.Verdict != "rejected" && !(automatic && value.Verdict == "inconclusive")) || len(value.Note) < 1 || len(value.Note) > 2000 || len(value.Evidence) < 1 || len(value.Evidence) > 20 {
		return execution.ErrConflict
	}
	if automatic {
		if value.RuleID == "" || value.RuleVersion == "" || len(value.RuleDigest) != 64 || value.OperationID == "" || len(value.CheckID) < 16 || len(value.CheckID) > 64 {
			return execution.ErrConflict
		}
		// 仓库再次核验工具来源，客户端自报的输出不能伪装成自动核对。
		record, err := d.GetOperation(ctx, value.TenantID, value.OperationID)
		if err != nil || !record.ReadOnly || record.State != operation.Succeeded || record.ActorID != value.ActorID {
			return execution.ErrConflict
		}
	} else if value.RuleID != "" || value.RuleVersion != "" || value.RuleDigest != "" || value.OperationID != "" || value.CheckID != "" {
		return execution.ErrConflict
	}
	return nil
}

func (d *DB) saveVerificationTx(ctx context.Context, tx *sql.Tx, value execution.Verification, expected int64) (execution.Verification, error) {
	var state execution.State
	var version int64
	if err := tx.QueryRowContext(ctx, `SELECT state,version FROM execution_runs WHERE tenant_id=? AND id=?`, value.TenantID, value.RunID).Scan(&state, &version); err != nil {
		return value, execution.ErrNotFound
	}
	if state != execution.Completed || version != value.RunVersion {
		return value, execution.ErrConflict
	}
	var current int64
	if err := tx.QueryRowContext(ctx, `SELECT COALESCE(MAX(version),0) FROM execution_verifications WHERE tenant_id=? AND run_id=?`, value.TenantID, value.RunID).Scan(&current); err != nil {
		return value, err
	}
	if current != expected {
		return value, execution.ErrConflict
	}
	// 事务内再次校验引用，避免授权校验到提交之间证据已被清理。
	seen := map[string]bool{}
	for _, item := range value.Evidence {
		if item.ID == "" || seen[item.ID] {
			return value, execution.ErrConflict
		}
		seen[item.ID] = true
		var digest string
		if err := tx.QueryRowContext(ctx, `SELECT digest FROM execution_artifacts WHERE tenant_id=? AND run_id=? AND id=? AND expires_at>?`, value.TenantID, value.RunID, item.ID, time.Now().UnixMilli()).Scan(&digest); err != nil || digest != item.SHA256 {
			return value, execution.ErrConflict
		}
	}
	value.Version = expected + 1
	value.CreatedAt = time.Now().UnixMilli()
	// 私有字段参与加密绑定，读取时必须核验，防止跨租户替换密文。
	body, err := json.Marshal(struct {
		Tenant string                 `json:"tenant"`
		Value  execution.Verification `json:"value"`
	}{value.TenantID, value})
	if err != nil {
		return value, err
	}
	sealed := SealSecret(string(body))
	if len(sealed) == 0 {
		return value, execution.ErrConflict
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO execution_verifications(tenant_id,run_id,version,body) VALUES(?,?,?,?)`, value.TenantID, value.RunID, value.Version, sealed); err != nil {
		return value, execution.ErrConflict
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO interaction_events(tenant_id,id,actor_id,source,action,target_kind,target_id,run_id,phase,at_ms) VALUES(?,?,?,?,?,?,?,?,?,?)`, value.TenantID, "ev"+rand.Text(), value.ActorID, "verification", "run.verify."+value.Verdict, "run", value.RunID, value.RunID, "returned", value.CreatedAt); err != nil {
		return value, err
	}
	return value, nil
}

func (d *DB) RunVerifications(ctx context.Context, tenant, runID string) ([]execution.Verification, error) {
	items := []execution.Verification{}
	if tenant == "" || runID == "" {
		return items, execution.ErrNotFound
	}
	rows, err := d.db.QueryContext(ctx, `SELECT version,body FROM execution_verifications WHERE tenant_id=? AND run_id=? ORDER BY version DESC LIMIT 100`, tenant, runID)
	if err != nil {
		return items, err
	}
	defer rows.Close()
	for rows.Next() {
		var version int64
		var sealed []byte
		if err := rows.Scan(&version, &sealed); err != nil {
			return items, err
		}
		body, err := OpenSecret(sealed)
		if err != nil {
			return items, err
		}
		var decoded struct {
			Tenant string                 `json:"tenant"`
			Value  execution.Verification `json:"value"`
		}
		if json.Unmarshal([]byte(body), &decoded) != nil || decoded.Tenant != tenant || decoded.Value.RunID != runID || decoded.Value.Version != version {
			return items, execution.ErrConflict
		}
		decoded.Value.TenantID = tenant
		items = append(items, decoded.Value)
	}
	return items, rows.Err()
}
