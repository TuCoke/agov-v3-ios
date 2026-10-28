package store

import (
	schemas "autogov1/v2/adapters/persistence/migrations"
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
var migrations = schemas.MySQL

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
var sqliteSchema = schemas.SQLite

// migrateSQLite 建"最终 schema"。全部 IF NOT EXISTS,幂等,重复启动无害。
func (d *DB) migrateSQLite() error {
	for i, ddl := range sqliteSchema {
		if _, err := d.db.Exec(ddl); err != nil {
			return fmt.Errorf("SQLite 建表第 %d 步失败: %w", i+1, err)
		}
	}
	return nil
}
