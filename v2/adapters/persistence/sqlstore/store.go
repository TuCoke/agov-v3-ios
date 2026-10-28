// Package store 是持久化层:租户、账号、token,以及各租户名下的设备/素材/流程/任务。
//
// 支持 MySQL 与纯 Go SQLite。方言差异保留在本包；SQLite 测试通过不能替代 MySQL 实库验证。
//
// 设计要点(改之前先读完这几条,它们决定了这一层为什么长这样):
//
//  1. 【共享表 + tenant_id 列】。不是每租户一个库 —— 主流多租户就是这么做的。
//     代价是"漏写一个 WHERE tenant_id 就跨租户泄露",所以三道防线:
//     方法签名强制带 tenantID、SQL 只许出现在本包、读出来再断言一次。
//
//  2. 【SQL 只在这个包里】。业务层一句 SQL 都不写,review 时一个目录扫完。
//     这条约束在接 MySQL 时兑现了:换掉整个存储后端,包外一行没改。
//
//  3. 【不定义 Repository 接口】。只有一种实现时接口是负债 —— 多一层跳转、
//     造成"随时能换存储"的错觉,而真换后端时该改的 SQL 一句也少不了。
//     Go 的惯例是"接受接口、返回结构体",接口该由消费方按需定义。
//
//  4. 【什么不该进这里】:设备在线状态、心跳、前台 App、操作日志 ——
//     它们 5 秒一写、丢了也无所谓,不该去占数据库的写入和连接。
//     那些留在 hub 的内存里(将来 Redis)。
//
// 驱动 go-sql-driver/mysql 是纯 Go:服务端要交叉编译成 Linux
// (build-package.ps1 里 GOOS=linux CGO_ENABLED=0),一旦引入 cgo,
// 交叉编译就得配目标平台工具链,整条打包流程都要重做。
package store

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	_ "github.com/go-sql-driver/mysql" // 注册名 "mysql"
	_ "modernc.org/sqlite"             // 纯 Go SQLite,注册名 "sqlite"(不是 cgo 的 go-sqlite3)
)

// DB 是持久化入口。所有方法都要显式收 tenantID —— 见包注释第 1 条。
//
// driver 记后端名("mysql" | "sqlite"):同一套服务端既能连线上 MySQL,
// 又能用纯 Go 的 SQLite 跑本地/单机。方言只在三处 upsert 分叉(见各方法),
// 其余 SQL 两边通用。MySQL 那条路径的行为和以前一字不差。
type DB struct {
	db     *sql.DB
	driver string
}

// Open 按连接串挑后端,建库/连库并把 schema 补齐到最新。
//
// MySQL:dsn 形如 user:pass@tcp(host:3306)/autogov(含 @tcp( 就走这条)。
// SQLite:dsn 以 file: / sqlite: 开头,或就是个文件路径(不含 @tcp()——纯 Go、单文件。
func Open(dsn string) (*DB, error) {
	dsn = strings.TrimSpace(dsn)
	if dsn == "" {
		return nil, fmt.Errorf("缺少数据库连接串(设 AUTOGO_V2_MYSQL_DSN)")
	}

	// SQLite 分支:file: / sqlite: 前缀,或干脆是个文件路径(不像 MySQL 的 user@tcp(...))。
	if strings.HasPrefix(dsn, "file:") || strings.HasPrefix(dsn, "sqlite:") || !strings.Contains(dsn, "@tcp(") {
		return openSQLite(dsn)
	}

	// ---- MySQL(保持原样)----
	// 补齐必要参数,而不是要求调用方每次写全 —— 少一个就是一类线上故障:
	//   parseTime  不加的话 DATETIME 扫进 time.Time 会报错(我们只存 int64,留作后用)
	//   charset    不加可能落到 latin1,中文和 emoji 直接写不进去
	//   loc=Local  时间按本地时区解释,否则日志时间和运营看到的差 8 小时
	if !strings.Contains(dsn, "?") {
		dsn += "?parseTime=true&charset=utf8mb4&loc=Local"
	}

	sqldb, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, fmt.Errorf("打开数据库失败: %w", err)
	}

	// 上限不设太大 —— 我们的查询都很短,25 条足够,而每条连接在数据库那边也是成本。
	sqldb.SetMaxOpenConns(25)
	sqldb.SetMaxIdleConns(5)
	// 云数据库/中间件常有几分钟的空闲断连,而 database/sql 拿到的死连接
	// 会直接把错误抛给调用方。设短于服务端 wait_timeout 就能自己换新的。
	sqldb.SetConnMaxLifetime(3 * time.Minute)

	// Open 本身不建连接(懒连接),所以必须 Ping 一次 —— 否则地址填错、
	// 密码不对这类问题要等到第一个请求进来才暴露,而那时已经在对外服务了。
	if err := sqldb.Ping(); err != nil {
		sqldb.Close()
		return nil, fmt.Errorf("连不上数据库(检查地址/账号密码/防火墙是否放行本机): %w", err)
	}

	d := &DB{db: sqldb, driver: "mysql"}
	if err := d.prepareSchema(); err != nil {
		sqldb.Close()
		return nil, err
	}
	return d, nil
}

// openSQLite 打开(必要时新建)一个纯 Go 的 SQLite 库。
//
// sqlite: 只是我们自己的前缀,driver 不认得要剥掉;file: 是 SQLite 官方 URI 前缀,原样交给它。
func openSQLite(dsn string) (*DB, error) {
	// 剥掉两种前缀,给 modernc 一个【裸文件路径】。
	// 【不能保留 file:】—— Windows 绝对路径带盘符(C:\...),file:C:\... 是非法 URI,
	// modernc 的 URI 解析会失败,报 "unable to open database file (14)"。裸路径它直接认。
	path := dsn
	path = strings.TrimPrefix(path, "sqlite:")
	path = strings.TrimPrefix(path, "file:")
	path = strings.TrimSpace(path)
	// 库文件的父目录得先存在,否则首次建库报 unable to open。
	if dir := filepath.Dir(path); dir != "" && dir != "." {
		_ = os.MkdirAll(dir, 0o755)
	}

	sqldb, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, fmt.Errorf("打开 SQLite 失败: %w", err)
	}

	// SQLite 写是串行的:多连接并发写只会互相撞 "database is locked"。
	// 单连接 + WAL(读写不互斥)+ busy_timeout(撞上了等而不是立刻报错)最稳。
	sqldb.SetMaxOpenConns(1)
	if _, err := sqldb.Exec(`PRAGMA journal_mode=WAL;`); err != nil {
		sqldb.Close()
		return nil, fmt.Errorf("设置 WAL 失败: %w", err)
	}
	if _, err := sqldb.Exec(`PRAGMA busy_timeout=5000;`); err != nil {
		sqldb.Close()
		return nil, fmt.Errorf("设置 busy_timeout 失败: %w", err)
	}

	d := &DB{db: sqldb, driver: "sqlite"}
	if err := d.prepareSchema(); err != nil {
		sqldb.Close()
		return nil, err
	}
	return d, nil
}

// Driver 返回后端名,给启动日志用。
func (d *DB) Driver() string { return d.driver }

// leftN 返回"取列前 n 个字符"的 SQL 片段,后面跟一个 ? 占位符收 n。
// MySQL 有 LEFT();SQLite 没有,用等价的 substr(col,1,?)。两者结果一致,
// 且 MySQL 分支产出的 SQL 与从前逐字相同(LEFT(col, ?))。
func (d *DB) leftN(col string) string {
	if d.driver == "sqlite" {
		return "substr(" + col + ", 1, ?)"
	}
	return "LEFT(" + col + ", ?)"
}

// forUpdate 返回行级排他锁子句。MySQL 用 FOR UPDATE;SQLite 不支持该语法,
// 而它连接池锁死在单连接(见 openSQLite),事务天然串行,不需要也返回空串。
func (d *DB) forUpdate() string {
	if d.driver == "sqlite" {
		return ""
	}
	return " FOR UPDATE"
}

// Close 关闭数据库。
func (d *DB) Close() error { return d.db.Close() }

// Ping 供就绪检查使用，不返回连接串或数据库内部细节。
func (d *DB) Ping(ctx context.Context) error { return d.db.PingContext(ctx) }
