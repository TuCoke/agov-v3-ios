package store

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"
)

// HashToken 把token 明文转成库里存的 hash。
//
// 库里只存 hash:数据库文件被拖走(备份泄露、误传仓库)也拿不到能用的 token。
// 用 sha256 而不是 bcrypt —— token 是 32 位随机串,不存在"弱密码被爆破"的问题,
// 而这个 hash 在【每个请求】上都要算一次,bcrypt 那种故意放慢的算法会拖垮吞吐。
func HashToken(token string) string {
	sum := sha256.Sum256([]byte(strings.TrimSpace(token)))
	return hex.EncodeToString(sum[:])
}

// NewToken 生成一张新 token(明文)。32 个十六进制字符 = 128 bit 熵,穷举不可行。
func NewToken() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("生成 token 失败: %w", err)
	}
	return hex.EncodeToString(b), nil
}

// VerifyToken 用token 明文换租户 ID。
//
// 空 token → 首个租户。这是【本地开发后门】,刻意保留:本地服务只监听 9091、
// agent 走 adb reverse 的 127.0.0.1,外部进不来,而每次调试都要配 token纯属找麻烦。
// 公网部署要关掉它 —— 见 main.go 里对 allowAnonymous 的处理。
//
// 顺带更新 last_used_at,用来回答"这个 token 还有人在用吗"(吊销前先看一眼)。
func (d *DB) VerifyToken(ctx context.Context, token string, allowAnonymous bool) (string, error) {
	token = strings.TrimSpace(token)
	if token == "" {
		if !allowAnonymous {
			return "", ErrForbidden
		}
		return d.firstTenant(ctx)
	}

	var tenantID, status string
	var expires sql.NullInt64
	err := d.db.QueryRowContext(ctx,
		`SELECT tenant_id, status, expires_at FROM tokens WHERE key_hash = ?`,
		HashToken(token)).Scan(&tenantID, &status, &expires)
	if err == sql.ErrNoRows {
		return "", ErrForbidden
	}
	if err != nil {
		return "", err
	}
	if status != "active" {
		return "", ErrForbidden
	}
	if expires.Valid && expires.Int64 > 0 && time.Now().Unix() > expires.Int64 {
		return "", ErrForbidden
	}

	// 租户本身也可能被停用 —— 只查 token不查租户的话,禁用一个租户要逐个吊销它的 token。
	var tstatus string
	if err := d.db.QueryRowContext(ctx, `SELECT status FROM tenants WHERE id = ?`, tenantID).Scan(&tstatus); err != nil {
		return "", ErrForbidden
	}
	if tstatus != "active" {
		return "", ErrForbidden
	}

	// 失败不影响鉴权结果:这只是统计信息,不该因为写不进去就把人挡在外面。
	_, _ = d.db.ExecContext(ctx, `UPDATE tokens SET last_used_at = ? WHERE key_hash = ?`,
		time.Now().Unix(), HashToken(token))
	return tenantID, nil
}

// TokenExpiry 返回这张 token 的到期时间戳,0 = 永久(或查不到)。
//
// 只服务于展示:试用账号要在界面上显示"还剩多久",否则人操作到一半被踢回门页,
// 看起来就是系统坏了。刻意不并进 VerifyToken 的返回值 —— 那个函数每个请求都跑,
// 不该为了一个展示字段去改所有调用方的签名。
func (d *DB) TokenExpiry(ctx context.Context, token string) int64 {
	token = strings.TrimSpace(token)
	if token == "" {
		return 0
	}
	var exp sql.NullInt64
	if err := d.db.QueryRowContext(ctx,
		`SELECT expires_at FROM tokens WHERE key_hash = ?`, HashToken(token)).Scan(&exp); err != nil {
		return 0
	}
	if !exp.Valid {
		return 0
	}
	return exp.Int64
}

// firstTenant 返回最早创建的那个租户(本地开发无 token 时落到它)。
func (d *DB) firstTenant(ctx context.Context) (string, error) {
	var id string
	err := d.db.QueryRowContext(ctx,
		`SELECT id FROM tenants WHERE status = 'active' ORDER BY created_at LIMIT 1`).Scan(&id)
	if err == sql.ErrNoRows {
		return "", ErrNotFound
	}
	return id, err
}

// Bootstrap 空库时建出首个租户和一个 token,返回token 明文(只此一次)。
//
// 没有它会陷入死锁:要 token 才能进控制台,而 token 要在控制台里生成。
// 已有租户时返回空串,不做任何事。
func (d *DB) Bootstrap(ctx context.Context, tenantName string) (string, error) {
	var n int
	if err := d.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM tenants`).Scan(&n); err != nil {
		return "", err
	}
	if n > 0 {
		return "", nil
	}
	token, err := NewToken()
	if err != nil {
		return "", err
	}
	if _, err := d.CreateTenant(ctx, "t_default", tenantName); err != nil {
		return "", err
	}
	if err := d.AddToken(ctx, "t_default", token, "初始 token", 0); err != nil {
		return "", err
	}
	return token, nil
}

// CreateTenant 建租户。
func (d *DB) CreateTenant(ctx context.Context, id, name string) (*Tenant, error) {
	t := &Tenant{ID: id, Name: name, Status: "active", CreatedAt: time.Now().Unix()}
	_, err := d.db.ExecContext(ctx,
		`INSERT INTO tenants (id, name, status, created_at) VALUES (?, ?, ?, ?)`,
		t.ID, t.Name, t.Status, t.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("建租户失败: %w", err)
	}
	return t, nil
}

// ErrQuotaExceeded 发卡时超过了租户配额(不是"设备名额满了",那个是 ErrQuotaFull)。
//
// 单独一个错误,是为了让 HTTP 层能回 409 而不是 500 —— 这不是服务端出错,
// 是用户要发的名额超了他买的额度,错误文字要原样给他看。
var ErrQuotaExceeded = errors.New("超出配额")

// AddTokenWithQuota 发一张带设备额度的卡。maxDevices=0 表示不限。
//
// 这是"卡即商品"的落点:卖出去的一张卡 = N 台设备的接入权。
// 额度记在卡上而不是账号上 —— 同一个人可以持有多张不同规格的卡,
// 而设备始终归他本人(devices.tenant_id),换卡不改归属,只改名额记在哪张卡下。
func (d *DB) AddTokenWithQuota(ctx context.Context, tenantID, token, label string, expiresAt int64, maxDevices int) error {
	var exp any
	if expiresAt > 0 {
		exp = expiresAt
	}
	// 【发卡总额不能超过租户配额】。
	//
	// 这是"卖额度"能不能站住的关键一步:客户是自己租户的 owner,天生能发卡,
	// 不在这儿卡住的话,他把额度拆成几张卡就突破了上限 ——
	// 或者干脆开一张 999 台的。堵在这个函数里是因为【它是唯一的发卡入口】,
	// 界面、命令行、开客户时顺手发的那张,全都走这儿,没有旁路。
	_, quota, err := d.TenantQuota(ctx, tenantID)
	if err != nil {
		return fmt.Errorf("读租户配额失败: %w", err)
	}
	if !IsUnlimited(quota) {
		// 【"不限"的卡必须先拦】。按名额相加去判的话,999 会被当成"不限"跳过检查,
		// 于是配额 15 台的客户开一张不限卡就绕过去了 —— 检查写了等于没写。
		if IsUnlimited(maxDevices) {
			return fmt.Errorf("%w:你的配额是 %d 台,不能发「不限」的卡", ErrQuotaExceeded, quota)
		}
		issued, err := d.IssuedSlots(ctx, tenantID)
		if err != nil {
			return fmt.Errorf("统计已发名额失败: %w", err)
		}
		if issued+maxDevices > quota {
			return fmt.Errorf("%w:你总共可装 %d 台,已经发出去 %d 台,这张最多还能发 %d 台",
				ErrQuotaExceeded, quota, issued, quota-issued)
		}
	}

	// secret 是明文的密文(钥匙不在库里,见 secret.go)。
	// 没配密钥时 SealSecret 返回 nil,这张卡就退回"只能看一次"的老行为 ——
	// 发卡本身不该因为显示功能没配好而失败。
	_, err = d.db.ExecContext(ctx,
		`INSERT INTO tokens (key_hash, tenant_id, label, status, expires_at, created_at, max_devices, secret)
		 VALUES (?, ?, ?, 'active', ?, ?, ?, ?)`,
		HashToken(token), tenantID, label, exp, time.Now().Unix(), maxDevices, SealSecret(token))
	if err != nil {
		return fmt.Errorf("加 token 失败: %w", err)
	}
	return nil
}

// RevealToken 按指纹取回卡密明文。
//
// 【必须带 tenantID】:指纹是显示在界面上的,不限定租户的话,
// 拿到别人截图里的一串指纹就能读出别人的卡 —— 那比不显示还糟。
//
// 调用方必须自己先做权限检查(token:issue)并【记审计】:
// 这是把一个凭证读出来,不是普通的查询。
func (d *DB) RevealToken(ctx context.Context, tenantID, id string) (string, error) {
	if len(id) < 6 || len(id) > 64 {
		return "", ErrNotFound
	}
	var box []byte
	err := d.db.QueryRowContext(ctx,
		`SELECT secret FROM tokens WHERE tenant_id = ? AND `+d.leftN("key_hash")+` = ?`,
		tenantID, len(id), id).Scan(&box)
	if err == sql.ErrNoRows {
		return "", ErrNotFound
	}
	if err != nil {
		return "", err
	}
	return OpenSecret(box)
}

// AddToken 给租户加一个 token(不限设备数)。expiresAt=0 表示永久。
func (d *DB) AddToken(ctx context.Context, tenantID, token, label string, expiresAt int64) error {
	var exp any
	if expiresAt > 0 {
		exp = expiresAt
	}
	_, err := d.db.ExecContext(ctx,
		`INSERT INTO tokens (key_hash, tenant_id, label, status, expires_at, created_at)
		 VALUES (?, ?, ?, 'active', ?, ?)`,
		HashToken(token), tenantID, label, exp, time.Now().Unix())
	if err != nil {
		return fmt.Errorf("加 token 失败: %w", err)
	}
	return nil
}

// RevokeToken 吊销一个 token(按明文)。数据不受影响 —— 这正是token 与租户分离的意义:
// 丢了换一个,而不是整个租户的数据跟着失联。
func (d *DB) RevokeToken(ctx context.Context, token string) error {
	res, err := d.db.ExecContext(ctx,
		`UPDATE tokens SET status = 'revoked' WHERE key_hash = ?`, HashToken(token))
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

// RevokeTokenByID 按指纹吊销(ListTokens 给出的那 10 位)。
//
// 【为什么要有这条路】:吊销原来只能按明文,而明文只在生成那一刻出现过 ——
// 于是界面上的"吊销"按钮点下去只能弹一句"请去服务器敲命令",
// 等于这个功能不存在。指纹是界面唯一能指认某张卡的东西,就用它。
//
// 【必须带 tenantID】:指纹是公开显示的,不限定租户的话,
// 拿到别人界面上的一串指纹就能吊销别人的卡。
func (d *DB) RevokeTokenByID(ctx context.Context, tenantID, id string) error {
	// 长度自己卡死,别让调用方传个空串把整租户的卡全吊销了。
	if len(id) < 6 || len(id) > 64 {
		return ErrNotFound
	}
	res, err := d.db.ExecContext(ctx,
		`UPDATE tokens SET status = 'revoked'
		  WHERE tenant_id = ? AND `+d.leftN("key_hash")+` = ?`, tenantID, len(id), id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

// TenantQuota 这个租户的设备配额:已装几台 / 上限几台。
//
// 【上限只有上级能改】—— 客户那边没有任何接口能碰它。这是"卖额度"这件事
// 唯一站得住的落点:额度写在卡上的话,卡是客户自己发的,他给自己开一张
// 999 台的就完事了。
func (d *DB) TenantQuota(ctx context.Context, tenantID string) (used, max int, err error) {
	if err = d.db.QueryRowContext(ctx,
		`SELECT COALESCE(max_devices, 999) FROM tenants WHERE id = ?`, tenantID).Scan(&max); err != nil {
		if err == sql.ErrNoRows {
			return 0, 0, ErrNotFound
		}
		return 0, 0, err
	}
	if err = d.db.QueryRowContext(ctx,
		`SELECT COUNT(1) FROM devices WHERE tenant_id = ?`, tenantID).Scan(&used); err != nil {
		return 0, max, err
	}
	return used, max, nil
}

// SetTenantQuota 改客户的设备配额。调用方必须先确认自己是【它的上级】。
func (d *DB) SetTenantQuota(ctx context.Context, tenantID string, max int) error {
	if max < 0 {
		max = 0
	}
	res, err := d.db.ExecContext(ctx,
		`UPDATE tenants SET max_devices = ? WHERE id = ?`, max, tenantID)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

// IssuedSlots 这个租户【已经发出去】的卡加起来占了多少名额(只算还有效的卡)。
//
// 发新卡时拿它和租户配额比 —— 不比的话,客户把额度拆成几张卡就能突破上限。
//
// 【到期的卡不算】。只按 status='active' 统计的话,一张 30 天到期的卡过期之后
// 状态还是 active(没有任何东西会去改它),名额就永久卡在里面 ——
// 配额 7 台的客户发过一张 7 台的月卡,到期后再也发不出任何卡,而界面上
// 显示"已发 7 台"却一台都装不了,谁也看不出原因。
func (d *DB) IssuedSlots(ctx context.Context, tenantID string) (int, error) {
	var n sql.NullInt64
	err := d.db.QueryRowContext(ctx,
		`SELECT SUM(max_devices) FROM tokens
		  WHERE tenant_id = ? AND status = 'active'
		    AND (expires_at IS NULL OR expires_at = 0 OR expires_at > ?)`,
		tenantID, time.Now().Unix()).Scan(&n)
	return int(n.Int64), err
}

// RegenerateToken 把一张卡换成新的:同一个备注/名额/到期时间,旧卡当场吊销。
//
// 【必须是一个事务,而且先吊销再发】。前端原来分两步做(先调发卡、再调吊销),
// 于是中间那一瞬间两张卡同时有效、名额加起来超过配额 —— 结果"重新生成"
// 在名额刚好用满的账号上【永远失败】(配额 7 台、手里一张 7 台的卡就复现)。
// 顺序反过来也不行:先吊销的话中间失败就成了"旧的废了、新的没有"。
// 放进事务里,两个问题一起消失。
//
// 设备档案跟着挪到新卡下(devices.token_hash)—— 名额是按 token_hash 数出来的,
// 不挪的话新卡显示 0/7 空着、租户配额却已满,看起来像"名额凭空少了"。
// 那些手机要重新配一次卡才能连上(旧明文已失效),这一点由界面负责讲清楚。
func (d *DB) RegenerateToken(ctx context.Context, tenantID, id, newToken string) (label string, err error) {
	if len(id) < 6 || len(id) > 64 {
		return "", ErrNotFound
	}
	tx, err := d.db.BeginTx(ctx, nil)
	if err != nil {
		return "", err
	}
	defer func() { _ = tx.Rollback() }() // 已 Commit 的话这一下是空操作

	var oldHash string
	var maxDevices int
	var exp sql.NullInt64
	err = tx.QueryRowContext(ctx,
		`SELECT key_hash, COALESCE(label,''), COALESCE(max_devices, 999), expires_at
		   FROM tokens
		  WHERE tenant_id = ? AND `+d.leftN("key_hash")+` = ? AND status = 'active'`+d.forUpdate(),
		tenantID, len(id), id).Scan(&oldHash, &label, &maxDevices, &exp)
	if err == sql.ErrNoRows {
		return "", ErrNotFound
	}
	if err != nil {
		return "", err
	}

	if _, err = tx.ExecContext(ctx,
		`UPDATE tokens SET status = 'revoked' WHERE key_hash = ?`, oldHash); err != nil {
		return "", err
	}
	var expArg any
	if exp.Valid && exp.Int64 > 0 {
		expArg = exp.Int64
	}
	newHash := HashToken(newToken)
	if _, err = tx.ExecContext(ctx,
		`INSERT INTO tokens (key_hash, tenant_id, label, status, expires_at, created_at, max_devices, secret)
		 VALUES (?, ?, ?, 'active', ?, ?, ?, ?)`,
		newHash, tenantID, label, expArg, time.Now().Unix(), maxDevices, SealSecret(newToken)); err != nil {
		return "", err
	}
	if _, err = tx.ExecContext(ctx,
		`UPDATE devices SET token_hash = ?, updated_at = ? WHERE tenant_id = ? AND token_hash = ?`,
		newHash, time.Now().Unix(), tenantID, oldHash); err != nil {
		return "", err
	}
	return label, tx.Commit()
}

// ListChildTenants 列出【我开的】客户。
//
// 【必须按 parent_tenant 过滤,不能用"排除我自己"】。后者看着差不多,
// 实际是把其它所有租户的名字都端给了调用方 —— 而租户名往往就是客户名。
// 在一个专门用来做隔离的系统里,这是最不该出现的那类泄露。
func (d *DB) ListChildTenants(ctx context.Context, parentTenant string) ([]*Tenant, error) {
	if parentTenant == "" {
		return nil, nil
	}
	rows, err := d.db.QueryContext(ctx,
		`SELECT id, name, status, created_at FROM tenants
		  WHERE parent_tenant = ? ORDER BY created_at DESC`, parentTenant)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*Tenant
	for rows.Next() {
		t := &Tenant{}
		if err := rows.Scan(&t.ID, &t.Name, &t.Status, &t.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

// ListTenants 列出全部租户(管理用)。
func (d *DB) ListTenants(ctx context.Context) ([]*Tenant, error) {
	rows, err := d.db.QueryContext(ctx,
		`SELECT id, name, status, created_at FROM tenants ORDER BY created_at`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*Tenant
	for rows.Next() {
		t := &Tenant{}
		if err := rows.Scan(&t.ID, &t.Name, &t.Status, &t.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

// ListTokens 列出某租户的 token(不含明文 —— 库里就没有)。
func (d *DB) ListTokens(ctx context.Context, tenantID string) ([]*Token, error) {
	// 名额是【当场数出来的】,不存计数列 —— 存了就要在设备增删的每条路径上同步维护,
	// 而漏掉任何一条都会让"卡满了但其实没满"这种问题浮出来,还查不出原因。
	// 设备量级在千这个数量级,一次 COUNT 完全不值得优化。
	// 指纹取 key_hash 前 10 位:够短能看清、够长不会撞(16^10 ≈ 1 万亿),
	// 而且反推不出明文。界面靠它指认"这一行是哪张卡"。
	// 【列表里不带明文】。这个接口每次开页面都要调,把凭证放进去等于让它
	// 出现在每一次响应、每一条日志、每一张截图里。只给一个"有没有"的标记,
	// 真要看再单独调 reveal(那一下会记审计)。
	// 指纹取前 10 位:MySQL 用 LEFT,SQLite 没有 LEFT 用等价的 substr。
	fp := `LEFT(t.key_hash, 10)`
	if d.driver == "sqlite" {
		fp = `substr(t.key_hash, 1, 10)`
	}
	rows, err := d.db.QueryContext(ctx,
		`SELECT `+fp+`, t.tenant_id, COALESCE(t.label,''), t.status, COALESCE(t.expires_at,0),
		        t.created_at, COALESCE(t.last_used_at,0), COALESCE(t.max_devices,0),
		        (SELECT COUNT(1) FROM devices d WHERE d.token_hash = t.key_hash),
		        (t.secret IS NOT NULL)
		 FROM tokens t WHERE t.tenant_id = ? ORDER BY t.created_at`, tenantID)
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
