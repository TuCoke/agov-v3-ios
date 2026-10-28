package app

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"sync/atomic"
	"testing"

	"autogov1/v2/adapters/integration"
	mcpgateway "autogov1/v2/adapters/mcp"
	"autogov1/v2/adapters/persistence/sqlstore"
	"autogov1/v2/capability"
	"autogov1/v2/core/identity/access"
	"autogov1/v2/core/operation"
	"autogov1/v2/core/workflow/engine"
)

func TestOperationHTTPAuthorizationAndReconciliation(t *testing.T) {
	previousDB, previousService, previousFlow := db, operations, flows.InvokeTool
	previousGuard := flows.AuthorizeRun
	previousCall, previousList, previousGet := mcpgateway.IntegrationCall, mcpgateway.IntegrationList, mcpgateway.IntegrationGet
	t.Cleanup(func() {
		db, operations, flows.InvokeTool = previousDB, previousService, previousFlow
		flows.AuthorizeRun = previousGuard
		mcpgateway.IntegrationCall, mcpgateway.IntegrationList, mcpgateway.IntegrationGet = previousCall, previousList, previousGet
	})
	t.Setenv("AUTOGO_V2_RUN_RECOVERY", "")
	t.Setenv("AUTOGO_V2_INTEGRATIONS_FILE", "")
	var err error
	db, err = store.Open(filepath.Join(t.TempDir(), "api.db"))
	if err != nil {
		t.Fatal(err)
	}
	database := db
	t.Cleanup(func() { database.Close() })
	if err := initOperations(); err != nil {
		t.Fatal(err)
	}
	// 本测试聚焦接口权限与核对状态机；数据库中的身份撤权另有真实账号测试。
	operations.Authorize = nil
	var calls atomic.Int32
	d := capability.Definition{Name: "test.action", Version: "1", TenantID: "a", TargetKind: "function", TargetID: "business", Permission: "tool:invoke", TimeoutMS: 1000, InputSchema: json.RawMessage(`{"type":"object","additionalProperties":false}`)}
	if err := integration.RegisterFunction(operations, d, func(context.Context, operation.Principal, json.RawMessage) (json.RawMessage, error) {
		calls.Add(1)
		return nil, errors.New("外部结果未知")
	}); err != nil {
		t.Fatal(err)
	}
	actor := perm.Identity{TenantID: "a", UserID: "user", Role: perm.RoleOperator}
	call := func(handler http.HandlerFunc, method, path string, body any, id perm.Identity) *httptest.ResponseRecorder {
		data, _ := json.Marshal(body)
		r := httptest.NewRequest(method, path, bytes.NewReader(data))
		r = r.WithContext(context.WithValue(r.Context(), ctxTenant, id))
		w := httptest.NewRecorder()
		handler(w, r)
		return w
	}
	req := operation.Request{Capability: d.Name, Target: operation.Target{Kind: d.TargetKind, ID: d.TargetID}, Input: json.RawMessage(`{}`), IdempotencyKey: "key"}
	w := call(handleOperations, "POST", "/api/operations", req, actor)
	var result operation.Result
	if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil || w.Code != 200 || result.Operation.State != operation.Unknown {
		t.Fatal("工具结果语义错误", w.Code, w.Body.String(), err)
	}
	w = call(handleOperations, "POST", "/api/operations", req, actor)
	if w.Code != 200 || calls.Load() != 1 {
		t.Fatal("HTTP重试重复执行", w.Body.String())
	}
	viewer := actor
	viewer.Role = perm.RoleViewer
	if w := call(handleOperations, "POST", "/api/operations", req, viewer); w.Code != 403 {
		t.Fatal("只读角色可调用工具")
	}
	other := actor
	other.TenantID = "b"
	if w := call(handleOperations, "GET", "/api/operations?id="+result.Operation.ID, nil, other); w.Code != 404 {
		t.Fatal("跨租户读取操作")
	}
	forged := map[string]any{"capability": d.Name, "target": req.Target, "input": map[string]any{}, "tenantId": "b"}
	if w := call(handleOperations, "POST", "/api/operations", forged, actor); w.Code != 400 {
		t.Fatal("请求采信租户字段")
	}
	reconcile := map[string]any{"id": result.Operation.ID, "version": result.Operation.Version, "state": "failed", "note": "已在业务系统确认未生效"}
	if w := call(handleOperationReconcile, "POST", "/api/operations/reconcile", reconcile, actor); w.Code != 403 {
		t.Fatal("操作员可以解除不确定控制权")
	}
	admin := actor
	admin.Role = perm.RoleOwner
	admin.UserID = "admin"
	if w := call(handleOperationReconcile, "POST", "/api/operations/reconcile", reconcile, admin); w.Code != 200 {
		t.Fatal("管理员核对失败", w.Body.String())
	}
	if w := call(handleOperationReconcile, "POST", "/api/operations/reconcile", reconcile, admin); w.Code != 409 {
		t.Fatal("重复核对覆盖新版本")
	}
	req.IdempotencyKey = "new-key"
	if w := call(handleOperations, "POST", "/api/operations", req, actor); w.Code != 200 || calls.Load() != 2 {
		t.Fatal("核对后未释放目标", w.Body.String())
	}
}
