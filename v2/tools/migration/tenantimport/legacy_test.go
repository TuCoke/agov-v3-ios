package migration

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"autogov1/v2/adapters/persistence/sqlstore"
	"autogov1/v2/core/artifact/materials"
	"autogov1/v2/core/workflow/engine"
)

func TestLegacyImportPreviewIsolationAndNoOverwrite(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	db, err := store.Open(filepath.Join(root, "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.CreateTenant(ctx, "a", "目标租户"); err != nil {
		t.Fatal(err)
	}
	oldFlow := flows.Flow{Name: "旧流程", Owner: "default", Steps: []flows.Step{{Do: "等"}}}
	body, _ := json.Marshal(oldFlow)
	if err := db.SaveFlow(ctx, "", oldFlow.Name, "", "", string(body), "verified", "human", "", ""); err != nil {
		t.Fatal(err)
	}
	materials.SetDir(filepath.Join(root, "materials"))
	image, err := materials.SaveImage("a.png", []byte("private-bytes"))
	if err != nil {
		t.Fatal(err)
	}
	old, err := materials.Save(&materials.Material{Title: "旧素材", Body: "private-body", Platforms: []string{"xhs"}, Images: []string{image}})
	if err != nil {
		t.Fatal(err)
	}
	if err := materials.AddPublication(materials.Publication{MaterialID: old.ID, DeviceID: "phone", Status: "done"}); err != nil {
		t.Fatal(err)
	}
	opts := Options{TenantID: "a", DataDir: root, All: true}
	preview, err := ImportLegacy(ctx, db, opts)
	if err != nil || len(preview.Flows) != 1 || len(preview.Materials) != 1 || preview.CopiedMaterials != 0 {
		t.Fatal("预览错误", preview, err)
	}
	target, _ := materials.ForTenant("a")
	if _, err := target.Get(old.ID); !os.IsNotExist(err) {
		t.Fatal("预览写入素材", err)
	}
	if _, err := db.GetFlow(ctx, "a", oldFlow.Name); err != store.ErrFlowNotFound {
		t.Fatal("预览写入流程", err)
	}
	opts.Apply = true
	result, err := ImportLegacy(ctx, db, opts)
	if err != nil || result.CopiedFlows != 1 || result.CopiedMaterials != 1 || result.CopiedImages != 1 || result.CopiedPublications != 1 {
		t.Fatal("复制结果错误", result, err)
	}
	saved, err := target.Get(old.ID)
	if err != nil || saved.Owner != "a" || saved.Body != "private-body" {
		t.Fatal("目标素材归属或内容错误", saved, err)
	}
	bytes, err := os.ReadFile(filepath.Join(target.ImageDir(), filepath.Base(saved.Images[0])))
	if err != nil || string(bytes) != "private-bytes" {
		t.Fatal("图片未复制到租户目录", err)
	}
	other, _ := materials.ForTenant("b")
	if _, err := other.Get(old.ID); !os.IsNotExist(err) {
		t.Fatal("迁移素材跨租户可见", err)
	}
	saved.Body = "用户后续修改"
	if _, err := target.Save(saved); err != nil {
		t.Fatal(err)
	}
	repeated, err := ImportLegacy(ctx, db, opts)
	if err != nil || repeated.SkippedExistingFlows != 1 || repeated.SkippedExistingMaterials != 1 || repeated.CopiedImages != 0 || repeated.CopiedPublications != 0 {
		t.Fatal("重复迁移不幂等", repeated, err)
	}
	saved, err = target.Get(old.ID)
	if err != nil || saved.Body != "用户后续修改" {
		t.Fatal("重复迁移覆盖了私有内容", err)
	}
	legacy, err := materials.Get(old.ID)
	if err != nil || legacy.Owner != "default" || legacy.Body != "private-body" {
		t.Fatal("迁移修改了原始素材", err)
	}
	if _, err := ImportLegacy(ctx, db, Options{TenantID: "a", DataDir: root, Apply: true}); err == nil {
		t.Fatal("没有确认范围仍执行复制")
	}
}
