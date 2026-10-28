// tenant-import 只提供显式的历史数据复制；默认预览，不在运行服务中自动认领数据。
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strings"

	"autogov1/v2/adapters/persistence/sqlstore"
	"autogov1/v2/tools/migration/tenantimport"
)

func main() {
	dsn := flag.String("dsn", os.Getenv("AUTOGO_V2_MYSQL_DSN"), "数据库连接串，建议通过环境变量提供")
	tenant := flag.String("tenant", "", "经管理员确认的目标租户ID")
	data := flag.String("data", "", "旧AUTOGO_DATA_DIR目录")
	all := flag.Bool("all", false, "明确选择旧全局库的全部流程和素材")
	apply := flag.Bool("apply", false, "执行复制；默认仅预览")
	names := flag.String("flows", "", "选中的流程名称，以逗号分隔")
	ids := flag.String("materials", "", "选中的素材ID，以逗号分隔")
	flag.Parse()
	if *dsn == "" || *tenant == "" || *data == "" {
		fmt.Fprintln(os.Stderr, "必须提供dsn、tenant和data")
		os.Exit(2)
	}
	db, err := store.Open(*dsn)
	if err != nil {
		fmt.Fprintln(os.Stderr, "数据库打开失败")
		os.Exit(1)
	}
	defer db.Close()
	split := func(s string) []string {
		var out []string
		for _, part := range strings.Split(s, ",") {
			if value := strings.TrimSpace(part); value != "" {
				out = append(out, value)
			}
		}
		return out
	}
	report, err := migration.ImportLegacy(context.Background(), db, migration.Options{TenantID: *tenant, DataDir: *data, All: *all, Apply: *apply, FlowNames: split(*names), MaterialIDs: split(*ids)})
	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")
	_ = encoder.Encode(report)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
