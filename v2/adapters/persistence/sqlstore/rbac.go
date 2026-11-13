package store

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"autogov1/v2/core/identity/access"
)

// RBAC 的持久化部分:角色、用户角色、数据范围、审计。
//
// 判断逻辑【不在这里】—— 那在 perm 包(纯函数、可单测)。本文件只负责把
// "这个人是什么角色、能碰哪些组"从库里读出来,装成 perm.Identity 交出去。
// 分开的理由和 store 包注释第 3 条一致:决策集中一份,存取是另一件事。

// SeedRoles 确保三个预置角色及其权限存在。每次启动跑一次,幂等。
//
// 【每次都重写权限行】而不是"没有才建":权限矩阵在代码里(perm.Matrix),
// 改了矩阵就该立刻生效。要是只在首次建库时写一遍,以后调整矩阵得手工去改库,
// 那种"代码和库不一致"的状态最难查 —— 代码上明明给了权限,实际就是没有。
func (d *DB) SeedRoles(ctx context.Context) error {
	now := time.Now().Unix()
	// seed 用固定主键 id,重复启动就撞主键 —— 命中就把 name 刷成最新。
	upsertRole := `INSERT INTO roles (id, tenant_id, code, name, builtin, created_at)
			 VALUES (?, '', ?, ?, 1, ?)
			 ON DUPLICATE KEY UPDATE name = VALUES(name)`
	if d.driver == "sqlite" {
		upsertRole = `INSERT INTO roles (id, tenant_id, code, name, builtin, created_at)
			 VALUES (?, '', ?, ?, 1, ?)
			 ON CONFLICT(id) DO UPDATE SET name = excluded.name`
	}
	for role, pts := range perm.Matrix {
		id := builtinRoleID(role)
		if _, err := d.db.ExecContext(ctx, upsertRole,
			id, string(role), perm.RoleName[role], now); err != nil {
			return fmt.Errorf("写入预置角色 %s 失败: %w", role, err)
		}
		// 先清后写:矩阵里删掉的权限也要跟着从库里消失。
		if _, err := d.db.ExecContext(ctx, `DELETE FROM role_permissions WHERE role_id = ?`, id); err != nil {
			return err
		}
		for _, p := range pts {
			if _, err := d.db.ExecContext(ctx,
				`INSERT INTO role_permissions (role_id, perm) VALUES (?, ?)`, id, string(p)); err != nil {
				return err
			}
		}
	}
	return nil
}

func builtinRoleID(r perm.Role) string { return "role_" + string(r) }

// AssignRole 设置用户的角色(先清后写,当前一人一角色)。
func (d *DB) AssignRole(ctx context.Context, userID string, role perm.Role) error {
	if _, ok := perm.Matrix[role]; !ok {
		return fmt.Errorf("未知角色: %s", role)
	}
	if _, err := d.db.ExecContext(ctx, `DELETE FROM user_roles WHERE user_id = ?`, userID); err != nil {
		return err
	}
	_, err := d.db.ExecContext(ctx,
		`INSERT INTO user_roles (user_id, role_id) VALUES (?, ?)`, userID, builtinRoleID(role))
	return err
}

// SetScope 设置数据范围。ScopeAll 时 groups 忽略。
func (d *DB) SetScope(ctx context.Context, userID string, scope perm.Scope, groups []string) error {
	if _, err := d.db.ExecContext(ctx, `UPDATE users SET scope = ? WHERE id = ?`, string(scope), userID); err != nil {
		return err
	}
	if _, err := d.db.ExecContext(ctx, `DELETE FROM user_device_scope WHERE user_id = ?`, userID); err != nil {
		return err
	}
	if scope != perm.ScopeGroup {
		return nil
	}
	// 主键 (user_id,grp) 撞了就忽略;MySQL 是 INSERT IGNORE,SQLite 是 INSERT OR IGNORE。
	insScope := `INSERT IGNORE INTO user_device_scope (user_id, grp) VALUES (?, ?)`
	if d.driver == "sqlite" {
		insScope = `INSERT OR IGNORE INTO user_device_scope (user_id, grp) VALUES (?, ?)`
	}
	for _, g := range groups {
		if g = strings.TrimSpace(g); g == "" {
			continue
		}
		if _, err := d.db.ExecContext(ctx, insScope, userID, g); err != nil {
			return err
		}
	}
	return nil
}

// identityOf 把一个 user 行装成 Identity(补上角色和数据范围)。
func (d *DB) identityOf(ctx context.Context, userID, username, tenantID, scope string, platformAdmin bool) (perm.Identity, error) {
	id := perm.Identity{
		UserID: userID, Username: username, TenantID: tenantID,
		PlatformAdmin: platformAdmin,
		Scope:         perm.Scope(scope),
	}

	var roleCode sql.NullString
	err := d.db.QueryRowContext(ctx,
		`SELECT r.code FROM user_roles ur JOIN roles r ON r.id = ur.role_id
		 WHERE ur.user_id = ? LIMIT 1`, userID).Scan(&roleCode)
	if err != nil && err != sql.ErrNoRows {
		return id, err
	}
	if roleCode.Valid {
		id.Role = perm.Role(roleCode.String)
	}
	// 【没有角色 = 没有任何权限】,不给兜底。
	//
	// 这里曾经兜底成 owner,理由是"老库升级时账号都没有角色行"。
	// 那个理由现在由迁移 v5 一次性回填掉了,而兜底留着的代价是:
	// 将来任何一条漏了赋角色的路径,都会让那个人【静默变成全权管理员】——
	// 授权的兜底方向必须是拒绝,和 WS/MCP 的映射表一个道理。
	//
	// 真出现没角色的账号,现象是"登得进去但什么都干不了",有人会来报;
	// 命令行 token -role <账号> -as tenant_owner 就能补上。
	if id.Scope != perm.ScopeGroup {
		id.Scope = perm.ScopeAll
	} else {
		rows, err := d.db.QueryContext(ctx,
			`SELECT grp FROM user_device_scope WHERE user_id = ?`, userID)
		if err != nil {
			return id, err
		}
		defer rows.Close()
		for rows.Next() {
			var g string
			if err := rows.Scan(&g); err != nil {
				return id, err
			}
			id.Groups = append(id.Groups, g)
		}
		if err := rows.Err(); err != nil {
			return id, err
		}
	}
	return id, nil
}

// IdentityBySession 浏览器那条路:会话 → 身份。
func (d *DB) IdentityBySession(ctx context.Context, sid string) (perm.Identity, error) {
	var uid, uname, tid, scope, ustatus string
	var isAdmin int
	var expires int64
	err := d.db.QueryRowContext(ctx,
		`SELECT u.id, u.username, u.tenant_id, u.scope, u.status, u.is_platform_admin, s.expires_at
		   FROM sessions s JOIN users u ON u.id = s.user_id
		  WHERE s.id = ?`, sid).Scan(&uid, &uname, &tid, &scope, &ustatus, &isAdmin, &expires)
	if err == sql.ErrNoRows {
		return perm.Identity{}, ErrForbidden
	}
	if err != nil {
		return perm.Identity{}, err
	}
	if time.Now().Unix() > expires {
		_, _ = d.db.ExecContext(ctx, `DELETE FROM sessions WHERE id = ?`, sid)
		return perm.Identity{}, ErrForbidden
	}
	if ustatus != "active" {
		return perm.Identity{}, ErrForbidden
	}
	return d.IdentityByID(ctx, uid)
}

// IdentityByToken 设备/脚本那条路:卡 → 身份。
//
// 【卡没有角色】—— 它代表的是"这个租户的接入凭证",不是某个人。
// 所以给它 owner 级权限、ALL 数据范围:MCP 脚本、agent、安装器都靠它工作,
// 限制它等于限制整套自动化。真正需要按人限权的是浏览器那条路。
//
// 这也意味着【卡的保管等级和账号密码相同】,这一点要在发卡界面上写清楚。
func (d *DB) IdentityByToken(ctx context.Context, token string, allowAnonymous bool) (perm.Identity, error) {
	tid, err := d.VerifyToken(ctx, token, allowAnonymous)
	if err != nil {
		return perm.Identity{}, err
	}
	id := perm.Identity{
		TenantID: tid,
		Role:     perm.RoleOwner,
		Scope:    perm.ScopeAll,
	}
	if strings.TrimSpace(token) == "" {
		// 本地开发后门:没带任何凭证却进来了。标出来,让日志和界面说得清楚。
		id.Anonymous = true
		id.Username = "(匿名)"
	} else {
		id.Username = "(卡密)"
		id.CredentialID = HashToken(token)
	}
	return id, nil
}

// Member 是成员管理界面用的一行。
type Member struct {
	UserID      string   `json:"id"`
	Username    string   `json:"username"`
	Role        string   `json:"role"`
	RoleName    string   `json:"roleName"`
	Scope       string   `json:"scope"`
	Groups      []string `json:"groups,omitempty"`
	LastLoginAt int64    `json:"lastLoginAt,omitempty"`
	IsSelf      bool     `json:"isSelf,omitempty"`

	// 下面两个字段只有平台管理员调 ListAllMembers 时才有值；
	// 租户内的 ListMembers 留空，前端据此决定要不要显示"租户"列。
	TenantID   string `json:"tenantId,omitempty"`
	TenantName string `json:"tenantName,omitempty"`
	// CreatedAt 只有试用租户行会填（行本身是"租户"而不是"用户"）。
	CreatedAt int64 `json:"createdAt,omitempty"`
	// 试用行还带最新一张有效卡的指纹与到期时间，给"延长试用"用。
	// 在线状态：LastSeenAt 来自 user_presence，Online 由服务端按窗口算好再下发。
	LastSeenAt int64 `json:"lastSeenAt,omitempty"`
	Online     bool  `json:"online,omitempty"`
	TokenID     string `json:"tokenId,omitempty"`
	TokenExpiry int64  `json:"tokenExpiry,omitempty"`
}

// ListMembers 列出本租户的成员。
func (d *DB) ListMembers(ctx context.Context, tenantID string) ([]*Member, error) {
	rows, err := d.db.QueryContext(ctx,
		`SELECT u.id, u.username, u.scope, COALESCE(u.last_login_at,0), COALESCE(r.code,'')
		   FROM users u
		   LEFT JOIN user_roles ur ON ur.user_id = u.id
		   LEFT JOIN roles r ON r.id = ur.role_id
		  WHERE u.tenant_id = ? AND u.status = 'active'
		  ORDER BY u.created_at`, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*Member
	for rows.Next() {
		m := &Member{}
		var code string
		if err := rows.Scan(&m.UserID, &m.Username, &m.Scope, &m.LastLoginAt, &code); err != nil {
			return nil, err
		}
		if code == "" {
			code = string(perm.RoleOwner) // 和 identityOf 的兜底保持一致
		}
		m.Role = code
		m.RoleName = perm.RoleName[perm.Role(code)]
		out = append(out, m)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	// 分组单独查,避免 JOIN 出笛卡尔积后还要在内存里去重
	for _, m := range out {
		if perm.Scope(m.Scope) != perm.ScopeGroup {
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

// RemoveMember 把成员从租户里移除(软删:置为 disabled 并清掉会话)。
//
// 【不物理删除】:审计日志里还留着他的 user_id,真删了历史记录就成了孤儿;
// 而且同名账号重建后会继承旧记录的归属,那比留一行 disabled 糟得多。
func (d *DB) RemoveMember(ctx context.Context, tenantID, userID string) error {
	res, err := d.db.ExecContext(ctx,
		`UPDATE users SET status = 'disabled' WHERE id = ? AND tenant_id = ?`, userID, tenantID)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	// 立刻踢掉会话。不踢的话他手上那条登录态还能再用 30 天 ——
	// "移除了但他还能操作"是这类功能最典型的漏洞。
	_, _ = d.db.ExecContext(ctx, `DELETE FROM sessions WHERE user_id = ?`, userID)
	return nil
}

// AuditEntry 一条操作留痕。
type AuditEntry struct {
	Username string `json:"username"`
	Action   string `json:"action"`
	Target   string `json:"target,omitempty"`
	Detail   string `json:"detail,omitempty"`
	IP       string `json:"ip,omitempty"`
	At       int64  `json:"at"`
}

// Audit 记一条。
//
// 【只记有后果的动作】:删设备、发卡、改设置、下发脚本、AI 执行。
// 点击滑动不记 —— 一台手机一天能产生几万行,而它们对"谁干了什么"这个问题几乎没有信息量。
//
// 失败不阻断业务:写不进日志不该让用户的操作失败。
func (d *DB) Audit(ctx context.Context, id perm.Identity, action, target, detail, ip string) {
	_, _ = d.db.ExecContext(ctx,
		`INSERT INTO audit_logs (tenant_id, user_id, username, action, target, detail, ip, at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		id.TenantID, id.UserID, id.Username, action, target, detail, ip, time.Now().Unix())
}

// ListAudit 查本租户的操作日志(倒序)。
func (d *DB) ListAudit(ctx context.Context, tenantID string, limit int) ([]*AuditEntry, error) {
	if limit <= 0 || limit > 500 {
		limit = 200
	}
	rows, err := d.db.QueryContext(ctx,
		`SELECT username, action, COALESCE(target,''), COALESCE(detail,''), COALESCE(ip,''), at
		   FROM audit_logs WHERE tenant_id = ? ORDER BY at DESC, id DESC LIMIT ?`, tenantID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*AuditEntry
	for rows.Next() {
		e := &AuditEntry{}
		if err := rows.Scan(&e.Username, &e.Action, &e.Target, &e.Detail, &e.IP, &e.At); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

// IdentityByUsername 按账号名装配身份。给命令行用:
// 排查"登进去什么都看不到"时,第一件事就是看这个人到底有没有角色。
func (d *DB) IdentityByUsername(ctx context.Context, username string) (perm.Identity, error) {
	var uid, uname, tid, scope string
	var isAdmin int
	err := d.db.QueryRowContext(ctx,
		`SELECT id, username, tenant_id, scope, is_platform_admin FROM users WHERE username = ?`,
		username).Scan(&uid, &uname, &tid, &scope, &isAdmin)
	if err == sql.ErrNoRows {
		return perm.Identity{}, ErrForbidden
	}
	if err != nil {
		return perm.Identity{}, err
	}
	return d.identityOf(ctx, uid, uname, tid, scope, isAdmin == 1)
}

// SetPlatformAdmin 标记/取消平台管理员。命令行用(界面上不给这个开关 ——
// 平台管理员能跨租户看所有数据,不该由任何界面操作产生)。
func (d *DB) SetPlatformAdmin(ctx context.Context, username string, on bool) error {
	v := 0
	if on {
		v = 1
	}
	res, err := d.db.ExecContext(ctx,
		`UPDATE users SET is_platform_admin = ? WHERE username = ?`, v, username)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}
