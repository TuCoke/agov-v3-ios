// import —— 一次性:把改造前的 JSON 文件导进数据库。
//
// 跑一次就可以丢掉这个命令。它不是产品功能,是迁移工具 ——
// 之所以做成独立命令而不是"服务端启动时自动导",是因为自动导入会在
// 出错时把库搞成半吊子状态,而这种一次性操作应该由人盯着跑、看着结果。
//
// 用法:
//
//	import -db ./data/autogov.db -devices ./data/devices -tenant t_default [-dry]
//
// 导入前请先备份 data/ 目录 —— 这一步不可逆。
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"autogov1/v2/adapters/persistence/sqlstore"
)

// oldProfile 是改造前 devices.Profile 的形状(JSON tag 必须一字不差)。
// 这里重新声明而不是 import devices 包:那个包马上要删,导入工具不该拦着它下线。
type oldProfile struct {
	ID    string `json:"id"`
	Name  string `json:"备注名,omitempty"`
	Group string `json:"分组,omitempty"`
	Note  string `json:"备注,omitempty"`
	Owner string `json:"owner,omitempty"` // 旧字段,恒为 "default",导入时忽略
}

func main() {
	dbPath := flag.String("db", "./data/autogov.db", "数据库文件")
	devDir := flag.String("devices", "./data/devices", "旧的设备档案目录")
	tenant := flag.String("tenant", "", "导入到哪个租户 id(留空=首个租户)")
	dry := flag.Bool("dry", false, "只看会导入什么,不写库")
	flag.Parse()

	db, err := store.Open(*dbPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, "打开数据库失败:", err)
		os.Exit(1)
	}
	defer db.Close()
	ctx := context.Background()

	// 目标租户:没指定就用首个(Bootstrap 建的那个)
	tid := *tenant
	if tid == "" {
		ts, err := db.ListTenants(ctx)
		if err != nil || len(ts) == 0 {
			fmt.Fprintln(os.Stderr, "库里还没有租户。先启动一次服务端(会自动创建),或用 cardkey -new 建一个。")
			os.Exit(1)
		}
		tid = ts[0].ID
		fmt.Printf("目标租户:%s(%s)\n", ts[0].ID, ts[0].Name)
	}

	entries, err := os.ReadDir(*devDir)
	if err != nil {
		fmt.Fprintln(os.Stderr, "读设备目录失败:", err)
		os.Exit(1)
	}

	var ok, skip int
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		b, err := os.ReadFile(filepath.Join(*devDir, e.Name()))
		if err != nil {
			fmt.Printf("  [跳过] %s 读取失败: %v\n", e.Name(), err)
			skip++
			continue
		}
		var p oldProfile
		if err := json.Unmarshal(b, &p); err != nil || p.ID == "" {
			fmt.Printf("  [跳过] %s 解析失败或缺 id\n", e.Name())
			skip++
			continue
		}
		fmt.Printf("  %s  备注名=%q 分组=%q\n", p.ID, p.Name, p.Group)
		if *dry {
			ok++
			continue
		}
		// created_at 用文件 mtime:事后补时间戳没有真实值可用,
		// 而"这台设备什么时候进来的"在排查时是有意义的信息。
		var createdAt int64
		if fi, err := e.Info(); err == nil {
			createdAt = fi.ModTime().Unix()
		}
		dev := &store.Device{
			ID: p.ID, Name: p.Name, Group: p.Group, Note: p.Note, CreatedAt: createdAt,
		}
		if err := db.SaveDevice(ctx, tid, dev); err != nil {
			fmt.Printf("  [失败] %s: %v\n", p.ID, err)
			skip++
			continue
		}
		ok++
	}

	fmt.Println()
	if *dry {
		fmt.Printf("演练完成:%d 条可导入,%d 条跳过。去掉 -dry 真正执行。\n", ok, skip)
		return
	}
	fmt.Printf("导入完成:%d 条成功,%d 条跳过。\n", ok, skip)
	fmt.Println("确认控制台一切正常后,旧的 data/devices/ 目录就可以删了(建议先留几天)。")
}
