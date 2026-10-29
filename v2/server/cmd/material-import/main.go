// material-import 显式迁入指定租户的旧文件素材；默认只读源目录并打印数量。
package main

import (
	"autogov1/v2/adapters/persistence/sqlstore"
	"autogov1/v2/core/artifact/materials"
	"autogov1/v2/core/operation"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"path"
	"strings"
	"time"
)

type report struct {
	Materials    int  `json:"materials"`
	Created      int  `json:"created"`
	Existing     int  `json:"existing"`
	Conflicts    int  `json:"conflicts"`
	Publications int  `json:"publications"`
	Apply        bool `json:"apply"`
}

func sameContent(a, b *materials.Material) bool {
	left, right := *a, *b
	left.Revision = 0
	right.Revision = 0
	left.Created = 0
	right.Created = 0
	left.Updated = 0
	right.Updated = 0
	left.Owner = ""
	right.Owner = ""
	x, _ := json.Marshal(left)
	y, _ := json.Marshal(right)
	return string(x) == string(y)
}

func run() error {
	source := flag.String("source", "", "旧版素材根目录，按 tenants/租户摘要读取")
	tenant := flag.String("tenant", "", "已存在的目标租户 ID")
	apply := flag.Bool("apply", false, "显式写入目标数据库；不覆盖既有素材")
	flag.Parse()
	if *source == "" || *tenant == "" {
		return fmt.Errorf("必须提供 -source 和 -tenant")
	}
	lib, err := materials.FileLibrary(*source, *tenant)
	if err != nil {
		return err
	}
	items, err := lib.List("")
	if err != nil {
		return err
	}
	pubs, err := lib.Publications()
	if err != nil {
		return err
	}
	summary := report{Materials: len(items), Publications: len(pubs), Apply: *apply}
	if !*apply {
		return json.NewEncoder(os.Stdout).Encode(summary)
	}
	// 明确要求已配置的主密钥，不能为了导入临时生成一个随后遗失的密钥。
	if os.Getenv("AUTOGO_V2_TOKEN_KEY") == "" || os.Getenv("AUTOGO_V2_MYSQL_DSN") == "" {
		return fmt.Errorf("必须配置目标数据库和 AUTOGO_V2_TOKEN_KEY")
	}
	if err := store.InitSecretKey("."); err != nil {
		return fmt.Errorf("主密钥配置无效")
	}
	db, err := store.Open(os.Getenv("AUTOGO_V2_MYSQL_DSN"))
	if err != nil {
		return fmt.Errorf("打开目标数据库失败")
	}
	defer db.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
	defer cancel()
	ctx = operation.WithPrincipal(ctx, operation.Principal{TenantID: *tenant, ActorID: "maintenance:material-import"})
	if !db.TenantActive(ctx, *tenant) {
		return fmt.Errorf("目标租户不存在或未启用")
	}
	imported := map[string]bool{}
	for _, m := range items {
		for i, url := range m.Images {
			if !strings.HasPrefix(url, "/materials/img/") {
				return fmt.Errorf("源素材包含非本地图片，请先整理源数据")
			}
			image, err := lib.ReadImage(path.Base(url))
			if err != nil {
				return fmt.Errorf("读取源图片失败，源数据保持不变")
			}
			saved, err := db.SaveMaterialImage(ctx, *tenant, image.Name, image.Data)
			if err != nil {
				return err
			}
			m.Images[i] = saved
		}
		saved, created, err := db.SaveMaterial(ctx, *tenant, m, true)
		if err != nil {
			return err
		}
		if created {
			summary.Created++
		} else {
			summary.Existing++
			if !sameContent(m, saved) {
				summary.Conflicts++
				continue
			}
		}
		imported[m.ID] = true
	}
	for _, p := range pubs {
		if !imported[p.MaterialID] {
			continue
		}
		if err := db.PutMaterialPublication(ctx, *tenant, p); err != nil {
			if errors.Is(err, materials.ErrConflict) {
				summary.Conflicts++
				continue
			}
			return err
		}
	}
	// 保留源历史状态，不把历史 done 当成已重新验证的真实业务结果。
	return json.NewEncoder(os.Stdout).Encode(summary)
}
func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
