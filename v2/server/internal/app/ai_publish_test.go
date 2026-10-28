package app

import (
	"autogov1/v2/server/internal/campaign"
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"autogov1/v2/adapters/persistence/sqlstore"
	"autogov1/v2/core/artifact/materials"
	"autogov1/v2/core/execution/dispatch"
	"autogov1/v2/core/identity/access"
	"autogov1/v2/core/workflow/engine"
)

func TestAIPublishPreviewDoesNotRequireModelOrStartExecution(t *testing.T) {
	database, err := store.Open(filepath.Join(t.TempDir(), "preview.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()
	flows.UseTenantStores(func(tenant string) flows.Store { return flowStoreAdapter{db: database, tenant: tenant} })
	t.Cleanup(func() { flows.UseTenantStores(nil) })
	materials.SetDir(t.TempDir())
	lib, _ := materials.ForTenant("a")
	mat, err := lib.Save(&materials.Material{Title: "素材", Platforms: []string{"xhs"}})
	if err != nil {
		t.Fatal(err)
	}
	previous := dispatchQ
	q := dispatch.NewQueue(nil)
	dispatchQ = q
	t.Cleanup(func() { dispatchQ = previous })
	req := campaign.Request{MaterialIDs: []string{mat.ID}, DeviceIDs: []string{"phone"}, Intent: "learn-preview-only", Preview: true}
	call := func(tenant string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(http.MethodPost, "/api/dispatch", nil)
		r = r.WithContext(context.WithValue(r.Context(), ctxTenant, perm.Identity{TenantID: tenant, Role: perm.RoleOwner, Scope: perm.ScopeAll}))
		w := httptest.NewRecorder()
		handleAIPublish(w, r, req)
		return w
	}
	if response := call("a"); response.Code != 200 {
		t.Fatalf("预览访问了模型或执行器: %d %s", response.Code, response.Body.String())
	}
	if len(q.Batches()) != 0 {
		t.Fatal("预览创建了运行")
	}
	if response := call("b"); response.Code != 404 {
		t.Fatal("预览跨租户素材", response.Code)
	}
}
