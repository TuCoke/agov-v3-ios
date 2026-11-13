package store

import (
	"context"
	"database/sql"
	"fmt"
)

// 本文件是"平台管理员跨租户"的只读/定位能力。
//
// 【为什么单独一个文件】
// 本包的基础约束是"每个方法都显式收 tenantID"，跨租户查询是【例外】，
// 单独放在一起，review 时能一眼看清"只有这几个方法不受租户限制"，
// 不至于散在 tenant.go / rbac.go 里被当成本租户方法误用。
// 调用方（app 层）必须先用 identity.PlatformAdmin 做闸门。

// TenantOfToken 用卡的指纹反查它属于哪个租户。
//
// 用途：平台管理员在"全部卡密"列表里点某张卡要看明文/重新生成/吊销时，
// 这三条底层方法都要求传 tenantID，而列表是跨租户的，所以先反查一次。
// 找不到返回 sql.ErrNoRows 语义的错误。
func (d *DB) TenantOfToken(ctx context.Context, fingerprint string) (string, error) {
	if fingerprint == "" {
		return "", fmt.Errorf("缺少卡指纹")
	}
	cond := `LEFT(key_hash, 10) = ?`
	if d.driver == "sqlite" {
		cond = `substr(key_hash, 1, 10) = ?`
	}
	var tenantID string
	err := d.db.QueryRowContext(ctx, `SELECT tenant_id FROM tokens WHERE `+cond, fingerprint).Scan(&tenantID)
	if err != nil {
		if err == sql.ErrNoRows {
			return "", ErrNotFound
		}
		return "", err
	}
	return tenantID, nil
}

// ListAllTokens 列出【全部租户】的卡。仅平台管理员使用。
func (d *DB) ListAllTokens(ctx context.Context) ([]*Token, error) {
	fp := `LEFT(t.key_hash, 10)`
	if d.driver == "sqlite" {
		fp = `substr(t.key_hash, 1, 10)`
	}
	rows, err := d.db.QueryContext(ctx,
		`SELECT `+fp+`, t.tenant_id, COALESCE(t.label,''), t.status, COALESCE(t.expires_at,0),
		        t.created_at, COALESCE(t.last_used_at,0), COALESCE(t.max_devices,0),
		        (SELECT COUNT(1) FROM devices d WHERE d.token_hash = t.key_hash),
		        (t.secret IS NOT NULL)
		   FROM tokens t
		  ORDER BY t.tenant_id, t.created_at`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []*Token
	for rows.Next() {
		c := &Token{}
		if err := rows.Scan(&c.ID, &c.TenantID, &c.Label, &c.Status, &c.ExpiresAt, &c.CreatedAt,
			&c.LastUsedAt, &c.MaxDevices, &c.UsedSlots, &c.HasSecret); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// ListAllMembers 列出【全部租户】的用户，带上租户 id 与租户名。仅平台管理员使用。
//
// 与 ListMembers 的差别只有两处：不按 tenant_id 过滤、多带租户信息。
// 其余（角色兜底、分组二次查询）保持一致，避免两个列表对同一份数据给出不同结论。
func (d *DB) ListAllMembers(ctx context.Context) ([]*Member, error) {
	rows, err := d.db.QueryContext(ctx,
		`SELECT u.id, u.username, u.scope, COALESCE(u.last_login_at,0), COALESCE(r.code,''),
		        u.tenant_id, COALESCE(t.name,'')
		   FROM users u
		   LEFT JOIN user_roles ur ON ur.user_id = u.id
		   LEFT JOIN roles r ON r.id = ur.role_id
		   LEFT JOIN tenants t ON t.id = u.tenant_id
		  WHERE u.status = 'active'
		  ORDER BY u.tenant_id, u.created_at`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []*Member
	for rows.Next() {
		m := &Member{}
		var code string
		if err := rows.Scan(&m.UserID, &m.Username, &m.Scope, &m.LastLoginAt, &code,
			&m.TenantID, &m.TenantName); err != nil {
			return nil, err
		}
		if code == "" {
			code = "tenant_owner"
		}
		m.Role = code
		m.RoleName = roleName(code)
		out = append(out, m)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	// 试用租户也要列出来：它是「临时用户」，只有 token、没有登录账号，
	// 在 users 表里查不到。不补这一段，后台会以为「这些试用的人不存在」，
	// 而实际上每天都在发。
	// 判据：id 以 trial 开头，且名下没有任何用户。
	// 同时带出这个试用租户【最新一张有效卡】的指纹与到期时间：
	// 后台要能直接点「延长试用」，而延长是按卡（token）操作的。
	// substr 在 MySQL 和 SQLite 上都有，不引方言分支。
	trows, terr := d.db.QueryContext(ctx,
		`SELECT t.id, t.name, t.created_at,
		        COALESCE((SELECT substr(tk.key_hash,1,10) FROM tokens tk
		                   WHERE tk.tenant_id = t.id AND tk.status = 'active'
		                   ORDER BY tk.created_at DESC LIMIT 1), '') ,
		        COALESCE((SELECT tk.expires_at FROM tokens tk
		                   WHERE tk.tenant_id = t.id AND tk.status = 'active'
		                   ORDER BY tk.created_at DESC LIMIT 1), 0)
		   FROM tenants t
		  WHERE t.id LIKE 'trial%'
		    AND NOT EXISTS (SELECT 1 FROM users u WHERE u.tenant_id = t.id)
		  ORDER BY t.created_at DESC`)
	if terr != nil {
		return nil, terr
	}
	for trows.Next() {
		var tid, tname, tokenID string
		var created, tokenExp int64
		if err := trows.Scan(&tid, &tname, &created, &tokenID, &tokenExp); err != nil {
			trows.Close()
			return nil, err
		}
		out = append(out, &Member{
			UserID:     "",
			Username:   "",
			TenantID:   tid,
			TenantName: tname,
			Role:       "trial",
			RoleName:   "试用（无账号）",
			CreatedAt:  created,
			TokenID:    tokenID,
			TokenExpiry: tokenExp,
		})
	}
	trows.Close()

	// 分组单独查，避免 JOIN 出笛卡尔积后还要在内存里去重（与 ListMembers 同策略）。
	for _, m := range out {
		if m.Scope != "GROUP" {
			continue
		}
		gr, err := d.db.QueryContext(ctx, `SELECT grp FROM user_device_scope WHERE user_id = ?`, m.UserID)
		if err != nil {
			return nil, err
		}
		for gr.Next() {
			var g string
			if err := gr.Scan(&g); err == nil {
				m.Groups = append(m.Groups, g)
			}
		}
		gr.Close()
	}
	return out, nil
}

// roleName 把角色 code 翻成中文。放在这里而不是引 perm 包，
// 是因为 store 层不该依赖权限包（方向反了）；三档取值与 perm.RoleName 一致。
func roleName(code string) string {
	switch code {
	case "tenant_owner":
		return "管理员"
	case "tenant_operator":
		return "操作员"
	case "tenant_viewer":
		return "只读"
	}
	return code
}
