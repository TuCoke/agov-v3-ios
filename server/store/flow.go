package store

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"time"
)

// ErrFlowNotFound 库里没这条流程。翻译自 sql.ErrNoRows,免得上层依赖 database/sql。
var ErrFlowNotFound = errors.New("流程不存在")

// 流程库的持久化。原来在每台服务端的磁盘(data/flows/*.json),现在进库 —— 见 migrate.go v12
// 的说明。这里只当【JSON 的仓库】:body 是整条 flow 的 JSON,由 flows 包序列化/反序列化;
// store 不认识 flows.Flow 这个类型(避免 store 反向依赖 flows)。
//
// 现阶段流程都【全局】(tenant_id='',和磁盘时代"流程不分租户"一致);多租户列先留着。
// name 在租户内唯一,Save 按 (tenant,name) upsert —— 和按文件名存是同一个约定。

func newFlowID() (string, error) {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("生成 flow id 失败: %w", err)
	}
	return "fl_" + hex.EncodeToString(b), nil
}

// SaveFlow upsert 一条流程(按 tenant+name)。body=整条 flow JSON。
func (d *DB) SaveFlow(ctx context.Context, tenantID, name, platform, intent, body, status, source, appVer, device string) error {
	if name == "" || body == "" {
		return fmt.Errorf("流程缺少名称或内容")
	}
	if status == "" {
		status = "verified"
	}
	if source == "" {
		source = "human"
	}
	id, err := newFlowID()
	if err != nil {
		return err
	}
	now := time.Now().UnixMilli()
	// upsert:命中 (tenant,name) 唯一键就更新,id 保持不变(新建才用上面生成的)。
	// 两个方言语义等价,只是冲突子句写法不同。
	upsert := `INSERT INTO flows (id, tenant_id, name, platform, intent, body, status, source, app_ver, device, success_cnt, created_at, updated_at)
		 VALUES (?,?,?,?,?,?,?,?,?,?,0,?,?)
		 ON DUPLICATE KEY UPDATE platform=VALUES(platform), intent=VALUES(intent), body=VALUES(body),
		   status=VALUES(status), source=VALUES(source), app_ver=VALUES(app_ver), device=VALUES(device),
		   updated_at=VALUES(updated_at)`
	if d.driver == "sqlite" {
		upsert = `INSERT INTO flows (id, tenant_id, name, platform, intent, body, status, source, app_ver, device, success_cnt, created_at, updated_at)
		 VALUES (?,?,?,?,?,?,?,?,?,?,0,?,?)
		 ON CONFLICT(tenant_id,name) DO UPDATE SET platform=excluded.platform, intent=excluded.intent, body=excluded.body,
		   status=excluded.status, source=excluded.source, app_ver=excluded.app_ver, device=excluded.device,
		   updated_at=excluded.updated_at`
	}
	_, err = d.db.ExecContext(ctx, upsert,
		id, tenantID, name, platform, intent, body, status, source, appVer, device, now, now)
	return err
}

// GetFlow 按名字取 body(整条 flow JSON)。找不到返回 sql.ErrNoRows。
func (d *DB) GetFlow(ctx context.Context, tenantID, name string) (string, error) {
	var body string
	err := d.db.QueryRowContext(ctx,
		`SELECT body FROM flows WHERE tenant_id=? AND name=? LIMIT 1`, tenantID, name).Scan(&body)
	if err == sql.ErrNoRows {
		return "", ErrFlowNotFound
	}
	return body, err
}

// ListFlowBodies 列出该租户的全部流程 body(供 flows.List 逐条反序列化)。
func (d *DB) ListFlowBodies(ctx context.Context, tenantID string) ([]string, error) {
	rows, err := d.db.QueryContext(ctx,
		`SELECT body FROM flows WHERE tenant_id=? ORDER BY updated_at DESC`, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var body string
		if err := rows.Scan(&body); err != nil {
			return nil, err
		}
		out = append(out, body)
	}
	return out, rows.Err()
}

// DeleteFlow 按名字删。找不到不报错(和磁盘 os.Remove 的语义对齐得宽松些,幂等)。
func (d *DB) DeleteFlow(ctx context.Context, tenantID, name string) error {
	_, err := d.db.ExecContext(ctx, `DELETE FROM flows WHERE tenant_id=? AND name=?`, tenantID, name)
	return err
}

// FindFlowByIntent 按 平台+意图 找一条【已验证】的流程 body —— B 里"学过这条没"的查询。
// 找不到返回 sql.ErrNoRows。多条时取最近更新的那条。
func (d *DB) FindFlowByIntent(ctx context.Context, tenantID, platform, intent string) (string, error) {
	var body string
	err := d.db.QueryRowContext(ctx,
		`SELECT body FROM flows
		 WHERE tenant_id=? AND platform=? AND intent=? AND status='verified'
		 ORDER BY updated_at DESC LIMIT 1`, tenantID, platform, intent).Scan(&body)
	if err == sql.ErrNoRows {
		return "", ErrFlowNotFound
	}
	return body, err
}
