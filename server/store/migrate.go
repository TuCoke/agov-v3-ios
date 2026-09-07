package store

import (
	"database/sql"
	"fmt"
)

// 建表语句,按顺序执行,索引即版本号。
//
// 【铁律:已发布的条目一个字都不能改,只能往后追加】。
//
// 改了会让"已经升级过的库"和"新建的库"结构不一致 —— 老库跑过旧语句、
// 不会再跑一遍改后的,新库直接跑新语句,两边从此分叉。这是所有迁移方案
// 最常见的翻车点,而且症状极隐蔽:同一份代码在两台机器上行为不同。
//
// 长度取值:id/hash 用 64(sha256 十六进制正好 64 位);用户名 64;备注类 255。
// 时间戳一律 BIGINT —— INT 到 2038 年溢出,这种坑不值得留给以后。
var migrations = []string{
	// ---- v1: 租户 + token + 设备 ----
	`CREATE TABLE IF NOT EXISTS tenants (
		id         VARCHAR(64) PRIMARY KEY,
		name       VARCHAR(255) NOT NULL,
		status     VARCHAR(16) NOT NULL DEFAULT 'active',   -- active | disabled
		created_at BIGINT NOT NULL
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,

	// token 只存 sha256,不存明文 —— 库被拖走也拿不到能用的卡。
	// 一个租户可以有多张(手机一张、电脑一张),丢了单独吊销即可,不影响数据。
	`CREATE TABLE IF NOT EXISTS tokens (
		key_hash     VARCHAR(64) PRIMARY KEY,
		tenant_id    VARCHAR(64) NOT NULL,
		label        VARCHAR(255),                          -- "我的手机",给人看的
		status       VARCHAR(16) NOT NULL DEFAULT 'active',  -- active | revoked
		expires_at   BIGINT,                                -- NULL = 永久
		created_at   BIGINT NOT NULL,
		last_used_at BIGINT,                                -- 用来判断"这张卡还有人用吗"
		KEY idx_token_tenant (tenant_id)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,

	// 【占位】。这一条历史上是 SQLite 版的 CREATE INDEX,MySQL 把索引内联进了建表语句。
	// 线上库已经把它算作一步执行过了,删掉会让后续条目的下标整体前移 ——
	// 于是"已经升级过的库"会跳过一条真正的迁移。占位必须留着。
	`SELECT 1`,

	// 设备档案。在线状态/心跳/前台App【不在这里】—— 那些是易失数据,留在 hub 内存。
	`CREATE TABLE IF NOT EXISTS devices (
		id         VARCHAR(64) PRIMARY KEY,
		tenant_id  VARCHAR(64) NOT NULL,
		name       VARCHAR(255),
		grp        VARCHAR(255),      -- 分组。不叫 group:那是 SQL 保留字
		note       VARCHAR(1024),
		model      VARCHAR(255),
		created_at BIGINT NOT NULL,
		updated_at BIGINT NOT NULL,
		KEY idx_devices_tenant (tenant_id)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
	`SELECT 1`, // 占位,同上

	// ---- v2: 用户账号 + 卡密额度 ----
	//
	// 为什么要加账号这一层:在此之前 token 既是钥匙又是身份 —— 丢了 token 等于丢了账号,
	// 没有任何找回途径,换一张卡就等于换了个人。分层之后:
	// 账号回答"你是谁"(用密码登录,能重置),卡回答"你能连几台"(可换可撤)。
	`CREATE TABLE IF NOT EXISTS users (
		id            VARCHAR(64) PRIMARY KEY,
		username      VARCHAR(64) NOT NULL UNIQUE,
		password_hash VARCHAR(255) NOT NULL,   -- PBKDF2,不是 sha256(理由见 user.go)
		tenant_id     VARCHAR(64) NOT NULL,    -- 目前 1:1,将来做团队改 N:1
		status        VARCHAR(16) NOT NULL DEFAULT 'active',
		created_at    BIGINT NOT NULL,
		last_login_at BIGINT,
		KEY idx_users_tenant (tenant_id)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
	`SELECT 1`, // 占位

	// 登录态存库而不是签 JWT:JWT 签发后无法吊销,而"把某个账号踢下线"
	// 是这类系统迟早要用的能力(卡被盗、账号停用)。存库才删得掉。
	`CREATE TABLE IF NOT EXISTS sessions (
		id         VARCHAR(64) PRIMARY KEY,
		user_id    VARCHAR(64) NOT NULL,
		created_at BIGINT NOT NULL,
		expires_at BIGINT NOT NULL,
		KEY idx_sessions_user (user_id)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
	`SELECT 1`, // 占位

	// 卡密额度。【默认 0 = 不限制】—— 迁移时所有老卡都会拿到 0,
	// 于是已经在跑的设备一台都不会被新加的配额挡下来。
	// "一张卡 = N 台设备"是发新卡时显式指定的,不是靠默认值兜底。
	`ALTER TABLE tokens ADD COLUMN max_devices INT NOT NULL DEFAULT 0`,

	// 这台设备占的是哪张卡的名额。设备归属仍看 tenant_id(跟着账号走,换卡不改主人),
	// 这一列只用来数名额:移除设备 = 删档案 = 名额自动释放。
	`ALTER TABLE devices ADD COLUMN token_hash VARCHAR(64)`,
	`CREATE INDEX idx_devices_token ON devices(token_hash)`,

	// ---- v3: 角色 / 权限 / 数据范围 / 审计 ----
	//
	// 角色表带 tenant_id 是为了将来能让租户自建角色。第一版只放出四个预置角色
	// (tenant_id = '' 表示平台预置、所有租户共用),但表结构先按可自定义设计好 ——
	// 将来开放时只需要加界面,不用改表。
	`CREATE TABLE IF NOT EXISTS roles (
		id         VARCHAR(64) PRIMARY KEY,
		tenant_id  VARCHAR(64) NOT NULL DEFAULT '',   -- '' = 平台预置角色
		code       VARCHAR(32) NOT NULL,              -- tenant_owner / tenant_operator ...
		name       VARCHAR(64) NOT NULL,
		builtin    TINYINT NOT NULL DEFAULT 0,        -- 预置角色不允许删改
		created_at BIGINT NOT NULL,
		UNIQUE KEY uk_role_tenant_code (tenant_id, code)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,

	// 角色拥有哪些权限点。权限点本身【不建表】—— 它们是代码里的常量,
	// 加一个权限点必然要同时写拦截逻辑,分开存反而会出现"库里有、代码不认"的悬空数据。
	`CREATE TABLE IF NOT EXISTS role_permissions (
		role_id VARCHAR(64) NOT NULL,
		perm    VARCHAR(48) NOT NULL,
		PRIMARY KEY (role_id, perm)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,

	// 用户的角色。做成多对多是为了以后不用改表,但第一版界面只允许选一个 ——
	// 多角色的权限合并规则(取并集)要想清楚才放开。
	`CREATE TABLE IF NOT EXISTS user_roles (
		user_id VARCHAR(64) NOT NULL,
		role_id VARCHAR(64) NOT NULL,
		PRIMARY KEY (user_id, role_id)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,

	// 数据范围:这个人能碰哪些设备。
	// scope=ALL 时不需要行(默认全部);scope=GROUP 时每个组一行。
	`CREATE TABLE IF NOT EXISTS user_device_scope (
		user_id VARCHAR(64) NOT NULL,
		grp     VARCHAR(255) NOT NULL,
		PRIMARY KEY (user_id, grp)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,

	// 平台管理员标记。跨租户能力不做成角色 —— 角色是租户内的概念,
	// 而平台管理员的作用域在租户【之上】,混进同一套里会让"角色"这个词有两种含义。
	`ALTER TABLE users ADD COLUMN is_platform_admin TINYINT NOT NULL DEFAULT 0`,

	// 数据范围的档位存在 users 上而不是单独一张表:它只有 ALL/GROUP 两个值,
	// 单开一张表要多一次 JOIN,而这个值每次鉴权都要读。
	`ALTER TABLE users ADD COLUMN scope VARCHAR(8) NOT NULL DEFAULT 'ALL'`,

	// 审计。只记【有后果的动作】:删设备、发卡、改设置、下发脚本、AI 执行。
	// 点击滑动不记 —— 一台手机一天能产生几万行,价值却极低。
	`CREATE TABLE IF NOT EXISTS audit_logs (
		id         BIGINT AUTO_INCREMENT PRIMARY KEY,
		tenant_id  VARCHAR(64) NOT NULL,
		user_id    VARCHAR(64) NOT NULL,
		username   VARCHAR(64) NOT NULL,   -- 冗余存一份:账号删了日志还要看得懂
		action     VARCHAR(48) NOT NULL,   -- device:remove / token:issue ...
		target     VARCHAR(255),           -- 设备 id、卡备注之类
		detail     VARCHAR(1024),
		ip         VARCHAR(64),
		at         BIGINT NOT NULL,
		KEY idx_audit_tenant_at (tenant_id, at),
		KEY idx_audit_user (user_id)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,

	// ---- v4: "不限"的表示从 0 改成 999 ----
	//
	// 【这条必须有,不能只改代码】。v2 建列时默认值是 0 且当时 0 表示"不限",
	// 所以库里已有的卡全是 0。语义一改,那些卡在新代码眼里就变成"零台设备",
	// 于是所有在跑的设备下次重连时会被判成超额、直接连不上 ——
	// 而现象是"什么都没动,手机忽然全掉了"。
	`UPDATE tokens SET max_devices = 999 WHERE max_devices = 0`,
	`ALTER TABLE tokens ALTER COLUMN max_devices SET DEFAULT 999`,

	// ---- v5: 给 RBAC 之前就存在的账号补角色 ----
	//
	// v3 加了角色表,但【没有回填老账号】—— 于是 RBAC 上线那天,
	// 原来好好的 admin 登进去变成:侧栏一项菜单都没有、点什么都 403。
	// 看起来像系统坏了,实际是"这个人没有任何角色"。
	//
	// 补成 tenant_owner 而不是更低的角色:RBAC 之前只有一种用户,
	// 每个人对自己租户都是全权的。降权会让老用户莫名其妙少了功能,
	// 那比多给一点更难排查。新加的人由界面显式选角色,不走这条。
	`INSERT IGNORE INTO user_roles (user_id, role_id)
	 SELECT u.id, 'role_tenant_owner' FROM users u
	 WHERE NOT EXISTS (SELECT 1 FROM user_roles ur WHERE ur.user_id = u.id)`,

	// ---- v6: 卡密明文(加密后)存一份 ----
	//
	// 运营要把卡发给别人,而原来明文在发卡弹窗关掉那一刻就没了。
	// 存的是 AES-GCM 密文,钥匙【不在库里】(见 secret.go)——
	// 库被拖走拿到的是一堆解不开的字节。
	//
	// 老卡这一列是 NULL:它们从没存过明文,只能重新生成,不可能"找回"。
	`ALTER TABLE tokens ADD COLUMN secret VARBINARY(255)`,

	// ---- v7: 记住这个租户是【谁开的】 ----
	//
	// 没这一列的话,"客户列表"只能靠"排除我自己"来过滤 —— 结果是每个客户
	// 都能看到【其它所有租户】的名字。租户名往往就是客户名,这是实打实的信息泄露,
	// 而且是在一个专门用来做隔离的系统里。
	//
	// 空串 = 自己注册的(没有上级)。已有的租户全部留空,不认谁是它们的上级 ——
	// 猜一个只会让"客户列表"凭空多出几个不该在那儿的条目。
	`ALTER TABLE tenants ADD COLUMN parent_tenant VARCHAR(64) NOT NULL DEFAULT ''`,
	`CREATE INDEX idx_tenants_parent ON tenants(parent_tenant)`,

	// ---- v8: 设备配额挂到【租户】上 ----
	//
	// 【卖出去的额度不能由买方自己发放】。原来额度只写在卡上(tokens.max_devices),
	// 而卡是客户自己发的 —— 客户登录后给自己开一张 999 台的卡就完事了,
	// 你卖的额度形同虚设。实测确认过,不是假想。
	//
	// 现在分成两层:
	//   tenants.max_devices  这个客户【总共】能装几台 —— 只有上级能改,客户没有任何接口碰得到
	//   tokens.max_devices   单张卡能装几台 —— 客户自己分配(分给员工/按项目),
	//                        但所有 active 卡的名额加起来不能超过租户配额
	//
	// 已有租户默认 999(不限):平台自己那个租户本来就该不限,
	// 而已经开出去的客户不该因为一次升级突然被卡住 —— 要收紧就显式去改。
	`ALTER TABLE tenants ADD COLUMN max_devices INT NOT NULL DEFAULT 999`,

	// ---- v9: 移除设备改成可恢复的"无主行" ----
	//
	// 原来「移除AI员工」是 DELETE。问题是它做不到用户以为的事:手机上的 agent 还在跑,
	// 下次重连时服务端看到"这台设备不存在"就当成新设备重新登记 —— 几秒后它自己回来了,
	// 顺手把刚释放的名额又占回去。于是"腾个名额换台手机"这个最常见的用途根本不成立,
	// 而界面上写的是"需要重新装机才能回来",正好说反。
	//
	// 现在移除 = tenant_id 置空(无主)+ token_hash 清空 + 这一列记下原主人:
	// 名额释放、控制台看不见、设备连不回来(EnsureDevice 规则 0),而且随时能恢复。
	// 详见 device.go 的 RemoveDevice / RestoreDevice。
	//
	// 只加一列、不动任何现有查询:名额计数和设备列表全都带 tenant_id / token_hash 条件,
	// 无主行天然被排除在外。
	`ALTER TABLE devices ADD COLUMN removed_from VARCHAR(64) NOT NULL DEFAULT ''`,

	// ---- v10: 大模型配置进库(原来是进程级的 llm.env) ----
	//
	// 原来模型配置是一个 KEY=VALUE 文件,经 os.Setenv 变成全局环境变量。
	// 于是:只能有一个模型、换模型必须重启(重启会掐掉所有在跑的任务)、
	// 所有租户共用一把 key(客户的用量记在你账上,客户也没法用自己的模型)。
	//
	// tenant_id = '' 表示【平台公共模型】,所有租户可见但只读 —— 和 roles 表
	// 用空租户表示"平台预置"是同一个约定。llm.env 会在启动时自动导入成这样一条,
	// 升级后行为跟升级前一致(见 ImportEnvModel)。
	//
	// api_key 存 AES-GCM 密文,和卡密共用一把钥匙(secret.go),钥匙不在库里。
	// key_tail 是尾四位,界面显示 sk-…a1b2 用 —— 既能认出是哪把,又不构成泄露。
	`CREATE TABLE IF NOT EXISTS llm_models (
		id         VARCHAR(64) PRIMARY KEY,
		tenant_id  VARCHAR(64) NOT NULL DEFAULT '',    -- '' = 平台公共模型
		name       VARCHAR(64) NOT NULL,               -- 给人看的名字
		base_url   VARCHAR(512) NOT NULL,              -- OpenAI 兼容端点
		model      VARCHAR(128) NOT NULL,              -- 真正传给 API 的模型名
		api_key    VARBINARY(512),                     -- AES-GCM 密文
		key_tail   VARCHAR(16) NOT NULL DEFAULT '',
		is_default TINYINT NOT NULL DEFAULT 0,
		note       VARCHAR(255) NOT NULL DEFAULT '',
		created_at BIGINT NOT NULL,
		updated_at BIGINT NOT NULL,
		KEY idx_llm_tenant (tenant_id)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,

	// ---- v11: 设备停机位(远程停止 / 远程唤醒) ----
	//
	// 【为什么这个状态必须在服务端,不能只在手机上】停止内核 = agent 自己退出,
	// 那一刻它就下线了 —— 服务端从此没有任何通道够得着它,"再起来"这句话发不出去。
	// 设备上唯一还活着的是装机时种下的守护 sh,所以只能反过来:由它定期回来问一句
	// "我还要停着吗"(GET /api/agent/wake/<id>),而答案就存在这一列里。
	//
	// 默认 0:升级不会把任何正在跑的设备判成"已停"。
	`ALTER TABLE devices ADD COLUMN paused TINYINT NOT NULL DEFAULT 0`,

	// ---- v12: 流程库进库(原来是每台服务端各自磁盘上的 data/flows/*.json)----
	//
	// 【为什么搬进库】流程要能"学一次、处处可用":AI 在连着设备的那台服务端学出一条
	// flow,别的服务端、重部署之后都得立刻有它,不能再靠人往每台机器拷 JSON。库是
	// 现成的共享+持久层,放这儿最省事。body 存整条 flow 的 JSON,platform+intent 是
	// "学过这条没"的查询键,status=draft|verified(回放验证通过才算 verified),
	// source=human|ai|template(区分手搭的、AI 学的、出厂预置的)。
	// name 在租户内唯一 —— 和磁盘时代按文件名存是一个约定,Save 按 (tenant,name) upsert。
	`CREATE TABLE IF NOT EXISTS flows (
		id          VARCHAR(64) PRIMARY KEY,
		tenant_id   VARCHAR(64) NOT NULL DEFAULT '',     -- '' = 全局(现阶段流程都全局,多租户预留)
		name        VARCHAR(128) NOT NULL,               -- 流程名(人看的,也是键)
		platform    VARCHAR(32) NOT NULL DEFAULT '',     -- xhs/douyin…(意图键的一半)
		intent      VARCHAR(64) NOT NULL DEFAULT '',     -- publish-image-text…(意图键的另一半)
		body        MEDIUMTEXT NOT NULL,                 -- 整条 flow 的 JSON
		status      VARCHAR(16) NOT NULL DEFAULT 'verified', -- draft|verified
		source      VARCHAR(16) NOT NULL DEFAULT 'human',    -- human|ai|template
		app_ver     VARCHAR(64) NOT NULL DEFAULT '',
		device      VARCHAR(64) NOT NULL DEFAULT '',      -- 学习时用的设备
		success_cnt INT NOT NULL DEFAULT 0,
		created_at  BIGINT NOT NULL,
		updated_at  BIGINT NOT NULL,
		UNIQUE KEY uniq_flow_name (tenant_id, name),
		KEY idx_flow_intent (tenant_id, platform, intent, status)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
}

// migrate 把库补齐到最新版本。
//
// 【逐条推进,每条单独记版本】。不放事务里不是偷懒:MySQL 的 DDL 隐式提交,
// 包在事务里也回滚不了,反而会造出"以为回滚了其实没有"的错觉。
// 逐条记版本至少保证失败点之前的都算数,重启后从断点继续。
func (d *DB) migrate() error {
	// SQLite 是全新建的本地库,不需要重放 MySQL 的历史迁移(那些 ALTER 是给
	// 已发布的线上库逐版本升级用的)。直接建"最终 schema"即可,见 migrateSQLite。
	if d.driver == "sqlite" {
		return d.migrateSQLite()
	}

	// 版本表本身要先存在。它只有一行,列 v 就是当前版本。
	// MySQL 没有 SQLite 的 PRAGMA user_version 那种自带整数槽,只能自建。
	if _, err := d.db.Exec(
		`CREATE TABLE IF NOT EXISTS schema_version (
			id TINYINT PRIMARY KEY,
			v  INT NOT NULL
		) ENGINE=InnoDB`); err != nil {
		return fmt.Errorf("建版本表失败: %w", err)
	}

	var v int
	err := d.db.QueryRow(`SELECT v FROM schema_version WHERE id = 1`).Scan(&v)
	if err == sql.ErrNoRows {
		if _, err := d.db.Exec(`INSERT INTO schema_version (id, v) VALUES (1, 0)`); err != nil {
			return fmt.Errorf("初始化版本号失败: %w", err)
		}
		v = 0
	} else if err != nil {
		return fmt.Errorf("读 schema 版本失败: %w", err)
	}
	if v >= len(migrations) {
		return nil // 已是最新
	}

	for i := v; i < len(migrations); i++ {
		if _, err := d.db.Exec(migrations[i]); err != nil {
			return fmt.Errorf("迁移第 %d 步失败(已完成前 %d 步): %w", i+1, i, err)
		}
		if _, err := d.db.Exec(`UPDATE schema_version SET v = ? WHERE id = 1`, i+1); err != nil {
			return fmt.Errorf("写 schema 版本失败: %w", err)
		}
	}
	return nil
}

// sqliteSchema 是 SQLite 的"最终 schema":把 MySQL 那边逐版本 ALTER 出来的列
// 全部直接写进 CREATE TABLE 的最终形态。全新库不需要重放历史,靠 IF NOT EXISTS 幂等,
// 所以也不需要 schema_version 表。
//
// 【和 MySQL 迁移保持等价】。这里逐表对照 migrations 里的最终态转写方言:
//   - 去掉 ENGINE=InnoDB DEFAULT CHARSET=utf8mb4
//   - 内联的 KEY idx_xxx(cols) 拆成表后单独 CREATE INDEX(SQLite 建表内不认 KEY)
//   - UNIQUE KEY name(cols) → UNIQUE(cols)(去掉索引名)
//   - VARBINARY(n)→BLOB、MEDIUMTEXT→TEXT;VARCHAR/INT/BIGINT/TINYINT 直接保留(亲和类型)
//   - BIGINT AUTO_INCREMENT PRIMARY KEY → INTEGER PRIMARY KEY AUTOINCREMENT
//
// v4(UPDATE tokens)、v5(回填 user_roles)是给老库补数据用的,对全新库无意义,不搬。
var sqliteSchema = []string{
	// ---- tenants(含 v7 parent_tenant、v8 max_devices)----
	`CREATE TABLE IF NOT EXISTS tenants (
		id            VARCHAR(64) PRIMARY KEY,
		name          VARCHAR(255) NOT NULL,
		status        VARCHAR(16) NOT NULL DEFAULT 'active',
		created_at    BIGINT NOT NULL,
		max_devices   INT NOT NULL DEFAULT 999,
		parent_tenant VARCHAR(64) NOT NULL DEFAULT ''
	)`,
	`CREATE INDEX IF NOT EXISTS idx_tenants_parent ON tenants(parent_tenant)`,

	// ---- tokens(含 v4 默认 999 的 max_devices、v6 secret)----
	`CREATE TABLE IF NOT EXISTS tokens (
		key_hash     VARCHAR(64) PRIMARY KEY,
		tenant_id    VARCHAR(64) NOT NULL,
		label        VARCHAR(255),
		status       VARCHAR(16) NOT NULL DEFAULT 'active',
		expires_at   BIGINT,
		created_at   BIGINT NOT NULL,
		last_used_at BIGINT,
		max_devices  INT NOT NULL DEFAULT 999,
		secret       BLOB
	)`,
	`CREATE INDEX IF NOT EXISTS idx_token_tenant ON tokens(tenant_id)`,

	// ---- devices(含 v2 token_hash、v9 removed_from、v11 paused)----
	`CREATE TABLE IF NOT EXISTS devices (
		id           VARCHAR(64) PRIMARY KEY,
		tenant_id    VARCHAR(64) NOT NULL,
		name         VARCHAR(255),
		grp          VARCHAR(255),
		note         VARCHAR(1024),
		model        VARCHAR(255),
		created_at   BIGINT NOT NULL,
		updated_at   BIGINT NOT NULL,
		token_hash   VARCHAR(64),
		removed_from VARCHAR(64) NOT NULL DEFAULT '',
		paused       TINYINT NOT NULL DEFAULT 0
	)`,
	`CREATE INDEX IF NOT EXISTS idx_devices_tenant ON devices(tenant_id)`,
	`CREATE INDEX IF NOT EXISTS idx_devices_token ON devices(token_hash)`,

	// ---- users(含 v3 is_platform_admin、scope)----
	`CREATE TABLE IF NOT EXISTS users (
		id                VARCHAR(64) PRIMARY KEY,
		username          VARCHAR(64) NOT NULL UNIQUE,
		password_hash     VARCHAR(255) NOT NULL,
		tenant_id         VARCHAR(64) NOT NULL,
		status            VARCHAR(16) NOT NULL DEFAULT 'active',
		created_at        BIGINT NOT NULL,
		last_login_at     BIGINT,
		is_platform_admin TINYINT NOT NULL DEFAULT 0,
		scope             VARCHAR(8) NOT NULL DEFAULT 'ALL'
	)`,
	`CREATE INDEX IF NOT EXISTS idx_users_tenant ON users(tenant_id)`,

	// ---- sessions ----
	`CREATE TABLE IF NOT EXISTS sessions (
		id         VARCHAR(64) PRIMARY KEY,
		user_id    VARCHAR(64) NOT NULL,
		created_at BIGINT NOT NULL,
		expires_at BIGINT NOT NULL
	)`,
	`CREATE INDEX IF NOT EXISTS idx_sessions_user ON sessions(user_id)`,

	// ---- roles ----
	`CREATE TABLE IF NOT EXISTS roles (
		id         VARCHAR(64) PRIMARY KEY,
		tenant_id  VARCHAR(64) NOT NULL DEFAULT '',
		code       VARCHAR(32) NOT NULL,
		name       VARCHAR(64) NOT NULL,
		builtin    TINYINT NOT NULL DEFAULT 0,
		created_at BIGINT NOT NULL,
		UNIQUE (tenant_id, code)
	)`,

	// ---- role_permissions ----
	`CREATE TABLE IF NOT EXISTS role_permissions (
		role_id VARCHAR(64) NOT NULL,
		perm    VARCHAR(48) NOT NULL,
		PRIMARY KEY (role_id, perm)
	)`,

	// ---- user_roles ----
	`CREATE TABLE IF NOT EXISTS user_roles (
		user_id VARCHAR(64) NOT NULL,
		role_id VARCHAR(64) NOT NULL,
		PRIMARY KEY (user_id, role_id)
	)`,

	// ---- user_device_scope ----
	`CREATE TABLE IF NOT EXISTS user_device_scope (
		user_id VARCHAR(64) NOT NULL,
		grp     VARCHAR(255) NOT NULL,
		PRIMARY KEY (user_id, grp)
	)`,

	// ---- audit_logs ----
	`CREATE TABLE IF NOT EXISTS audit_logs (
		id         INTEGER PRIMARY KEY AUTOINCREMENT,
		tenant_id  VARCHAR(64) NOT NULL,
		user_id    VARCHAR(64) NOT NULL,
		username   VARCHAR(64) NOT NULL,
		action     VARCHAR(48) NOT NULL,
		target     VARCHAR(255),
		detail     VARCHAR(1024),
		ip         VARCHAR(64),
		at         BIGINT NOT NULL
	)`,
	`CREATE INDEX IF NOT EXISTS idx_audit_tenant_at ON audit_logs(tenant_id, at)`,
	`CREATE INDEX IF NOT EXISTS idx_audit_user ON audit_logs(user_id)`,

	// ---- llm_models(v10)----
	`CREATE TABLE IF NOT EXISTS llm_models (
		id         VARCHAR(64) PRIMARY KEY,
		tenant_id  VARCHAR(64) NOT NULL DEFAULT '',
		name       VARCHAR(64) NOT NULL,
		base_url   VARCHAR(512) NOT NULL,
		model      VARCHAR(128) NOT NULL,
		api_key    BLOB,
		key_tail   VARCHAR(16) NOT NULL DEFAULT '',
		is_default TINYINT NOT NULL DEFAULT 0,
		note       VARCHAR(255) NOT NULL DEFAULT '',
		created_at BIGINT NOT NULL,
		updated_at BIGINT NOT NULL
	)`,
	`CREATE INDEX IF NOT EXISTS idx_llm_tenant ON llm_models(tenant_id)`,

	// ---- flows(v12)----
	`CREATE TABLE IF NOT EXISTS flows (
		id          VARCHAR(64) PRIMARY KEY,
		tenant_id   VARCHAR(64) NOT NULL DEFAULT '',
		name        VARCHAR(128) NOT NULL,
		platform    VARCHAR(32) NOT NULL DEFAULT '',
		intent      VARCHAR(64) NOT NULL DEFAULT '',
		body        TEXT NOT NULL,
		status      VARCHAR(16) NOT NULL DEFAULT 'verified',
		source      VARCHAR(16) NOT NULL DEFAULT 'human',
		app_ver     VARCHAR(64) NOT NULL DEFAULT '',
		device      VARCHAR(64) NOT NULL DEFAULT '',
		success_cnt INT NOT NULL DEFAULT 0,
		created_at  BIGINT NOT NULL,
		updated_at  BIGINT NOT NULL,
		UNIQUE (tenant_id, name)
	)`,
	`CREATE INDEX IF NOT EXISTS idx_flow_intent ON flows(tenant_id, platform, intent, status)`,
}

// migrateSQLite 建"最终 schema"。全部 IF NOT EXISTS,幂等,重复启动无害。
func (d *DB) migrateSQLite() error {
	for i, ddl := range sqliteSchema {
		if _, err := d.db.Exec(ddl); err != nil {
			return fmt.Errorf("SQLite 建表第 %d 步失败: %w", i+1, err)
		}
	}
	return nil
}
