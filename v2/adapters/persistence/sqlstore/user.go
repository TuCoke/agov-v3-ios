package store

import (
	"context"
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"database/sql"
	"encoding/base64"
	"fmt"
	"strconv"
	"strings"
	"time"

	"autogov1/v2/core/identity/access"
)

// 账号层。与 tenant.go 的分工:
//
//	user    "你是谁" —— 用密码登录,丢了能找回(改密码),是人的身份
//	token   "你能连几台" —— 卡密,可换可撤,撤了不影响账号里的任何数据
//
// 合成一个的代价我们已经付过一次了:token 既当钥匙又当身份时,换一张卡就等于换了个人,
// 手机装进 A 账号、控制台登着 B 账号,而两边都显示"成功"。

// 会话有效期。30 天:短了每周都要重登(这是个天天开着的运营后台),
// 长了则一台被借走的电脑能一直进得来。可以续期,见 TouchSession。
const sessionTTL = 30 * 24 * time.Hour

// 密码哈希用 PBKDF2-HMAC-SHA256。
//
// 【和 token 的 sha256 相反,这里要故意慢】:token 是 128 位随机串、每个请求都要验一次,
// 快是刚需;密码是人选的弱口令、只在登录时验一次,慢才是安全边界 ——
// 迭代 60 万次意味着离线爆破一张常见口令表的成本高好几个数量级。
//
// 为什么不是 bcrypt:那要引 golang.org/x/crypto,而 Go 1.24 起 pbkdf2 已经进标准库,
// 少一个依赖就少一次"换台机器编不过"。PBKDF2 是 NIST/OWASP 认可的方案,
// 60 万次是 OWASP 对 HMAC-SHA256 的当前推荐值。
const (
	pbkdf2Iter = 600000
	pbkdf2Salt = 16
	pbkdf2Key  = 32
)

// HashPassword 返回 `pbkdf2$迭代次数$盐$哈希`(后两段 base64)。
//
// 把迭代次数写进字符串里,是为了【将来能提高强度而不作废老密码】:
// 验证时按存的那个次数算,下次改密码时才用新的默认值。硬编码在代码里的话,
// 一旦调高参数,所有老用户会在毫无提示的情况下再也登不进来。
func HashPassword(pw string) (string, error) {
	salt := make([]byte, pbkdf2Salt)
	if _, err := rand.Read(salt); err != nil {
		return "", fmt.Errorf("生成盐失败: %w", err)
	}
	key, err := pbkdf2.Key(sha256.New, pw, salt, pbkdf2Iter, pbkdf2Key)
	if err != nil {
		return "", fmt.Errorf("加密密码失败: %w", err)
	}
	return fmt.Sprintf("pbkdf2$%d$%s$%s", pbkdf2Iter,
		base64.RawStdEncoding.EncodeToString(salt),
		base64.RawStdEncoding.EncodeToString(key)), nil
}

// checkPassword 校验密码。用 subtle.ConstantTimeCompare 而不是 == ——
// 普通比较会在第一个不同的字节处返回,耗时差异理论上可被用来逐字节猜哈希。
func checkPassword(stored, pw string) bool {
	parts := strings.Split(stored, "$")
	if len(parts) != 4 || parts[0] != "pbkdf2" {
		return false
	}
	iter, err := strconv.Atoi(parts[1])
	if err != nil || iter <= 0 {
		return false
	}
	salt, err1 := base64.RawStdEncoding.DecodeString(parts[2])
	want, err2 := base64.RawStdEncoding.DecodeString(parts[3])
	if err1 != nil || err2 != nil {
		return false
	}
	got, err := pbkdf2.Key(sha256.New, pw, salt, iter, len(want))
	if err != nil {
		return false
	}
	return subtle.ConstantTimeCompare(got, want) == 1
}

// CreateUser 建账号,顺带给它建一个自己的租户(目前 1:1)。
//
// 整个过程放在一个事务里:半路失败会留下"有租户没账号"的孤儿数据,
// 而那个租户名下之后可能挂上设备,再想清理就得人工对账。
// CreateUser 建一个【自带租户】的账号(自助注册用,没有上级)。
func (d *DB) CreateUser(ctx context.Context, username, password string) (*User, error) {
	return d.CreateUserWithParent(ctx, username, password, "")
}

// CreateUserWithParent 同上,但记下【是谁开的】。
//
// parentTenant 决定这个租户会出现在谁的"客户列表"里。空串 = 自助注册,无上级。
// 【这一列不能省】:没有它,客户列表只能靠"排除我自己"来过滤,
// 于是每个客户都能看到其它所有租户的名字 —— 而租户名往往就是客户名。
func (d *DB) CreateUserWithParent(ctx context.Context, username, password, parentTenant string) (*User, error) {
	username = strings.TrimSpace(username)
	if username == "" {
		return nil, fmt.Errorf("用户名不能为空")
	}
	if len(password) < 6 {
		return nil, fmt.Errorf("密码至少 6 位")
	}

	hash, err := HashPassword(password)
	if err != nil {
		return nil, err
	}

	now := time.Now().Unix()
	uid, err := NewToken() // 复用随机串生成器;id 不可枚举,它会出现在日志里
	if err != nil {
		return nil, err
	}
	u := &User{
		ID:        "u_" + uid[:12],
		Username:  username,
		TenantID:  "t_" + uid[:12],
		Status:    "active",
		CreatedAt: now,
	}

	tx, err := d.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback() // 已 Commit 后是 no-op

	if _, err := tx.ExecContext(ctx,
		`INSERT INTO tenants (id, name, status, created_at, parent_tenant) VALUES (?, ?, 'active', ?, ?)`,
		u.TenantID, username, now, parentTenant); err != nil {
		return nil, fmt.Errorf("建租户失败: %w", err)
	}
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO users (id, username, password_hash, tenant_id, status, created_at)
		 VALUES (?, ?, ?, ?, 'active', ?)`,
		u.ID, u.Username, hash, u.TenantID, now); err != nil {
		if strings.Contains(err.Error(), "UNIQUE") {
			return nil, fmt.Errorf("用户名已被占用")
		}
		return nil, fmt.Errorf("建账号失败: %w", err)
	}
	// 【必须给角色,而且要在同一个事务里】。
	//
	// 注册出来的人是【他自己那个租户的主人】—— 租户是刚为他建的,
	// 里面除了他没有别人。不给角色的话:自 v5 起"无角色 = 无权限",
	// 他登进去是一片空白,菜单一项都没有,而且看不出为什么。
	//
	// 放进事务:角色写失败就整个回滚。否则会留下一个"存在但用不了"的账号,
	// 而这种账号最难查 —— 密码是对的,登录也成功,就是什么都干不了。
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO user_roles (user_id, role_id) VALUES (?, ?)`,
		u.ID, builtinRoleID(perm.RoleOwner)); err != nil {
		return nil, fmt.Errorf("给新账号赋角色失败: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return u, nil
}

// CreateUserForTenant 把账号建到【已存在的租户】上,不新建租户。
//
// 给老库升级用:多租户先上线、账号层后加,已有部署里设备/卡/素材都挂在原来那个租户下,
// 这时给它补一个主人,而不是建个新租户 —— 那样管理员登进去会看到一个空界面,
// 自己的东西却在另一个进不去的租户里。
func (d *DB) CreateUserForTenant(ctx context.Context, username, password, tenantID string) error {
	username = strings.TrimSpace(username)
	if username == "" {
		return fmt.Errorf("用户名不能为空")
	}
	if len(password) < 6 {
		return fmt.Errorf("密码至少 6 位")
	}
	hash, err := HashPassword(password)
	if err != nil {
		return err
	}
	uid, err := NewToken()
	if err != nil {
		return err
	}
	_, err = d.db.ExecContext(ctx,
		`INSERT INTO users (id, username, password_hash, tenant_id, status, created_at)
		 VALUES (?, ?, ?, ?, 'active', ?)`,
		"u_"+uid[:12], username, hash, tenantID, time.Now().Unix())
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE") {
			return fmt.Errorf("用户名已被占用")
		}
		return fmt.Errorf("建账号失败: %w", err)
	}
	return nil
}

// Authenticate 用用户名密码换 user。
//
// 用户名不存在和密码错误【返回同一个错误】—— 分开报会把"这个用户名存在"
// 这一位信息送给爆破的人,让他先枚举出有效用户名再集中攻。
func (d *DB) Authenticate(ctx context.Context, username, password string) (*User, error) {
	u := &User{}
	var hash string
	err := d.db.QueryRowContext(ctx,
		`SELECT id, username, password_hash, tenant_id, status, created_at, COALESCE(last_login_at,0)
		 FROM users WHERE username = ?`, strings.TrimSpace(username)).
		Scan(&u.ID, &u.Username, &hash, &u.TenantID, &u.Status, &u.CreatedAt, &u.LastLoginAt)
	if err == sql.ErrNoRows {
		// 仍然算一次哈希,让"用户不存在"和"密码错"的耗时接近 ——
		// 否则响应快慢本身就泄露了这个用户名存不存在。
		_, _ = HashPassword(password)
		return nil, ErrForbidden
	}
	if err != nil {
		return nil, err
	}
	if u.Status != "active" {
		return nil, ErrForbidden
	}
	if !checkPassword(hash, password) {
		return nil, ErrForbidden
	}
	_, _ = d.db.ExecContext(ctx, `UPDATE users SET last_login_at = ? WHERE id = ?`,
		time.Now().Unix(), u.ID)
	return u, nil
}

// CreateSession 登录成功后发一个会话 id(放 cookie)。
func (d *DB) CreateSession(ctx context.Context, userID string) (string, error) {
	sid, err := NewToken()
	if err != nil {
		return "", err
	}
	now := time.Now()
	if _, err := d.db.ExecContext(ctx,
		`INSERT INTO sessions (id, user_id, created_at, expires_at) VALUES (?, ?, ?, ?)`,
		sid, userID, now.Unix(), now.Add(sessionTTL).Unix()); err != nil {
		return "", fmt.Errorf("创建会话失败: %w", err)
	}
	return sid, nil
}

// SessionTenant 用会话 id 换租户 id。过期或不存在都返回 ErrForbidden。
//
// 这是浏览器那条路的入口,和 VerifyToken(设备那条路)并列,
// 两者最终都只产出一个 tenantID —— 下游(store/hub/mcp)完全不知道调用方是人还是机器。
func (d *DB) SessionTenant(ctx context.Context, sid string) (string, error) {
	var tenantID, ustatus string
	var expires int64
	err := d.db.QueryRowContext(ctx,
		`SELECT u.tenant_id, u.status, s.expires_at
		   FROM sessions s JOIN users u ON u.id = s.user_id
		  WHERE s.id = ?`, sid).Scan(&tenantID, &ustatus, &expires)
	if err == sql.ErrNoRows {
		return "", ErrForbidden
	}
	if err != nil {
		return "", err
	}
	if time.Now().Unix() > expires {
		// 顺手删掉,过期会话没有留着的理由
		_, _ = d.db.ExecContext(ctx, `DELETE FROM sessions WHERE id = ?`, sid)
		return "", ErrForbidden
	}
	if ustatus != "active" {
		return "", ErrForbidden
	}
	return tenantID, nil
}

// UserBySession 取会话对应的账号(给 /api/me 显示用)。
func (d *DB) UserBySession(ctx context.Context, sid string) (*User, error) {
	u := &User{}
	err := d.db.QueryRowContext(ctx,
		`SELECT u.id, u.username, u.tenant_id, u.status, u.created_at, COALESCE(u.last_login_at,0)
		   FROM sessions s JOIN users u ON u.id = s.user_id
		  WHERE s.id = ?`, sid).
		Scan(&u.ID, &u.Username, &u.TenantID, &u.Status, &u.CreatedAt, &u.LastLoginAt)
	if err == sql.ErrNoRows {
		return nil, ErrNotFound
	}
	return u, err
}

// DeleteSession 退出登录。
func (d *DB) DeleteSession(ctx context.Context, sid string) error {
	_, err := d.db.ExecContext(ctx, `DELETE FROM sessions WHERE id = ?`, sid)
	return err
}

// UserByUsername 按用户名取账号(建成员之后要拿它的 id 去分角色)。
func (d *DB) UserByUsername(ctx context.Context, username string) (*User, error) {
	u := &User{}
	err := d.db.QueryRowContext(ctx,
		`SELECT id, username, tenant_id, status, created_at, COALESCE(last_login_at,0)
		 FROM users WHERE username = ?`, strings.TrimSpace(username)).
		Scan(&u.ID, &u.Username, &u.TenantID, &u.Status, &u.CreatedAt, &u.LastLoginAt)
	if err == sql.ErrNoRows {
		return nil, ErrNotFound
	}
	return u, err
}

// UserInTenant 判断某个账号是不是这个租户的成员。
//
// 【改别人之前必查】—— 成员管理的接口都收 user_id 参数,而参数是调用方给的。
// 不查这一步,拿到别的租户的 user_id 就能改他的角色、把他移除。
func (d *DB) UserInTenant(ctx context.Context, userID, tenantID string) bool {
	var n int
	err := d.db.QueryRowContext(ctx,
		`SELECT COUNT(1) FROM users WHERE id = ? AND tenant_id = ?`, userID, tenantID).Scan(&n)
	return err == nil && n > 0
}

// KickUser 把某个账号已登录的会话全部作废。
//
// 角色或数据范围变更后必须调它:身份是【登录时解析一次】然后带在会话上的,
// 不踢的话新权限要等他下次登录才生效 —— 而"改了没生效"最容易被当成 bug 查半天。
// 移除成员时更是必须,否则他手上那条登录态还能再用 30 天。
func (d *DB) KickUser(ctx context.Context, userID string) error {
	_, err := d.db.ExecContext(ctx, `DELETE FROM sessions WHERE user_id = ?`, userID)
	return err
}

// UserByTenant 反查租户的主人(设备端只有 token,要显示"属于谁"时用)。
func (d *DB) UserByTenant(ctx context.Context, tenantID string) (*User, error) {
	u := &User{}
	err := d.db.QueryRowContext(ctx,
		`SELECT id, username, tenant_id, status, created_at, COALESCE(last_login_at,0)
		 FROM users WHERE tenant_id = ? LIMIT 1`, tenantID).
		Scan(&u.ID, &u.Username, &u.TenantID, &u.Status, &u.CreatedAt, &u.LastLoginAt)
	if err == sql.ErrNoRows {
		return nil, ErrNotFound
	}
	return u, err
}

// ChangePassword 改密码。用户名密码体系没有找回途径(不收邮箱/手机),
// 所以改密码是唯一的补救手段 —— 忘了只能找管理员在服务器上重置。
func (d *DB) ChangePassword(ctx context.Context, userID, newPassword string) error {
	if len(newPassword) < 6 {
		return fmt.Errorf("密码至少 6 位")
	}
	hash, err := HashPassword(newPassword)
	if err != nil {
		return err
	}
	res, err := d.db.ExecContext(ctx, `UPDATE users SET password_hash = ? WHERE id = ?`, hash, userID)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	// 改完把该账号的所有会话踢掉:改密码的常见动机就是"怀疑被别人登了",
	// 不踢的话对方那条会话还能继续用 30 天。
	_, _ = d.db.ExecContext(ctx, `DELETE FROM sessions WHERE user_id = ?`, userID)
	return nil
}

// ListUsers 列出所有账号(命令行管理用)。
func (d *DB) ListUsers(ctx context.Context) ([]*User, error) {
	rows, err := d.db.QueryContext(ctx,
		`SELECT id, username, tenant_id, status, created_at, COALESCE(last_login_at,0)
		 FROM users ORDER BY created_at`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*User
	for rows.Next() {
		u := &User{}
		if err := rows.Scan(&u.ID, &u.Username, &u.TenantID, &u.Status,
			&u.CreatedAt, &u.LastLoginAt); err != nil {
			return nil, err
		}
		out = append(out, u)
	}
	return out, rows.Err()
}
