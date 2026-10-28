// dbinit —— 初始化/检查 MySQL 数据库。
//
// 部署到 MySQL 时先跑它一次:建库(如果还没有)、验证连通、跑迁移、打印现状。
// 之所以单独一个命令而不是让服务端启动时自动建库:
// 建库需要的权限(CREATE DATABASE)比日常跑高得多,不该让常驻服务一直握着那个权限。
//
// 用法:
//
//	dbinit -dsn "root:密码@tcp(1.2.3.4:3306)/" -db autogov     建库 + 迁移
//	dbinit -dsn "..." -db autogov -check                       只看现状,不改动
//
// 【密码不要写进任何文件】—— 用环境变量传:
//
//	AUTOGO_V2_MYSQL_DSN="user:pass@tcp(host:3306)/autogov?parseTime=true&charset=utf8mb4"
package main

import (
	"context"
	"database/sql"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

func main() {
	dsn := flag.String("dsn", os.Getenv("AUTOGO_V2_MYSQL_DSN"), "MySQL DSN(默认取 AUTOGO_V2_MYSQL_DSN 环境变量)")
	dbName := flag.String("db", "autogov", "数据库名")
	check := flag.Bool("check", false, "只检查,不建库不迁移")
	flag.Parse()

	if *dsn == "" {
		fmt.Fprintln(os.Stderr, "缺 DSN。用 -dsn 或环境变量 AUTOGO_V2_MYSQL_DSN 传:")
		fmt.Fprintln(os.Stderr, `  user:pass@tcp(host:3306)/`)
		os.Exit(1)
	}

	// 连到【服务器】而不是某个库:库还不存在时,带库名的 DSN 会直接连不上。
	base := *dsn
	if i := strings.LastIndex(base, "/"); i >= 0 {
		base = base[:i+1]
	}

	fmt.Println("连接 MySQL…")
	db, err := sql.Open("mysql", base)
	if err != nil {
		fail("打开连接失败", err)
	}
	defer db.Close()
	db.SetConnMaxLifetime(3 * time.Minute)

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		fail("连不上(检查地址/端口/账号密码/服务器防火墙是否放行本机 IP)", err)
	}

	var ver string
	_ = db.QueryRowContext(ctx, "SELECT VERSION()").Scan(&ver)
	fmt.Printf("  已连接,MySQL 版本 %s\n", ver)

	// 库名不能用占位符(标识符不是值),所以只能拼字符串 —— 因此必须先自己校验,
	// 否则就是一个现成的注入口。只允许字母数字下划线。
	if !safeIdent(*dbName) {
		fail("库名只允许字母数字下划线", fmt.Errorf("%q", *dbName))
	}

	if *check {
		showState(ctx, db, *dbName)
		return
	}

	// utf8mb4:中文和 emoji 都要存(设备备注、素材标题里都可能有)。
	// utf8mb3 存不下 emoji,写进去会报 Incorrect string value —— 这坑很经典。
	// 排序规则用 general_ci:大小写不敏感,和 SQLite 的默认行为接近,迁移时行为一致。
	stmt := fmt.Sprintf(
		"CREATE DATABASE IF NOT EXISTS `%s` CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci", *dbName)
	if _, err := db.ExecContext(ctx, stmt); err != nil {
		fail("建库失败(账号可能没有 CREATE 权限)", err)
	}
	fmt.Printf("  数据库 %s 已就绪(utf8mb4)\n", *dbName)

	showState(ctx, db, *dbName)

	fmt.Println()
	fmt.Println("下一步:把这个 DSN 配给服务端")
	fmt.Printf("  AUTOGO_V2_MYSQL_DSN=\"user:pass@tcp(host:3306)/%s?parseTime=true&charset=utf8mb4&loc=Local\"\n", *dbName)
	fmt.Println("  服务端启动时会自动跑建表迁移。")
}

func showState(ctx context.Context, db *sql.DB, name string) {
	rows, err := db.QueryContext(ctx,
		`SELECT table_name, table_rows FROM information_schema.tables WHERE table_schema = ?`, name)
	if err != nil {
		fmt.Fprintln(os.Stderr, "  读表结构失败:", err)
		return
	}
	defer rows.Close()
	n := 0
	fmt.Println("  现有表:")
	for rows.Next() {
		var t string
		var c sql.NullInt64
		if err := rows.Scan(&t, &c); err == nil {
			fmt.Printf("    %-16s ~%d 行\n", t, c.Int64)
			n++
		}
	}
	if n == 0 {
		fmt.Println("    (空库,还没建表)")
	}
}

func safeIdent(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if !(r == '_' || (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9')) {
			return false
		}
	}
	return true
}

func fail(msg string, err error) {
	fmt.Fprintf(os.Stderr, "[失败] %s: %v\n", msg, err)
	os.Exit(1)
}
