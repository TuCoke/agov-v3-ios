package app

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	store "autogov1/v2/adapters/persistence/sqlstore"
	perm "autogov1/v2/core/identity/access"
	"autogov1/v2/core/operation"
	"autogov1/v2/core/results"
)

func TestResultsHTTPAndToolUsePrivateDatabaseRecords(t *testing.T) {
	previousDB, previousOps := db, operations
	t.Cleanup(func() { db, operations = previousDB, previousOps })
	t.Setenv("AUTOGO_V2_TOKEN_KEY", strings.Repeat("23", 32))
	if err := store.InitSecretKey(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	var err error
	db, err = store.Open(filepath.Join(t.TempDir(), "results-api.db"))
	if err != nil {
		t.Fatal(err)
	}
	database := db
	t.Cleanup(func() { database.Close() })
	if err := db.InitRuns(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := db.InitOperations(context.Background()); err != nil {
		t.Fatal(err)
	}
	operations = operation.New(db, 4)
	if err := registerResultTools(); err != nil {
		t.Fatal(err)
	}
	alice := perm.Identity{TenantID: "a", UserID: "alice", Role: perm.RoleOperator}
	bob := perm.Identity{TenantID: "a", UserID: "bob", Role: perm.RoleOwner}
	other := alice
	other.TenantID = "b"
	viewer := alice
	viewer.Role = perm.RoleViewer
	call := func(handler http.HandlerFunc, method, path, key string, body any, actor perm.Identity) *httptest.ResponseRecorder {
		data, _ := json.Marshal(body)
		r := httptest.NewRequest(method, path, bytes.NewReader(data))
		r.Header.Set("Idempotency-Key", key)
		r = r.WithContext(context.WithValue(r.Context(), ctxTenant, actor))
		w := httptest.NewRecorder()
		handler(w, r)
		return w
	}
	w := call(handleResultCategories, "POST", "/api/result-categories", "", map[string]any{"name": "研究资料", "version": 0}, alice)
	var c results.Category
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &c) != nil {
		t.Fatal(w.Code, w.Body.String())
	}
	if w := call(handleResultCategories, "POST", "/api/result-categories", "", map[string]any{"name": "无权新增"}, viewer); w.Code != 403 {
		t.Fatal("只读角色可写", w.Code)
	}
	input := results.Create{CategoryID: c.ID, Title: "通用成果", Markdown: "## 今日发现\n实际资料", Data: json.RawMessage(`{"missingMetric":null}`)}
	w = call(handleResults, "POST", "/api/results", "request-key", input, alice)
	var report results.Report
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &report) != nil {
		t.Fatal(w.Code, w.Body.String())
	}
	for _, actor := range []perm.Identity{bob, other} {
		if w := call(handleResults, "GET", "/api/results?id="+report.ID, "", nil, actor); w.Code != 404 {
			t.Fatal("跨用户读取", w.Code, w.Body.String())
		}
	}
	if w := call(handleResults, "POST", "/api/results", "bad", map[string]any{"categoryId": c.ID, "title": "伪造归属", "tenantId": "b"}, alice); w.Code != 400 {
		t.Fatal("接受伪造租户", w.Code)
	}
	w = call(handleResults, "GET", "/api/results?id="+report.ID+"&format=markdown", "", nil, alice)
	if w.Code != 200 || !strings.Contains(w.Body.String(), "今日发现") || !strings.Contains(w.Header().Get("Content-Disposition"), ".md") {
		t.Fatal("导出失败", w.Code, w.Body.String())
	}
	// MCP 与 JS 共用这个工具注册表；不存在的分类必须明确失败，不能锁住后续正常保存。
	invoke := func(key, category string) operation.Result {
		raw, _ := json.Marshal(results.Create{CategoryID: category, Title: "工具成果"})
		r, err := operations.Execute(context.Background(), alice.OperationPrincipal(), operation.Request{Capability: "results.create", Target: operation.Target{Kind: "function", ID: "results.create"}, Input: raw, IdempotencyKey: key})
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	if r := invoke("missing", "missing"); r.Operation.State != operation.Failed {
		t.Fatal("参数失败被误判未知", r)
	}
	r := invoke("valid", c.ID)
	if r.Operation.State != operation.Succeeded {
		t.Fatal("正常工具调用被占用", r)
	}
	var output struct {
		ReportID string `json:"reportId"`
	}
	if json.Unmarshal(r.Output, &output) != nil || output.ReportID == "" {
		t.Fatal("工具未返回成果标识", r)
	}
	if w := call(handleResults, "GET", "/api/results?id="+output.ReportID, "", nil, alice); w.Code != 200 {
		t.Fatal("工具与页面未共享数据库", w.Code)
	}
}
