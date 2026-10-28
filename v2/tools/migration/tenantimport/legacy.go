// Package migration 提供显式归属的历史数据复制，不在服务启动时猜测旧全局数据属于谁。
package migration

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"autogov1/v2/adapters/persistence/sqlstore"
	"autogov1/v2/core/artifact/materials"
	"autogov1/v2/core/workflow/engine"
)

type Options struct {
	TenantID, DataDir      string
	All, Apply             bool
	FlowNames, MaterialIDs []string
}
type Report struct {
	TenantID                 string   `json:"tenantId"`
	Apply                    bool     `json:"apply"`
	Flows                    []string `json:"flows"`
	Materials                []string `json:"materials"`
	CopiedFlows              int      `json:"copiedFlows"`
	CopiedMaterials          int      `json:"copiedMaterials"`
	CopiedImages             int      `json:"copiedImages"`
	CopiedPublications       int      `json:"copiedPublications"`
	SkippedExistingFlows     int      `json:"skippedExistingFlows"`
	SkippedExistingMaterials int      `json:"skippedExistingMaterials"`
}

// ImportLegacy 默认只预览。应用时只复制到显式指定的租户，绝不覆盖私有数据或删除旧文件。
// DataDir 对应服务端 AUTOGO_V2_DATA_DIR；本函数仅供离线维护命令使用。
func ImportLegacy(ctx context.Context, db *store.DB, opts Options) (Report, error) {
	report := Report{TenantID: opts.TenantID, Apply: opts.Apply, Flows: []string{}, Materials: []string{}}
	if opts.TenantID == "" || !db.TenantActive(ctx, opts.TenantID) {
		return report, fmt.Errorf("目标租户不存在或已停用")
	}
	if opts.DataDir == "" {
		return report, fmt.Errorf("必须明确指定旧数据目录")
	}
	root, err := filepath.Abs(opts.DataDir)
	if err != nil {
		return report, err
	}
	info, err := os.Stat(root)
	if err != nil || !info.IsDir() {
		return report, fmt.Errorf("旧数据目录不存在")
	}
	if opts.Apply && !opts.All && len(opts.FlowNames) == 0 && len(opts.MaterialIDs) == 0 {
		return report, fmt.Errorf("应用前必须通过资源名称/ID或all明确选择范围")
	}
	materials.SetDir(filepath.Join(root, "materials"))
	target, err := materials.ForTenant(opts.TenantID)
	if err != nil {
		return report, err
	}
	selected := func(id string, ids []string) bool {
		if opts.All {
			return true
		}
		for _, want := range ids {
			if want == id {
				return true
			}
		}
		return !opts.Apply && len(opts.FlowNames) == 0 && len(opts.MaterialIDs) == 0
	}
	bodies, err := db.ListFlowBodies(ctx, "")
	if err != nil {
		return report, err
	}
	for _, body := range bodies {
		if err := ctx.Err(); err != nil {
			return report, err
		}
		var f flows.Flow
		if err := json.Unmarshal([]byte(body), &f); err != nil {
			return report, fmt.Errorf("旧流程解析失败")
		}
		if !selected(f.Name, opts.FlowNames) {
			continue
		}
		report.Flows = append(report.Flows, f.Name)
		if _, err := db.GetFlow(ctx, opts.TenantID, f.Name); err == nil {
			report.SkippedExistingFlows++
			continue
		} else if err != store.ErrFlowNotFound {
			return report, err
		}
		if !opts.Apply {
			continue
		}
		f.Owner = opts.TenantID
		encoded, err := json.Marshal(f)
		if err != nil {
			return report, err
		}
		created, err := db.InsertFlowIfAbsent(ctx, opts.TenantID, f.Name, f.Platform, f.Intent, string(encoded), f.Status, f.Source)
		if err != nil {
			return report, err
		}
		if created {
			report.CopiedFlows++
		} else {
			report.SkippedExistingFlows++
		}
	}
	items, err := materials.List("")
	if err != nil {
		return report, err
	}
	selectedMaterials := map[string]bool{}
	images := map[string]string{}
	for _, m := range items {
		if err := ctx.Err(); err != nil {
			return report, err
		}
		if !selected(m.ID, opts.MaterialIDs) {
			continue
		}
		report.Materials = append(report.Materials, m.ID)
		selectedMaterials[m.ID] = true
		if _, err := target.Get(m.ID); err == nil {
			report.SkippedExistingMaterials++
			continue
		} else if !os.IsNotExist(err) {
			return report, err
		}
		if !opts.Apply {
			continue
		}
		for i, src := range m.Images {
			parsed, err := url.Parse(src)
			if err != nil {
				return report, fmt.Errorf("旧图片引用无效")
			}
			if parsed.IsAbs() || !strings.HasPrefix(parsed.Path, "/materials/img/") {
				continue
			}
			if copied, ok := images[src]; ok {
				m.Images[i] = copied
				continue
			}
			name := strings.TrimPrefix(parsed.Path, "/materials/img/")
			if name == "" || name == "." || name == ".." || strings.ContainsAny(name, "/\\:") {
				return report, fmt.Errorf("旧图片路径无效")
			}
			path := filepath.Join(materials.ImageDir(), name)
			info, err := os.Lstat(path)
			if err != nil || !info.Mode().IsRegular() {
				return report, fmt.Errorf("旧图片不存在或不是普通文件")
			}
			file, err := os.Open(path)
			if err != nil {
				return report, err
			}
			data, readErr := io.ReadAll(io.LimitReader(file, (16<<20)+1))
			file.Close()
			if readErr != nil || len(data) > 16<<20 {
				return report, fmt.Errorf("旧图片读取失败或超过16MB")
			}
			copied, err := target.SaveImage(name, data)
			if err != nil {
				return report, err
			}
			images[src] = copied
			m.Images[i] = copied
			report.CopiedImages++
		}
		created, err := target.ImportIfAbsent(m)
		if err != nil {
			return report, err
		}
		if created {
			report.CopiedMaterials++
		} else {
			report.SkippedExistingMaterials++
		}
	}
	if !opts.Apply {
		return report, nil
	}
	previous, err := target.Publications()
	if err != nil {
		return report, err
	}
	existing := map[string]bool{}
	for _, p := range previous {
		existing[p.MaterialID+"\x00"+p.DeviceID] = true
	}
	publications, err := materials.Publications()
	if err != nil {
		return report, err
	}
	for _, p := range publications {
		key := p.MaterialID + "\x00" + p.DeviceID
		if !selectedMaterials[p.MaterialID] || existing[key] {
			continue
		}
		if err := target.AddPublication(p); err != nil {
			return report, err
		}
		existing[key] = true
		report.CopiedPublications++
	}
	return report, nil
}
