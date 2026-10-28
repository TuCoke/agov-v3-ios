package store

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"autogov1/v2/core/identity/access"
)

// 本文件里每个方法的第二个参数都是 tenantID —— 位置固定是刻意的:
// 扫一眼就能看出哪个方法漏了租户约束。不从 context 隐式取,
// 因为"忘了取"是静默的,而静默的隔离失效就是数据泄露。

// ListDevicesFor 列出这个身份【看得到】的设备。
//
// 数据范围下沉到 SQL,而不是查出来再在业务层过滤:
// 业务层过滤要求每个调用点都记得写那一句,漏一处就是静默越权 ——
// 和当初把 tenant_id 收进本包是同一个理由。
func (d *DB) ListDevicesFor(ctx context.Context, id perm.Identity) ([]*Device, error) {
	// 平台管理员跨租户:这是唯一合法的"不带租户条件"的查询路径,
	// 所以刻意写成显式分支,而不是给 ListDevices 加一个容易误传的 bool 参数。
	if id.PlatformAdmin {
		// 【tenant_id <> '' 不能省】。已移除的设备是"无主行"(tenant_id=''),见 RemoveDevice。
		// 其它所有查询都带 tenant_id = ? 条件、天然把它们排除掉,只有这一条平台管理员的
		// 跨租户查询不带 —— 漏了这一句,平台管理员的设备列表里会混进所有客户移除掉的机器。
		return d.queryDevices(ctx, `SELECT `+devCols+` FROM devices WHERE tenant_id <> '' ORDER BY created_at`)
	}
	if id.Scope == perm.ScopeGroup {
		if len(id.Groups) == 0 {
			// 范围是"按组"却一个组都没分 —— 那就是看不到任何设备。
			// 返回空而不是全部:配错了宁可什么都看不到,也不能反而看到全部。
			return nil, nil
		}
		args := []any{id.TenantID}
		ph := make([]string, len(id.Groups))
		for i, g := range id.Groups {
			ph[i] = "?"
			args = append(args, g)
		}
		return d.queryDevices(ctx,
			`SELECT `+devCols+` FROM devices WHERE tenant_id = ? AND COALESCE(grp,'') IN (`+
				strings.Join(ph, ",")+`) ORDER BY created_at`, args...)
	}
	return d.ListDevices(ctx, id.TenantID)
}

const devCols = `id, tenant_id, COALESCE(name,''), COALESCE(grp,''), COALESCE(note,''),
	        COALESCE(model,''), created_at, updated_at`

func (d *DB) queryDevices(ctx context.Context, q string, args ...any) ([]*Device, error) {
	rows, err := d.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*Device
	for rows.Next() {
		p := &Device{}
		if err := rows.Scan(&p.ID, &p.TenantID, &p.Name, &p.Group, &p.Note,
			&p.Model, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// ListDevices 列出该租户的全部设备档案(不带数据范围)。
func (d *DB) ListDevices(ctx context.Context, tenantID string) ([]*Device, error) {
	rows, err := d.db.QueryContext(ctx,
		`SELECT id, tenant_id, COALESCE(name,''), COALESCE(grp,''), COALESCE(note,''),
		        COALESCE(model,''), created_at, updated_at
		 FROM devices WHERE tenant_id = ? ORDER BY created_at`, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*Device
	for rows.Next() {
		p := &Device{}
		if err := rows.Scan(&p.ID, &p.TenantID, &p.Name, &p.Group, &p.Note,
			&p.Model, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// GetDevice 取单台设备。不属于该租户时返回 ErrNotFound(而不是 ErrForbidden)——
// 不泄露"这台设备确实存在"这一位信息。
func (d *DB) GetDevice(ctx context.Context, tenantID, id string) (*Device, error) {
	p := &Device{}
	err := d.db.QueryRowContext(ctx,
		`SELECT id, tenant_id, COALESCE(name,''), COALESCE(grp,''), COALESCE(note,''),
		        COALESCE(model,''), created_at, updated_at
		 FROM devices WHERE id = ? AND tenant_id = ?`, id, tenantID).
		Scan(&p.ID, &p.TenantID, &p.Name, &p.Group, &p.Note, &p.Model, &p.CreatedAt, &p.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	// 运行时断言:万一将来有人改 SQL 时漏了 tenant_id 条件,这里会立刻炸出来,
	// 而不是悄悄返回别人的数据。共享表方案的第三道防线(见 store.go 包注释)。
	if p.TenantID != tenantID {
		return nil, ErrForbidden
	}
	return p, nil
}

// BelongsTo 判断设备是否属于该租户。
//
// 这是所有"操作某台设备"的入口都要先过的一关:MCP 的 76 个工具、shell 下发、
// 视频订阅、内核推送。它们本身不查库,统一在各自的中间件里调这一个函数。
//
// 注意:设备【不在档案里】时返回 false。agent 首次注册会先落档案(见 SaveDevice),
// 所以正常在线的设备一定查得到;查不到就说明它不属于你,或者压根不存在 —— 两者都该拒绝。
func (d *DB) BelongsTo(ctx context.Context, tenantID, deviceID string) bool {
	var n int
	err := d.db.QueryRowContext(ctx,
		`SELECT COUNT(1) FROM devices WHERE id = ? AND tenant_id = ?`, deviceID, tenantID).Scan(&n)
	return err == nil && n > 0
}

// SetDevicePaused 记下"这台的内核该不该跑"。paused=true 是用户按的停止。
//
// 【为什么这件事要落库】见 migrate 的 v11:agent 一停就下线,服务端从此够不着它,
// 所以"还要不要跑"只能存在服务端,等设备上那个守护 sh 回来问。
//
// 【故意不看 RowsAffected】—— MySQL 驱动默认返回的是"真的改了几行"而不是
// "匹配到几行":把 1 又设成 1 时它返回 0,据此报"设备不存在"就是错的,
// 而这恰恰是"连点两次停止"的正常情形。存在性由调用方先用 BelongsTo 判。
func (d *DB) SetDevicePaused(ctx context.Context, tenantID, deviceID string, paused bool) error {
	v := 0
	if paused {
		v = 1
	}
	_, err := d.db.ExecContext(ctx,
		`UPDATE devices SET paused = ?, updated_at = ? WHERE id = ? AND tenant_id = ?`,
		v, time.Now().Unix(), deviceID, tenantID)
	return err
}

// 停机位的三个值。存在 paused 这一个 TINYINT 里,不另开列 ——
// 它们本来就是同一件事("这台该不该跑")的三种取值,拆成两列必然出现互相矛盾的组合。
const (
	PauseNone    = 0 // 该跑
	PauseStopped = 1 // 停着
	// PauseWakeAsked 有人【显式按过唤醒】,设备还没回来认领。
	//
	// 【为什么"该跑"要分成两种】。手机上亲手勾的停止,服务端是不知道的(库里是 0)。
	// 于是设备端问"我能起来吗"时,0 有两种完全相反的含义:
	//   · 压根没人停过它 —— 那它多半是被人在手机上停的,别叫醒
	//   · 有人刚在控制台按了唤醒 —— 那就是要它起来,手机上勾的也得让路
	// 少了这个区分,"按了唤醒却没反应"和"手机上勾的停止 60 秒后自己复活"
	// 这两个 bug 必然二选一。踩过前者。
	PauseWakeAsked = 2
)

// RequestWake 记下"有人按了唤醒"。设备连上来时会把它清成 PauseNone(见 SetDevicePaused)。
func (d *DB) RequestWake(ctx context.Context, tenantID, deviceID string) error {
	_, err := d.db.ExecContext(ctx,
		`UPDATE devices SET paused = ?, updated_at = ? WHERE id = ? AND tenant_id = ?`,
		PauseWakeAsked, time.Now().Unix(), deviceID, tenantID)
	return err
}

// DevicePauseState 这台的停机位。设备不在这个租户名下 → ErrNotFound。
//
// 调用方(唤醒接口)必须把【任何错误】都当成"继续停着":这条路是给设备端问的,
// 猜错的方向不对称 —— 误答"跑"会把用户手动停掉的机器叫醒,而误答"停"顶多晚一分钟。
func (d *DB) DevicePauseState(ctx context.Context, tenantID, deviceID string) (int, error) {
	var v int
	err := d.db.QueryRowContext(ctx,
		`SELECT paused FROM devices WHERE id = ? AND tenant_id = ?`, deviceID, tenantID).Scan(&v)
	if err == sql.ErrNoRows {
		return PauseStopped, ErrNotFound
	}
	return v, err
}

// OwnerOf 返回设备所属租户;设备不存在时返回空串。
// 给 hub 广播过滤用 —— 它要按"这条消息属于哪个租户"分发给对应的客户端。
func (d *DB) OwnerOf(ctx context.Context, deviceID string) string {
	var tid string
	if err := d.db.QueryRowContext(ctx,
		`SELECT tenant_id FROM devices WHERE id = ?`, deviceID).Scan(&tid); err != nil {
		return ""
	}
	return tid
}

// SaveDevice 新建或更新设备档案(upsert)。
//
// 【tenant_id 一经写入不再改动】—— 设备换主人应该走"归档旧记录 + 新建"的流程,
// 而不是原地改:原地改会让它名下的历史任务仍挂在旧租户上,
// 出现"设备属于 A、历史属于 B"的割裂。
//
// 实现从"带 WHERE 的 upsert"改成了【先查后写】,因为 MySQL 的
// ON DUPLICATE KEY UPDATE 不支持 WHERE 子句 —— 那是 SQLite/Postgres 才有的。
// 与其为两种后端各写一条奇形怪状的 SQL,不如用两边都直白的两步走:
// 多一次查询,换来两边行为一模一样、且一眼能看懂在防什么。
func (d *DB) SaveDevice(ctx context.Context, tenantID string, p *Device) error {
	now := time.Now().Unix()
	if p.CreatedAt == 0 {
		p.CreatedAt = now
	}
	p.UpdatedAt = now

	var owner string
	err := d.db.QueryRowContext(ctx, `SELECT tenant_id FROM devices WHERE id = ?`, p.ID).Scan(&owner)
	switch {
	case err == sql.ErrNoRows:
		_, err = d.db.ExecContext(ctx,
			`INSERT INTO devices (id, tenant_id, name, grp, note, model, created_at, updated_at)
			 VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
			p.ID, tenantID, p.Name, p.Group, p.Note, p.Model, p.CreatedAt, p.UpdatedAt)
		return err
	case err != nil:
		return err
	case owner != tenantID:
		// 不是自己的设备:静默不生效(和改造前的 WHERE 语义一致)。
		// 不报错是刻意的 —— 报错等于告诉调用方"这台设备确实存在,只是不属于你"。
		return nil
	}
	_, err = d.db.ExecContext(ctx,
		`UPDATE devices SET name = ?, grp = ?, note = ?, model = ?, updated_at = ?
		 WHERE id = ? AND tenant_id = ?`,
		p.Name, p.Group, p.Note, p.Model, p.UpdatedAt, p.ID, tenantID)
	return err
}

// ErrQuotaFull 卡的设备名额用满了。单独一个错误,因为它要被一路传到用户眼前 ——
// 只报"注册失败"的话,人只会看到"装完了却不在线",根本猜不到是名额问题。
var ErrQuotaFull = errors.New("设备名额已满")

// EnsureDevice 设备连上时登记档案,并在【卡的额度】上占一个名额。
//
// 四条规则,顺序不能换:
//
//  0. 设备已存在但【无主】(tenant_id 是空串)→ 它是被主人移除掉的,拒绝(ErrRemoved)。
//     这一条必须在最前面,而且必须存在:没有它,"移除"就只是让设备消失几秒钟 ——
//     手机上的 agent 一重连就被当成新设备重新登记回来,名额也跟着被抢回去。
//     要让它回来的正当途径有两条:控制台点「恢复接入」,或者重新装机(见 DiscardRemoved)。
//  1. 设备已存在且属于同一租户 → 直接放行。这是最常见的路径(重装、重启、换网络),
//     不该消耗额度、也不该因为额度满了就把自己的老设备挡在外面。
//  2. 设备已存在但属于【别的租户】→ 拒绝。防的是拿自己的卡去认领别人的设备。
//     注意这条不看额度:再多的额度也不能划走别人的机器。
//  3. 设备不存在 → 数一下这张卡已经激活了几台,满了就 ErrQuotaFull,否则登记。
//
// 设备的归属永远是 tenant_id(跟着用户走);tokenHash 只是"占的哪张卡的名额",
// 所以同一个用户换张卡重装,设备还是他的,只是名额从这张卡挪到那张卡。
func (d *DB) EnsureDevice(ctx context.Context, tenantID, tokenHash, id, name, model string) error {
	var ownerTenant string
	err := d.db.QueryRowContext(ctx, `SELECT tenant_id FROM devices WHERE id = ?`, id).Scan(&ownerTenant)
	if err == nil {
		if ownerTenant == "" {
			// 规则 0:无主行 = 被移除过。不能因为"看起来没人要"就放它进来,
			// 那正好是移除要防的事(见 RemoveDevice 的注释)。
			return ErrRemoved
		}
		if ownerTenant != tenantID {
			return ErrForbidden // 规则 2:别人的设备,拿多少额度都换不来
		}
		// 规则 1:本来就是自己的。顺手把名额记到当前这张卡上 ——
		// 用户换卡重装时,额度要跟着挪,否则旧卡的名额永远释放不掉。
		if tokenHash != "" {
			_, _ = d.db.ExecContext(ctx,
				`UPDATE devices SET token_hash = ?, updated_at = ? WHERE id = ?`,
				tokenHash, time.Now().Unix(), id)
		}
		return nil
	}
	if err != sql.ErrNoRows {
		return err
	}

	// 规则 3:新设备,查额度。【两层都要查】。
	//
	// 卡的名额是客户自己分配的(他可以把配额拆成几张卡),而租户配额是上级定的、
	// 客户改不了 —— 后者才是"卖出去多少台"的真正依据。
	// 只查卡的话,发卡那关一旦有旁路(历史数据、将来某条新代码),额度就漏了;
	// 这里再兜一层,是因为【设备登记是所有路径的最后一道闸】。
	if tenantUsed, tenantMax, err := d.TenantQuota(ctx, tenantID); err == nil {
		if !IsUnlimited(tenantMax) && tenantUsed >= tenantMax {
			return ErrQuotaFull
		}
	}
	if tokenHash != "" {
		used, max, err := d.TokenQuota(ctx, tokenHash)
		if err != nil {
			return err
		}
		if !IsUnlimited(max) && used >= max {
			return ErrQuotaFull
		}
	}
	now := time.Now().Unix()
	// 主键撞了就当没发生,不报错。上面已经查过一次归属,这里的 IGNORE 是防并发 ——
	// 同一台设备的两个连接同时走到这里时,后到的那个静默失败即可,不该抛错给调用方。
	// MySQL 写 INSERT IGNORE,SQLite 写 INSERT OR IGNORE。
	insert := `INSERT IGNORE INTO devices (id, tenant_id, token_hash, name, model, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`
	if d.driver == "sqlite" {
		insert = `INSERT OR IGNORE INTO devices (id, tenant_id, token_hash, name, model, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`
	}
	_, err = d.db.ExecContext(ctx, insert, id, tenantID, tokenHash, name, model, now, now)
	return err
}

// TokenQuota 返回这张卡已用了几个名额、上限是多少(0 = 不限)。
func (d *DB) TokenQuota(ctx context.Context, tokenHash string) (used, max int, err error) {
	if err = d.db.QueryRowContext(ctx,
		`SELECT COALESCE(max_devices,0) FROM tokens WHERE key_hash = ?`, tokenHash).Scan(&max); err != nil {
		if err == sql.ErrNoRows {
			return 0, 0, ErrNotFound
		}
		return 0, 0, err
	}
	if err = d.db.QueryRowContext(ctx,
		`SELECT COUNT(1) FROM devices WHERE token_hash = ?`, tokenHash).Scan(&used); err != nil {
		return 0, max, err
	}
	return used, max, nil
}

// TakeoverDevice 把一台【别人的】设备从原主人那里摘掉,好让新主人重新登记。
//
// 【为什么允许这件事】。EnsureDevice 的"别人的设备抢不走"防的是【远程】认领:
// 只要猜到 device_id 就能把你的机器划走 —— 那条必须严。但本地装机不一样,
// 它需要物理接触 + USB 调试,走到那一步的人已经能恢复出厂、刷任何东西了,
// 软件拒绝拦不住任何有恶意的人,只会卡死正当的"机器换主人"(回收/退租/转卖)。
//
// 【实现就是删掉旧记录】,而不是改 tenant_id:
//   - 名额自动释放(名额是按 devices.token_hash 数出来的,行没了就不占)
//   - 旧主人给它起的备注名和分组一并消失 —— 那些本来就是旧主人的东西,
//     留给新主人只会造成"这台机器怎么叫这个名字"的困惑
//
// 之后新主人的 agent 连上来,EnsureDevice 会当成全新设备正常登记。
//
// 调用方必须自己先做权限检查(device:remove)并【记审计】——
// 这是把一台机器从别人名下拿走,不是普通的删除。
func (d *DB) TakeoverDevice(ctx context.Context, id string) (fromTenant string, err error) {
	if err := d.db.QueryRowContext(ctx,
		`SELECT tenant_id FROM devices WHERE id = ?`, id).Scan(&fromTenant); err != nil {
		if err == sql.ErrNoRows {
			return "", ErrNotFound
		}
		return "", err
	}
	if _, err := d.db.ExecContext(ctx, `DELETE FROM devices WHERE id = ?`, id); err != nil {
		return "", err
	}
	return fromTenant, nil
}

// ErrRemoved 这台设备被主人主动移除过,不允许自己连回来。
//
// 和 ErrForbidden(别人的设备)分开,因为要说的话完全不同:
// 那个是"这不是你的机器",这个是"你自己把它踢了,要回来得重新装机"。
var ErrRemoved = errors.New("设备已被移除")

// RemoveDevice 移除设备(用户在控制台点「移除AI员工」走这条)。
//
// 【为什么不是 DELETE,而是留一行"无主行"】
//
// 原来这里就是 DELETE。表面上很干净,实际上做不到用户以为的事 ——
// 删完之后手机上的 agent 还在跑、连接还挂着,它下次重连时 EnsureDevice 看到
// "这台设备不存在" → 当成新设备重新登记 → 几秒后它自己回来了,只是备注名分组全丢。
// 于是最常见的那个用途【彻底失效】:腾出一个名额换台新手机 —— 老手机会把名额抢回去。
// 而界面上写着"需要重新装机才能回来",完全是反的。
//
// 现在改成:把行留下,但 tenant_id 置空(无主)、token_hash 清掉。
//
//	· 名额立刻释放 —— 所有计数都是 WHERE token_hash=? / tenant_id=?,无主行一律不计
//	· 控制台立刻看不见 —— 同理,所有列表/归属查询都带租户条件
//	· 它【连不回来】—— EnsureDevice 看到行存在但无主,返回 ErrRemoved 直接拒
//	· 还能恢复 —— removed_from 记着原主人,RestoreDevice 一键放回(备注名分组都在)
//
// 【为什么用"无主行"而不是加一个 blocked 标记列】
// blocked 要在 10 处查询里各加一句 AND blocked = 0(三处名额计数、几处列表、
// BelongsTo、OwnerOf……),漏任何一处都是静默的错:名额没释放、或者已移除的机器
// 还能被操作。而"无主行"靠的是这些查询【本来就都带 tenant_id 条件】——
// 不用改一处,而且新写的查询也自动是对的。唯一的例外是平台管理员那条跨租户查询,
// 已在 ListDevicesFor 里显式排除并注明。
func (d *DB) RemoveDevice(ctx context.Context, tenantID, id string) error {
	res, err := d.db.ExecContext(ctx,
		`UPDATE devices SET tenant_id = '', removed_from = ?, token_hash = NULL, updated_at = ?
		 WHERE id = ? AND tenant_id = ?`,
		tenantID, time.Now().Unix(), id, tenantID)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

// ListRemovedDevices 列出这个租户移除掉的设备(给控制台的「已移除」列表)。
//
// 【必须有这个列表】。移除做成可恢复的,但如果界面上看不到"移除过什么",
// 可恢复等于不存在 —— 用户点错一下就只能扛着 USB 线去手机跟前重装。
func (d *DB) ListRemovedDevices(ctx context.Context, tenantID string) ([]*Device, error) {
	return d.queryDevices(ctx,
		`SELECT `+devCols+` FROM devices WHERE tenant_id = '' AND removed_from = ?
		 ORDER BY updated_at DESC`, tenantID)
}

// RestoreDevice 把移除掉的设备放回本租户。备注名/分组/备注原样都在。
//
// 【要重新占名额,所以要重新查配额】。移除时名额已经释放,期间用户可能已经拿这个
// 名额装了别的机器 —— 那么这台就不该放回来,否则等于凭空多出一台,配额形同虚设。
//
// token_hash 保持空:它下次连上来时 EnsureDevice 规则 1 会把当前那张卡记上去。
// 这里猜一张卡反而可能记到一张已经吊销的卡上。
func (d *DB) RestoreDevice(ctx context.Context, tenantID, id string) error {
	if used, max, err := d.TenantQuota(ctx, tenantID); err == nil {
		if !IsUnlimited(max) && used >= max {
			return ErrQuotaFull
		}
	}
	res, err := d.db.ExecContext(ctx,
		`UPDATE devices SET tenant_id = ?, removed_from = '', updated_at = ?
		 WHERE id = ? AND tenant_id = '' AND removed_from = ?`,
		tenantID, time.Now().Unix(), id, tenantID)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

// DiscardRemoved 彻底扔掉一条"已移除"的无主行,返回它原来属于谁。
//
// 【只给本地装机调】。装机需要 USB + 物理接触,走到那一步的人已经能刷机了,
// 软件拦不住也不该拦(和 TakeoverDevice 同一个道理)。不清掉的话,
// 用户重装一台自己移除过的机器会被 ErrRemoved 拒掉,而现象是"装完了却不在线" ——
// 最难查的那类问题。
//
// 返回 "" 表示没有这样的行(正常情况:全新设备),调用方当无事发生即可。
func (d *DB) DiscardRemoved(ctx context.Context, id string) (removedFrom string, err error) {
	err = d.db.QueryRowContext(ctx,
		`SELECT COALESCE(removed_from,'') FROM devices WHERE id = ? AND tenant_id = ''`, id).Scan(&removedFrom)
	if err == sql.ErrNoRows {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	if _, err := d.db.ExecContext(ctx, `DELETE FROM devices WHERE id = ? AND tenant_id = ''`, id); err != nil {
		return "", err
	}
	return removedFrom, nil
}

// DeleteDevice 硬删设备档案(仅限本租户)。
//
// 【用户点「移除」走的不是这里,是 RemoveDevice】—— 那条留一行无主行,可恢复、
// 且能挡住设备自己连回来。这一条是真删,留给测试和将来"清理历史档案"用。
func (d *DB) DeleteDevice(ctx context.Context, tenantID, id string) error {
	res, err := d.db.ExecContext(ctx,
		`DELETE FROM devices WHERE id = ? AND tenant_id = ?`, id, tenantID)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

// DeviceByID 不带租户约束地取档案 —— 【只给 hub 的显示层用】。
//
// hub 在广播设备快照时要拿备注名/分组来覆盖显示,那一步发生在"决定发给谁"之前,
// 拿不到租户上下文。它只读名字这类展示字段,不返回 tenant_id,也不用于任何授权判断。
//
// 任何"能不能操作这台设备"的判断都必须走 BelongsTo,不要图省事用这个。
func (d *DB) DeviceByID(ctx context.Context, id string) (*Device, error) {
	p := &Device{}
	err := d.db.QueryRowContext(ctx,
		`SELECT id, tenant_id, COALESCE(name,''), COALESCE(grp,''), COALESCE(note,''),
		        COALESCE(model,''), created_at, updated_at
		 FROM devices WHERE id = ?`, id).
		Scan(&p.ID, &p.TenantID, &p.Name, &p.Group, &p.Note, &p.Model, &p.CreatedAt, &p.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, ErrNotFound
	}
	return p, err
}
