package app

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"autogov1/v2/adapters/agentws"
	"autogov1/v2/adapters/persistence/sqlstore"
	"autogov1/v2/core/execution"
	"autogov1/v2/core/identity/access"
)

func TestRunHistoryAuthorization(t *testing.T) {
	previousDB, previousResolver := db, hub.DeviceScopeResolver
	t.Cleanup(func() { db, hub.DeviceScopeResolver = previousDB, previousResolver })
	var err error
	db, err = store.Open(filepath.Join(t.TempDir(), "history.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	ctx := context.Background()
	if err := db.InitRuns(ctx); err != nil {
		t.Fatal(err)
	}
	for _, run := range []execution.Run{
		{ID: "allowed", TenantID: "a", BatchID: "batch1", DeviceID: "phone1", Steps: 1},
		{ID: "other-group", TenantID: "a", BatchID: "batch2", DeviceID: "phone2", Steps: 1},
		{ID: "transferred", TenantID: "a", BatchID: "batch3", DeviceID: "phone3", Steps: 1},
		{ID: "other-tenant", TenantID: "b", BatchID: "batch4", DeviceID: "phone4", Steps: 1},
	} {
		if _, _, err := db.CreateBatch(ctx, []execution.Run{run}, run.BatchID, strings.Repeat("a", 64)); err != nil {
			t.Fatal(err)
		}
	}
	hub.DeviceScopeResolver = func(id string) (string, string) {
		switch id {
		case "phone1":
			return "a", "g1"
		case "phone2":
			return "a", "g2"
		default:
			return "b", "g1"
		}
	}
	actor := perm.Identity{TenantID: "a", Role: perm.RoleViewer, Scope: perm.ScopeGroup, Groups: []string{"g1"}}
	request := func(url string, actor perm.Identity) *httptest.ResponseRecorder {
		r := httptest.NewRequest(http.MethodGet, url, nil)
		r = r.WithContext(context.WithValue(r.Context(), ctxTenant, actor))
		w := httptest.NewRecorder()
		handleRuns(w, r)
		return w
	}
	w := request("/api/runs", actor)
	var runs []execution.Run
	if err := json.Unmarshal(w.Body.Bytes(), &runs); err != nil || w.Code != 200 || len(runs) != 1 || runs[0].ID != "allowed" {
		t.Fatalf("历史列表越权或缺失: %s %v", w.Body.String(), err)
	}
	if strings.Contains(w.Body.String(), "tenantId") {
		t.Fatal("响应暴露内部租户字段")
	}
	for _, id := range []string{"other-group", "transferred", "other-tenant", "missing"} {
		for _, suffix := range []string{"", "&events=1"} {
			if got := request("/api/runs?id="+id+suffix, actor); got.Code != 404 {
				t.Fatalf("越权查询未拒绝: %s %s", id, suffix)
			}
		}
	}
	w = request("/api/runs?id=allowed&events=1", actor)
	var events []execution.Event
	if err := json.Unmarshal(w.Body.Bytes(), &events); err != nil || w.Code != 200 || len(events) != 1 || events[0].Sequence != 1 {
		t.Fatalf("合法事件查询失败: %s %v", w.Body.String(), err)
	}
	// 设备转租不会把旧运行记录交给新租户。
	actor.TenantID = "b"
	if got := request("/api/runs?id=transferred", actor); got.Code != 404 {
		t.Fatal("设备转租泄露历史")
	}
	hub.DeviceScopeResolver = nil
	actor.TenantID = "a"
	if got := request("/api/runs?id=allowed", actor); got.Code != 404 {
		t.Fatal("缺少解析器时未拒绝")
	}
}
