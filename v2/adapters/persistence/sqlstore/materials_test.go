package store

import (
	"autogov1/v2/core/artifact/materials"
	"autogov1/v2/core/execution"
	"context"
	"encoding/base64"
	"errors"
	"path/filepath"
	"strings"
	"testing"
)

// 本批只编写多实例存储断言，不运行。
func materialStores(t *testing.T) (*DB, *DB) {
	t.Helper()
	_ = durableRunDB(t)
	file := filepath.Join(t.TempDir(), "shared-materials.db")
	first, err := Open(file)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { first.Close() })
	second, err := Open(file)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { second.Close() })
	seedTenantCard(t, first, "materials-a", "materials-card-a", 10)
	seedTenantCard(t, first, "materials-b", "materials-card-b", 10)
	return first, second
}
func TestMaterialSharedStorageRejectsLostUpdates(t *testing.T) {
	first, second := materialStores(t)
	ctx := context.Background()
	initial, _, err := first.SaveMaterial(ctx, "materials-a", &materials.Material{Title: "初始内容", Platforms: []string{"xhs"}}, false)
	if err != nil {
		t.Fatal(err)
	}
	left, err := first.GetMaterial(ctx, "materials-a", initial.ID)
	if err != nil {
		t.Fatal(err)
	}
	right, err := second.GetMaterial(ctx, "materials-a", initial.ID)
	if err != nil {
		t.Fatal(err)
	}
	left.Title = "实例一修改"
	saved, _, err := first.SaveMaterial(ctx, "materials-a", left, false)
	if err != nil {
		t.Fatal(err)
	}
	right.Title = "实例二旧页面"
	if _, _, err := second.SaveMaterial(ctx, "materials-a", right, false); !errors.Is(err, materials.ErrConflict) {
		t.Fatalf("丢失更新未拒绝: %v", err)
	}
	if err := second.DeleteMaterial(ctx, "materials-a", initial.ID, initial.Revision); !errors.Is(err, materials.ErrConflict) {
		t.Fatalf("旧版本删除未拒绝: %v", err)
	}
	if _, err := second.GetMaterial(ctx, "materials-b", initial.ID); !errors.Is(err, materials.ErrNotFound) {
		t.Fatalf("读取其他租户素材: %v", err)
	}
	if err := second.DeleteMaterial(ctx, "materials-a", initial.ID, saved.Revision); err != nil {
		t.Fatal(err)
	}
}
func TestPublicationUsesPlatformAndPreservesVersion(t *testing.T) {
	first, second := materialStores(t)
	ctx := context.Background()
	a := materials.Publication{MaterialID: "material", DeviceID: "phone", Platform: "xhs", Status: "done", Note: "原始事实"}
	if err := first.PutMaterialPublication(ctx, "materials-a", a); err != nil {
		t.Fatal(err)
	}
	b := a
	b.Platform = "douyin"
	if err := second.PutMaterialPublication(ctx, "materials-a", b); err != nil {
		t.Fatal(err)
	}
	a.Status = "failed"
	if err := second.PutMaterialPublication(ctx, "materials-a", a); !errors.Is(err, materials.ErrConflict) {
		t.Fatalf("无版本覆盖历史: %v", err)
	}
	rows, err := first.MaterialPublications(ctx, "materials-a")
	if err != nil || len(rows) != 2 {
		t.Fatalf("不同平台记录被覆盖: %+v %v", rows, err)
	}
	other, err := second.MaterialPublications(ctx, "materials-b")
	if err != nil || len(other) != 0 {
		t.Fatalf("发布记录跨租户: %+v %v", other, err)
	}
}

func TestMaterialReservationIsUniqueAcrossBatches(t *testing.T) {
	db := durableRunDB(t)
	ctx := context.Background()
	first := sampleRun()
	first.TenantID = "tenant"
	first.ID = "material-run-a"
	first.BatchID = "material-batch-a"
	first.MaterialID = "material"
	if _, _, err := db.CreateBatch(ctx, []execution.Run{first}, "material-request-a", "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"); err != nil {
		t.Fatal(err)
	}
	second := first
	second.ID = "material-run-b"
	second.BatchID = "material-batch-b"
	if _, _, err := db.CreateBatch(ctx, []execution.Run{second}, "material-request-b", "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"); !errors.Is(err, execution.ErrMaterialBusy) {
		t.Fatalf("同一素材设备被重复预约: %v", err)
	}
	if err := db.Transition(ctx, first.TenantID, first.ID, execution.Canceled, 0); err != nil {
		t.Fatal(err)
	}
	if _, created, err := db.CreateBatch(ctx, []execution.Run{second}, "material-request-b", "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"); err != nil || !created {
		t.Fatalf("取消后仍不能显式重新预约: %v", err)
	}
}

func TestMaterialImagesAreSharedButTenantBound(t *testing.T) {
	first, second := materialStores(t)
	ctx := context.Background()
	image, err := base64.StdEncoding.DecodeString("iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mP8/x8AAwMCAO+aVZkAAAAASUVORK5CYII=")
	if err != nil {
		t.Fatal(err)
	}
	url, err := first.SaveMaterialImage(ctx, "materials-a", "original.png", image)
	if err != nil {
		t.Fatal(err)
	}
	same, err := second.SaveMaterialImage(ctx, "materials-a", "another.png", image)
	if err != nil || same != url {
		t.Fatalf("跨实例重复上传没有合并: %s %v", same, err)
	}
	name := strings.TrimPrefix(url, "/materials/img/")
	saved, err := second.ReadMaterialImage(ctx, "materials-a", name)
	if err != nil || string(saved.Data) != string(image) {
		t.Fatalf("另一实例不能读取图片: %v", err)
	}
	material, _, err := first.SaveMaterial(ctx, "materials-a", &materials.Material{Title: "带图片素材", Platforms: []string{"xhs"}, Images: []string{url}}, false)
	if err != nil {
		t.Fatal(err)
	}
	if err := first.PutMaterialPublication(ctx, "materials-a", materials.Publication{MaterialID: material.ID, DeviceID: "phone", Platform: "xhs", Status: "done"}); err != nil {
		t.Fatal(err)
	}
	if err := second.DeleteMaterial(ctx, "materials-a", material.ID, material.Revision); err != nil {
		t.Fatal(err)
	}
	if _, err := second.ReadMaterialImage(ctx, "materials-a", name); err != nil {
		t.Fatal("删除素材破坏了已预约任务可能引用的图片")
	}
	history, err := second.MaterialPublications(ctx, "materials-a")
	if err != nil || len(history) != 1 {
		t.Fatal("删除素材抹掉了发布事实")
	}
	if _, err := second.ReadMaterialImage(ctx, "materials-b", name); !errors.Is(err, materials.ErrNotFound) {
		t.Fatalf("图片跨租户泄漏: %v", err)
	}
	if _, err := first.SaveMaterialImage(ctx, "materials-a", "fake.png", []byte("not an image")); err == nil {
		t.Fatal("只改文件后缀就绕过图片类型检查")
	}
}
func TestPendingPublicationIsNotCountedAsPublished(t *testing.T) {
	first, _ := materialStores(t)
	ctx := context.Background()
	for _, p := range []materials.Publication{
		{MaterialID: "m", DeviceID: "phone", Platform: "xhs", Status: "done"},
		{MaterialID: "m", DeviceID: "phone", Platform: "douyin", Status: "done"},
		{MaterialID: "m", DeviceID: "pending-phone", Platform: "xhs", Status: "pending"},
	} {
		if err := first.PutMaterialPublication(ctx, "materials-a", p); err != nil {
			t.Fatal(err)
		}
	}
	counts, devices, err := first.MaterialSentSummary(ctx, "materials-a")
	if err != nil || counts["m"] != 1 || len(devices["m"]) != 1 {
		t.Fatalf("预约被统计成发布或同一设备重复计数: %v %v %v", counts, devices, err)
	}
}
