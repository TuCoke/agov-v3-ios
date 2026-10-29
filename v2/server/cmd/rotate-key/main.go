// rotate-key 只读取环境变量中的密钥；默认打印计划，显式 -scan 或 -apply 才连接数据库。
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"autogov1/v2/adapters/persistence/sqlstore"
)

func main() {
	apply := flag.Bool("apply", false, "将旧密文按批次重加密为当前主密钥")
	scan := flag.Bool("scan", false, "只扫描密文可读性及主密钥覆盖情况")
	limit := flag.Int("limit", 1000, "本次最多重加密条数，1 至 100000")
	flag.Parse()
	if !*apply && !*scan {
		fmt.Println("配置 AUTOGO_V2_TOKEN_KEY 为当前写密钥，AUTOGO_V2_TOKEN_DECRYPT_KEYS 为兼容读取密钥的 JSON 数组。先让所有实例兼容新密钥，再切换写密钥；使用 -scan 读取统计，-apply 显式重加密。未连接数据库。")
		return
	}
	if os.Getenv("AUTOGO_V2_TOKEN_KEY") == "" || os.Getenv("AUTOGO_V2_MYSQL_DSN") == "" || *limit < 1 || *limit > 100000 {
		fmt.Fprintln(os.Stderr, "缺少明确的主密钥、数据库配置或有效批次上限")
		os.Exit(1)
	}
	if err := store.InitSecretKey(""); err != nil {
		fmt.Fprintln(os.Stderr, "密钥配置不可用")
		os.Exit(1)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	db, err := store.OpenExisting(ctx, os.Getenv("AUTOGO_V2_MYSQL_DSN"), !*apply)
	if err != nil {
		fmt.Fprintln(os.Stderr, "数据库不可用")
		os.Exit(1)
	}
	defer db.Close()
	report, err := db.RotateSecrets(ctx, *apply, *limit)
	_ = json.NewEncoder(os.Stdout).Encode(report)
	if err != nil || report.Unreadable > 0 || report.Conflicts > 0 {
		fmt.Fprintln(os.Stderr, "轮换未完全收敛，请保留兼容解密密钥并核对维护记录")
		os.Exit(1)
	}
}
