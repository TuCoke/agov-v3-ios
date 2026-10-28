package store

import (
	"autogov1/v2/core/workflow"
	"context"
	"time"
)

// InsertFlowIfAbsent 用于离线认领，不使用更新语句覆盖同名私有流程。
func (d *DB) InsertFlowIfAbsent(ctx context.Context, tenant, name, platform, intent, body, status, source string) (bool, error) {
	if tenant == "" || name == "" || body == "" {
		return false, ErrForbidden
	}
	id, err := newFlowID()
	if err != nil {
		return false, err
	}
	if status == "" {
		status = "verified"
	}
	if source == "" {
		source = "human"
	}
	now := time.Now().UnixMilli()
	canonical, _, err := workflow.Canonical([]byte(body))
	if err != nil {
		return false, err
	}
	tx, err := d.db.BeginTx(ctx, nil)
	if err != nil {
		return false, err
	}
	defer tx.Rollback()
	_, err = tx.ExecContext(ctx, `INSERT INTO flows (id,tenant_id,name,platform,intent,body,status,source,app_ver,device,success_cnt,created_at,updated_at) VALUES(?,?,?,?,?,?,?,?,?,?,0,?,?)`, id, tenant, name, platform, intent, string(canonical), status, source, "", "", now, now)
	if err == nil {
		if err := d.insertFlowRevision(ctx, tx, tenant, name, string(canonical), status, source, "", now); err != nil {
			return false, err
		}
		return true, tx.Commit()
	}
	_ = tx.Rollback()
	if _, lookupErr := d.GetFlow(ctx, tenant, name); lookupErr == nil {
		return false, nil
	}
	return false, err
}
