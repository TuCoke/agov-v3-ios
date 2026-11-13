package store

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

// ExtendToken 给一张卡续期，返回新的到期时间。
//
// 语义：
//   - 从「当前到期时间」往后加；已经过期的从「现在」开始加（避免续了还是过期）
//   - addDays <= 0 直接报错：这不是"改成永久"的入口（改成永久是另一件事，要单独授权）
//   - 按指纹定位，且必须属于 tenantID（平台管理员场景由调用方先解析真实租户）
//
// 为什么不做成"直接设一个新的时间戳"：运营的动作是"+7 天 / +30 天"，
// 传绝对时间会把时区、夏令时、客户端时钟不准这些坑带进来。
func (d *DB) ExtendToken(ctx context.Context, tenantID, fingerprint string, addDays int) (int64, error) {
	if addDays <= 0 {
		return 0, fmt.Errorf("续期天数必须大于 0")
	}
	if fingerprint == "" {
		return 0, fmt.Errorf("缺少卡指纹")
	}
	cond := `LEFT(key_hash, 10) = ?`
	if d.driver == "sqlite" {
		cond = `substr(key_hash, 1, 10) = ?`
	}

	var old int64
	err := d.db.QueryRowContext(ctx,
		`SELECT COALESCE(expires_at,0) FROM tokens WHERE `+cond+` AND tenant_id = ?`,
		fingerprint, tenantID).Scan(&old)
	if err != nil {
		if err == sql.ErrNoRows {
			return 0, ErrNotFound
		}
		return 0, err
	}

	base := old
	now := time.Now().Unix()
	if base < now {
		base = now
	}
	next := base + int64(addDays)*86400

	if _, err := d.db.ExecContext(ctx,
		`UPDATE tokens SET expires_at = ? WHERE `+cond+` AND tenant_id = ?`,
		next, fingerprint, tenantID); err != nil {
		return 0, err
	}
	return next, nil
}
