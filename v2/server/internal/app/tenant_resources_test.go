package app

import (
	"autogov1/v2/server/internal/campaign"
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"autogov1/v2/adapters/persistence/sqlstore"
	"autogov1/v2/core/artifact/materials"
	"autogov1/v2/core/identity/access"
	"autogov1/v2/core/workflow/engine"
)

func TestTenantResourcesAndPlanIsolation(t *testing.T) {
	database, err := store.Open(filepath.Join(t.TempDir(), "resources.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()
	flows.UseTenantStores(func(tenant string) flows.Store { return flowStoreAdapter{db: database, tenant: tenant} })
	t.Cleanup(func() { flows.UseTenantStores(nil) })
	materials.SetDir(t.TempDir())
	fa, _ := flows.ForTenant("a")
	fb, _ := flows.ForTenant("b")
	ma, _ := materials.ForTenant("a")
	mb, _ := materials.ForTenant("b")
	f := &flows.Flow{Name: "私有流程", Owner: "b", Platform: "test", Intent: "test", Steps: []flows.Step{{Do: "等", Sec: 0.01}}}
	if err := fa.Save(f); err != nil {
		t.Fatal(err)
	}
	if _, err := fb.Get(f.Name); err == nil {
		t.Fatal("跨租户读取流程")
	}
	if got, err := fa.Get(f.Name); err != nil || got.Owner != "a" {
		t.Fatal("伪造流程归属未被覆盖", err)
	}
	if err := fb.Delete(f.Name); err != nil {
		t.Fatal(err)
	}
	if _, err := fa.Get(f.Name); err != nil {
		t.Fatal("跨租户删除流程", err)
	}
	// 历史全局流程不自动授权给所有租户。
	if err := database.SaveFlow(context.Background(), "", "旧私有流程", "", "", `{"名称":"旧私有流程"}`, "verified", "human", "", ""); err != nil {
		t.Fatal(err)
	}
	if _, err := fa.Get("旧私有流程"); err == nil {
		t.Fatal("历史全局用户流程泄露")
	}
	if _, err := fb.Get("小红书发文字"); err != nil {
		t.Fatal("公共内置模板不可用", err)
	}
	m, err := ma.Save(&materials.Material{Title: "私有素材", Owner: "b", Platforms: []string{"test"}})
	if err != nil || m.Owner != "a" {
		t.Fatal("素材归属错误", err)
	}
	if _, err := mb.Get(m.ID); err == nil {
		t.Fatal("跨租户读取素材")
	}
	if err := mb.Delete(m.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := ma.Get(m.ID); err != nil {
		t.Fatal("跨租户删除素材", err)
	}
	if err := ma.AddPublication(materials.Publication{MaterialID: m.ID, DeviceID: "phone", Status: "done"}); err != nil {
		t.Fatal(err)
	}
	counts, _, err := mb.SentCount()
	if err != nil || len(counts) != 0 {
		t.Fatal("发布记录跨租户泄露", err)
	}
	req := campaign.Request{Flow: f.Name, MaterialIDs: []string{m.ID}, DeviceIDs: []string{"phone"}}
	if _, err := campaign.BuildPlanFor("a", req, "https://example.org", ""); err != nil {
		t.Fatal("本租户计划构建失败", err)
	}
	if _, err := campaign.BuildPlanFor("b", req, "https://example.org", ""); err == nil {
		t.Fatal("计划跨租户使用资源")
	}
	if _, err := materials.ForTenant(""); err == nil {
		t.Fatal("空租户未拒绝")
	}
}

func TestTenantImageHTTPIsolation(t *testing.T) {
	materials.SetDir(t.TempDir())
	lib, _ := materials.ForTenant("a")
	url, err := lib.SaveImage("a.png", []byte("private-image"))
	if err != nil {
		t.Fatal(err)
	}
	call := func(tenant, path string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(http.MethodGet, path, nil)
		actor := perm.Identity{TenantID: tenant, Role: perm.RoleViewer, Scope: perm.ScopeAll}
		r = r.WithContext(context.WithValue(r.Context(), ctxTenant, actor))
		w := httptest.NewRecorder()
		handleMaterialImage(w, r)
		return w
	}
	if w := call("a", url); w.Code != 200 || w.Body.String() != "private-image" {
		t.Fatal("本租户图片读取失败", w.Code)
	}
	if w := call("b", url); w.Code != 404 {
		t.Fatal("跨租户图片读取未拒绝", w.Code)
	}
	for _, path := range []string{"/materials/img/", "/materials/img/../items/a.json", "/materials/img/x:y"} {
		if w := call("a", path); w.Code != 404 {
			t.Fatal("非法图片路径未拒绝", path, w.Code)
		}
	}
	// 用户提交的 owner 字段不能将数据写入其他租户目录。
	body, _ := json.Marshal(materials.Material{Title: "测试", Owner: "b", Platforms: []string{"xhs"}})
	r := httptest.NewRequest(http.MethodPost, "/api/materials", bytes.NewReader(body))
	r = r.WithContext(context.WithValue(r.Context(), ctxTenant, perm.Identity{TenantID: "a", Role: perm.RoleOwner}))
	w := httptest.NewRecorder()
	handleMaterials(w, r)
	if w.Code != 200 {
		t.Fatal("素材保存失败", w.Body.String())
	}
	var saved materials.Material
	if err := json.Unmarshal(w.Body.Bytes(), &saved); err != nil || saved.Owner != "a" {
		t.Fatal("接口采信伪造租户", err)
	}
}
