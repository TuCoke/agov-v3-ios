package store

import (
	"autogov1/v2/core/artifact"
	"context"
	"database/sql"
	"time"
)

func (d *DB) initArtifacts(ctx context.Context) error {
	_, err := d.db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS execution_artifacts(tenant_id VARCHAR(64) NOT NULL,id VARCHAR(96) NOT NULL,actor_id VARCHAR(128) NOT NULL,run_id VARCHAR(96) NOT NULL,device_id VARCHAR(128) NOT NULL,media_type VARCHAR(64) NOT NULL,digest VARCHAR(64) NOT NULL,byte_size BIGINT NOT NULL,created_at BIGINT NOT NULL,expires_at BIGINT NOT NULL,PRIMARY KEY(tenant_id,id))`)
	return err
}
func (d *DB) SaveArtifact(ctx context.Context, m artifact.Metadata) error {
	tx, err := d.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var device string
	if err = tx.QueryRowContext(ctx, `SELECT device_id FROM execution_runs WHERE tenant_id=? AND id=?`, m.TenantID, m.RunID).Scan(&device); err != nil || device != m.DeviceID {
		return artifact.ErrInvalid
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO execution_artifacts(tenant_id,id,actor_id,run_id,device_id,media_type,digest,byte_size,created_at,expires_at) VALUES(?,?,?,?,?,?,?,?,?,?)`, m.TenantID, m.ID, m.ActorID, m.RunID, m.DeviceID, m.MediaType, m.SHA256, m.Size, m.CreatedAt, m.ExpiresAt)
	if err != nil {
		return err
	}
	return tx.Commit()
}

const artifactColumns = `id,actor_id,run_id,device_id,media_type,digest,byte_size,created_at,expires_at`

func scanArtifact(row interface{ Scan(...any) error }, tenant string) (artifact.Metadata, error) {
	m := artifact.Metadata{TenantID: tenant}
	err := row.Scan(&m.ID, &m.ActorID, &m.RunID, &m.DeviceID, &m.MediaType, &m.SHA256, &m.Size, &m.CreatedAt, &m.ExpiresAt)
	return m, err
}
func (d *DB) GetArtifact(ctx context.Context, tenant, id string) (artifact.Metadata, error) {
	if tenant == "" {
		return artifact.Metadata{}, artifact.ErrInvalid
	}
	m, err := scanArtifact(d.db.QueryRowContext(ctx, `SELECT `+artifactColumns+` FROM execution_artifacts WHERE tenant_id=? AND id=? AND expires_at>?`, tenant, id, time.Now().UnixMilli()), tenant)
	if err == sql.ErrNoRows {
		return m, artifact.ErrInvalid
	}
	return m, err
}
func (d *DB) RunArtifacts(ctx context.Context, tenant, run string) ([]artifact.Metadata, error) {
	items := []artifact.Metadata{}
	if tenant == "" || run == "" {
		return items, artifact.ErrInvalid
	}
	rows, err := d.db.QueryContext(ctx, `SELECT `+artifactColumns+` FROM execution_artifacts WHERE tenant_id=? AND run_id=? AND expires_at>? ORDER BY created_at,id LIMIT 1000`, tenant, run, time.Now().UnixMilli())
	if err != nil {
		return items, err
	}
	defer rows.Close()
	for rows.Next() {
		m, err := scanArtifact(rows, tenant)
		if err != nil {
			return items, err
		}
		items = append(items, m)
	}
	return items, rows.Err()
}

// ExpiredArtifacts 只供可信后台保留服务调用，不作为跨租户 HTTP 查询接口。
func (d *DB) ExpiredArtifacts(ctx context.Context, before int64, limit int) ([]artifact.Metadata, error) {
	if limit < 1 || limit > 1000 {
		limit = 100
	}
	rows, err := d.db.QueryContext(ctx, `SELECT tenant_id,`+artifactColumns+` FROM execution_artifacts WHERE expires_at<=? ORDER BY expires_at,id LIMIT ?`, before, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []artifact.Metadata{}
	for rows.Next() {
		var m artifact.Metadata
		if err := rows.Scan(&m.TenantID, &m.ID, &m.ActorID, &m.RunID, &m.DeviceID, &m.MediaType, &m.SHA256, &m.Size, &m.CreatedAt, &m.ExpiresAt); err != nil {
			return nil, err
		}
		items = append(items, m)
	}
	return items, rows.Err()
}
func (d *DB) DeleteExpiredArtifact(ctx context.Context, m artifact.Metadata, before int64) error {
	_, err := d.db.ExecContext(ctx, `DELETE FROM execution_artifacts WHERE tenant_id=? AND id=? AND expires_at=? AND expires_at<=?`, m.TenantID, m.ID, m.ExpiresAt, before)
	return err
}
