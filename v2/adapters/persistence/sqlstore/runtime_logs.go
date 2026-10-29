package store

import (
	"autogov1/v2/core/audit"
	"context"
	"encoding/json"
	"fmt"
	"time"
)

type boundRuntimeLog struct {
	Tenant string           `json:"tenant"`
	Log    audit.RuntimeLog `json:"log"`
}

func (d *DB) initRuntimeLogs(ctx context.Context) error {
	if _, err := d.db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS runtime_logs(tenant_id VARCHAR(64) NOT NULL,id VARCHAR(64) NOT NULL,device_id VARCHAR(128) NOT NULL,actor_id VARCHAR(128) NOT NULL,at_ms BIGINT NOT NULL,expires_at BIGINT NOT NULL,body LONGBLOB NOT NULL,PRIMARY KEY(tenant_id,id))`); err != nil {
		return err
	}
	if err := d.ensureRuntimeIndex(ctx, "runtime_logs", "runtime_log_history", "tenant_id,at_ms,id"); err != nil {
		return err
	}
	return d.ensureRuntimeIndex(ctx, "runtime_logs", "runtime_log_expiry", "expires_at")
}

// AppendRuntimeLogs 加密正文并绑定身份；诊断写入失败不得伪装成审计成功。
func (d *DB) AppendRuntimeLogs(ctx context.Context, entries []audit.RuntimeLog, retention time.Duration) error {
	if len(entries) == 0 {
		return nil
	}
	if len(entries) > 100 || retention < time.Hour || retention > 365*24*time.Hour {
		return fmt.Errorf("日志批次或保留期限无效")
	}
	tx, err := d.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, e := range entries {
		if e.TenantID == "" || len(e.TenantID) > 64 || e.ID == "" || len(e.ID) > 64 || len(e.DeviceID) > 128 || len(e.ActorID) > 128 || e.At <= 0 || len(e.Text) > 8192 {
			return fmt.Errorf("日志元数据无效")
		}
		switch e.Level {
		case "info", "ok", "warn", "err":
		default:
			return fmt.Errorf("日志级别无效")
		}
		raw, err := json.Marshal(boundRuntimeLog{e.TenantID, e})
		if err != nil {
			return err
		}
		sealed := SealSecret(string(raw))
		if len(sealed) == 0 {
			return fmt.Errorf("日志加密不可用")
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO runtime_logs(tenant_id,id,device_id,actor_id,at_ms,expires_at,body) VALUES(?,?,?,?,?,?,?)`, e.TenantID, e.ID, e.DeviceID, e.ActorID, e.At, e.At+retention.Milliseconds(), sealed); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// RuntimeLogs 先按租户和时间分页；当前设备范围由调用方再过滤，游标仍推进避免死循环。
func (d *DB) RuntimeLogs(ctx context.Context, tenant, device string, beforeAt int64, beforeID string, limit int) (audit.RuntimeLogPage, error) {
	page := audit.RuntimeLogPage{Items: []audit.RuntimeLog{}}
	if tenant == "" {
		return page, ErrForbidden
	}
	if limit < 1 || limit > 500 {
		limit = 100
	}
	query := `SELECT id,device_id,actor_id,at_ms,body FROM runtime_logs WHERE tenant_id=? AND expires_at>?`
	args := []any{tenant, time.Now().UnixMilli()}
	if device != "" {
		query += ` AND device_id=?`
		args = append(args, device)
	}
	if beforeAt > 0 {
		query += ` AND (at_ms<? OR (at_ms=? AND id<?))`
		args = append(args, beforeAt, beforeAt, beforeID)
	}
	query += ` ORDER BY at_ms DESC,id DESC LIMIT ?`
	args = append(args, limit+1)
	rows, err := d.db.QueryContext(ctx, query, args...)
	if err != nil {
		return page, err
	}
	defer rows.Close()
	for rows.Next() {
		var id, dev, actor string
		var at int64
		var box []byte
		if err := rows.Scan(&id, &dev, &actor, &at, &box); err != nil {
			return page, err
		}
		plain, err := OpenSecret(box)
		if err != nil {
			return page, fmt.Errorf("日志解密失败")
		}
		var bound boundRuntimeLog
		if err := json.Unmarshal([]byte(plain), &bound); err != nil {
			return page, err
		}
		e := bound.Log
		if bound.Tenant != tenant || e.ID != id || e.DeviceID != dev || e.ActorID != actor || e.At != at {
			return page, fmt.Errorf("日志归属校验失败")
		}
		e.TenantID = tenant
		page.Items = append(page.Items, e)
	}
	if err := rows.Err(); err != nil {
		return page, err
	}
	if len(page.Items) > limit {
		page.Items = page.Items[:limit]
		last := page.Items[limit-1]
		page.BeforeAt = last.At
		page.BeforeID = last.ID
	}
	return page, nil
}

// PruneRuntimeLogs 分批删除过期诊断日志，不删除操作审计或运行历史。
func (d *DB) PruneRuntimeLogs(ctx context.Context, limit int) (int, error) {
	if limit < 1 || limit > 1000 {
		return 0, fmt.Errorf("清理上限无效")
	}
	now := time.Now().UnixMilli()
	rows, err := d.db.QueryContext(ctx, `SELECT tenant_id,id FROM runtime_logs WHERE expires_at<=? ORDER BY expires_at LIMIT ?`, now, limit)
	if err != nil {
		return 0, err
	}
	type key struct{ tenant, id string }
	var keys []key
	for rows.Next() {
		var k key
		if err := rows.Scan(&k.tenant, &k.id); err != nil {
			rows.Close()
			return 0, err
		}
		keys = append(keys, k)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return 0, err
	}
	tx, err := d.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	n := 0
	for _, k := range keys {
		res, err := tx.ExecContext(ctx, `DELETE FROM runtime_logs WHERE tenant_id=? AND id=? AND expires_at<=?`, k.tenant, k.id, now)
		if err != nil {
			return 0, err
		}
		count, err := res.RowsAffected()
		if err != nil {
			return 0, err
		}
		n += int(count)
	}
	return n, tx.Commit()
}
