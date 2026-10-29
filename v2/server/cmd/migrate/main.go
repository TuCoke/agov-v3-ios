// migrate 默认输出迁移计划；只有显式 -apply 才打开独立 v2 数据库。
package main

import (
	"autogov1/v2/adapters/persistence/migrations"
	"autogov1/v2/adapters/persistence/sqlstore"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strings"
)

func main() {
	driver := flag.String("driver", "mysql", "mysql 或 sqlite")
	apply := flag.Bool("apply", false, "显式应用数据库迁移")
	flag.Parse()
	statements := migrations.MySQL
	if *driver == "sqlite" {
		statements = migrations.SQLite
	} else if *driver != "mysql" {
		fmt.Fprintln(os.Stderr, "数据库类型无效")
		os.Exit(1)
	}
	type step struct {
		Number int    `json:"number"`
		SHA256 string `json:"sha256"`
	}
	plan := []step{}
	for i, statement := range statements {
		sum := sha256.Sum256([]byte(statement))
		plan = append(plan, step{i + 1, hex.EncodeToString(sum[:])})
	}
	if !*apply {
		_ = json.NewEncoder(os.Stdout).Encode(struct {
			Driver     string   `json:"driver"`
			Baseline   []step   `json:"baseline"`
			Extensions []string `json:"extensions"`
		}{*driver, plan, []string{"kernel_updates", "material_guards", "material_items", "material_images", "material_publications", "runtime_logs", "workflow_versions", "interaction_events", "device_execution_holds", "integration_credentials", "execution_artifacts", "execution_verifications", "workflow_waits", "schedules", "execution_runs", "execution_dispatch_guard", "execution_dispatches", "execution_device_leases", "operations", "operation_outputs", "operation_slots"}})
		return
	}
	dsn := os.Getenv("AUTOGO_V2_MYSQL_DSN")
	if dsn == "" {
		fmt.Fprintln(os.Stderr, "请设置独立的 AUTOGO_V2_MYSQL_DSN")
		os.Exit(1)
	}
	actualDriver := "mysql"
	if strings.HasPrefix(dsn, "file:") || strings.HasPrefix(dsn, "sqlite:") || !strings.Contains(dsn, "@tcp(") {
		actualDriver = "sqlite"
	}
	if actualDriver != *driver {
		fmt.Fprintln(os.Stderr, "连接串与 -driver 不一致，未打开数据库")
		os.Exit(1)
	}
	db, err := store.Open(dsn)
	if err != nil {
		fmt.Fprintln(os.Stderr, "数据库迁移失败，请检查服务端日志与配置")
		os.Exit(1)
	}
	defer db.Close()
	if db.Driver() != *driver {
		fmt.Fprintln(os.Stderr, "实际数据库类型与 -driver 不一致")
		os.Exit(1)
	}
	if err = db.InitRuns(context.Background()); err == nil {
		err = db.InitOperations(context.Background())
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "执行仓库初始化失败")
		os.Exit(1)
	}
	fmt.Println("v2 数据库迁移完成；没有迁移旧库数据或自动执行回退。")
}
