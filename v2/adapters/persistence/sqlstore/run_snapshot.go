package store

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"

	"autogov1/v2/core/execution"
)

type boundSnapshot struct {
	Tenant   string              `json:"tenant"`
	RunID    string              `json:"runId"`
	Snapshot *execution.Snapshot `json:"snapshot"`
}

// insertRunSnapshot 与运行预约共用事务，缺少密钥时禁止把敏感输入降级为明文。
func (d *DB) insertRunSnapshot(ctx context.Context, tx *sql.Tx, run execution.Run) error {
	if run.Snapshot == nil {
		return nil
	}
	body, err := json.Marshal(boundSnapshot{run.TenantID, run.ID, run.Snapshot})
	if err != nil {
		return err
	}
	if len(body) > 4<<20 {
		return fmt.Errorf("运行快照超过大小限制")
	}
	sealed := SealSecret(string(body))
	if len(sealed) == 0 {
		return fmt.Errorf("运行快照加密不可用")
	}
	digest := sha256.Sum256(body)
	_, err = tx.ExecContext(ctx, `INSERT INTO execution_run_snapshots(tenant_id,run_id,digest,body) VALUES(?,?,?,?)`, run.TenantID, run.ID, hex.EncodeToString(digest[:]), sealed)
	if err != nil {
		return err
	}
	return d.insertResultArchive(ctx, tx, run)
}

func (d *DB) GetRunSnapshot(ctx context.Context, tenant, id string) (*execution.Snapshot, error) {
	if tenant == "" || id == "" {
		return nil, execution.ErrNotFound
	}
	var body []byte
	var expected string
	err := d.db.QueryRowContext(ctx, `SELECT digest,body FROM execution_run_snapshots WHERE tenant_id=? AND run_id=?`, tenant, id).Scan(&expected, &body)
	if err == sql.ErrNoRows {
		return nil, execution.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	plain, err := OpenSecret(body)
	if err != nil {
		return nil, fmt.Errorf("运行快照解密失败")
	}
	digest := sha256.Sum256([]byte(plain))
	if hex.EncodeToString(digest[:]) != expected {
		return nil, fmt.Errorf("运行快照摘要不一致")
	}
	var stored boundSnapshot
	if err := json.Unmarshal([]byte(plain), &stored); err != nil {
		return nil, err
	}
	if stored.Tenant != tenant || stored.RunID != id || stored.Snapshot == nil {
		return nil, execution.ErrNotFound
	}
	return stored.Snapshot, nil
}
