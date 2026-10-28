package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"time"
	"unicode/utf8"

	"autogov1/v2/core/operation"
	"autogov1/v2/core/workflow"
)

// initWorkflowVersions 在打开数据库时安装版本仓库，不改写既有迁移条目。
func (d *DB) initWorkflowVersions(ctx context.Context) error {
	_, err := d.db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS workflow_revisions (tenant_id VARCHAR(64) NOT NULL,flow_name VARCHAR(128) NOT NULL,revision VARCHAR(64) NOT NULL,body LONGTEXT NOT NULL,status VARCHAR(24) NOT NULL,source VARCHAR(24) NOT NULL,actor_id VARCHAR(64) NOT NULL,created_at BIGINT NOT NULL,PRIMARY KEY(tenant_id,flow_name,revision))`)
	return err
}

func (d *DB) insertFlowRevision(ctx context.Context, tx *sql.Tx, tenant, name, body, status, source, actor string, at int64) error {
	canonical, revision, err := workflow.Canonical([]byte(body))
	if err != nil {
		return err
	}
	statement := `INSERT INTO workflow_revisions(tenant_id,flow_name,revision,body,status,source,actor_id,created_at) VALUES(?,?,?,?,?,?,?,?) ON DUPLICATE KEY UPDATE revision=VALUES(revision)`
	if d.driver == "sqlite" {
		statement = `INSERT INTO workflow_revisions(tenant_id,flow_name,revision,body,status,source,actor_id,created_at) VALUES(?,?,?,?,?,?,?,?) ON CONFLICT(tenant_id,flow_name,revision) DO NOTHING`
	}
	_, err = tx.ExecContext(ctx, statement, tenant, name, revision, string(canonical), status, source, actor, at)
	return err
}

// SaveFlowExpected 在同一事务中保存不可变版本和当前指针；expected=* 表示仅新建。
func (d *DB) SaveFlowExpected(ctx context.Context, tenant, name, platform, intent, body, status, source, appVer, device, expected string) error {
	canonical, _, err := workflow.Canonical([]byte(body))
	if err != nil {
		return err
	}
	if name == "" || utf8.RuneCountInString(name) > 128 || len(tenant) > 64 {
		return workflow.ErrRevisionConflict
	}
	if status == "" {
		status = "verified"
	}
	if source == "" {
		source = "human"
	}
	if status != "verified" && status != "draft" {
		return workflow.ErrRevisionConflict
	}
	id, err := newFlowID()
	if err != nil {
		return err
	}
	tx, err := d.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var old, oldStatus, oldSource string
	var oldAt int64
	err = tx.QueryRowContext(ctx, `SELECT body,status,source,updated_at FROM flows WHERE tenant_id=? AND name=?`+d.forUpdate(), tenant, name).Scan(&old, &oldStatus, &oldSource, &oldAt)
	exists := err == nil
	if err != nil && err != sql.ErrNoRows {
		return err
	}
	if expected != "" {
		if expected == "*" {
			if exists {
				return workflow.ErrRevisionConflict
			}
		} else {
			_, revision, err := workflow.Canonical([]byte(old))
			if !exists || err != nil || expected != revision {
				return workflow.ErrRevisionConflict
			}
		}
	}
	actor := ""
	if p, ok := operation.PrincipalFromContext(ctx); ok && p.TenantID == tenant {
		actor = p.ActorID
	}
	if exists {
		if err := d.insertFlowRevision(ctx, tx, tenant, name, old, oldStatus, oldSource, "", oldAt); err != nil {
			return err
		}
	}
	now := time.Now().UnixMilli()
	if err := d.insertFlowRevision(ctx, tx, tenant, name, string(canonical), status, source, actor, now); err != nil {
		return err
	}
	if exists {
		_, err = tx.ExecContext(ctx, `UPDATE flows SET platform=?,intent=?,body=?,status=?,source=?,app_ver=?,device=?,updated_at=? WHERE tenant_id=? AND name=?`, platform, intent, string(canonical), status, source, appVer, device, now, tenant, name)
	} else {
		_, err = tx.ExecContext(ctx, `INSERT INTO flows(id,tenant_id,name,platform,intent,body,status,source,app_ver,device,success_cnt,created_at,updated_at) VALUES(?,?,?,?,?,?,?,?,?,?,0,?,?)`, id, tenant, name, platform, intent, string(canonical), status, source, appVer, device, now, now)
	}
	if err != nil {
		return err
	}
	return tx.Commit()
}

func (d *DB) GetFlowRevision(ctx context.Context, tenant, name, revision string) (workflow.Revision, error) {
	r := workflow.Revision{Name: name, ID: revision}
	var body string
	err := d.db.QueryRowContext(ctx, `SELECT body,status,source,actor_id,created_at FROM workflow_revisions WHERE tenant_id=? AND flow_name=? AND revision=?`, tenant, name, revision).Scan(&body, &r.Status, &r.Source, &r.ActorID, &r.CreatedAt)
	if err == sql.ErrNoRows {
		return r, ErrFlowNotFound
	}
	r.Definition = json.RawMessage(body)
	return r, err
}

func (d *DB) ListFlowRevisions(ctx context.Context, tenant, name string, limit int) ([]workflow.Revision, error) {
	if limit < 1 || limit > 200 {
		limit = 50
	}
	rows, err := d.db.QueryContext(ctx, `SELECT revision,status,source,actor_id,created_at FROM workflow_revisions WHERE tenant_id=? AND flow_name=? ORDER BY created_at DESC,revision DESC LIMIT ?`, tenant, name, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := []workflow.Revision{}
	for rows.Next() {
		r := workflow.Revision{Name: name}
		if err := rows.Scan(&r.ID, &r.Status, &r.Source, &r.ActorID, &r.CreatedAt); err != nil {
			return nil, err
		}
		result = append(result, r)
	}
	return result, rows.Err()
}

// DeleteFlowExpected 归档当前定义后仅删除当前指针，历史版本保留用于追溯。
func (d *DB) DeleteFlowExpected(ctx context.Context, tenant, name, expected string) error {
	tx, err := d.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var body, status, source string
	var at int64
	err = tx.QueryRowContext(ctx, `SELECT body,status,source,updated_at FROM flows WHERE tenant_id=? AND name=?`+d.forUpdate(), tenant, name).Scan(&body, &status, &source, &at)
	if err == sql.ErrNoRows {
		if expected != "" {
			return workflow.ErrRevisionConflict
		}
		return nil
	}
	if err != nil {
		return err
	}
	_, revision, err := workflow.Canonical([]byte(body))
	if err != nil {
		return err
	}
	if expected != "" && expected != revision {
		return workflow.ErrRevisionConflict
	}
	if err := d.insertFlowRevision(ctx, tx, tenant, name, body, status, source, "", at); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM flows WHERE tenant_id=? AND name=?`, tenant, name); err != nil {
		return err
	}
	return tx.Commit()
}
