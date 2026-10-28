package app

import (
	"context"
	"encoding/json"
	"errors"
	"path/filepath"
	"testing"

	"autogov1/v2/adapters/agentws"
	"autogov1/v2/adapters/integration"
	mcpgateway "autogov1/v2/adapters/mcp"
	"autogov1/v2/adapters/persistence/sqlstore"
	"autogov1/v2/capability"
	"autogov1/v2/core/identity/access"
	"autogov1/v2/core/operation"
	"autogov1/v2/core/workflow/engine"
)

func TestBackgroundAndWebSocketIdentitiesReflectRevocation(t *testing.T) {
	previousDB, previousService, previousFlow, previousGuard := db, operations, flows.InvokeTool, flows.AuthorizeRun
	previousCall, previousList, previousGet := mcpgateway.IntegrationCall, mcpgateway.IntegrationList, mcpgateway.IntegrationGet
	previousResolver := hub.DeviceScopeResolver
	t.Cleanup(func() {
		db, operations, flows.InvokeTool, flows.AuthorizeRun = previousDB, previousService, previousFlow, previousGuard
		mcpgateway.IntegrationCall, mcpgateway.IntegrationList, mcpgateway.IntegrationGet = previousCall, previousList, previousGet
		hub.DeviceScopeResolver = previousResolver
	})
	t.Setenv("AUTOGO_V2_RUN_RECOVERY", "")
	t.Setenv("AUTOGO_V2_INTEGRATIONS_FILE", "")
	var err error
	db, err = store.Open(filepath.Join(t.TempDir(), "identity.db"))
	if err != nil {
		t.Fatal(err)
	}
	database := db
	defer database.Close()
	ctx := context.Background()
	if err := db.SeedRoles(ctx); err != nil {
		t.Fatal(err)
	}
	user, err := db.CreateUser(ctx, "member", "test-password")
	if err != nil {
		t.Fatal(err)
	}
	actor, err := db.IdentityByID(ctx, user.ID)
	if err != nil {
		t.Fatal(err)
	}
	sid, err := db.CreateSession(ctx, user.ID)
	if err != nil {
		t.Fatal(err)
	}
	client := hub.NewClient(nil, actor, sid)
	defer client.Close()
	if fresh, ok := freshClientIdentity(ctx, client); !ok || !client.SameIdentity(fresh) {
		t.Fatal("初始会话身份异常")
	}
	if err := initOperations(); err != nil {
		t.Fatal(err)
	}
	d := capability.Definition{Name: "test.identity", Version: "1", TenantID: user.TenantID, TargetKind: "function", TargetID: "business", Permission: "tool:invoke", TimeoutMS: 1000, InputSchema: json.RawMessage(`{"type":"object"}`)}
	if err := integration.RegisterFunction(operations, d, func(context.Context, operation.Principal, json.RawMessage) (json.RawMessage, error) {
		return json.RawMessage(`{}`), nil
	}); err != nil {
		t.Fatal(err)
	}
	principal := actor.OperationPrincipal()
	req := operation.Request{Capability: d.Name, Target: operation.Target{Kind: d.TargetKind, ID: d.TargetID}, Input: json.RawMessage(`{}`), IdempotencyKey: "first"}
	if result, err := operations.Execute(ctx, principal, req); err != nil || result.Operation.State != operation.Succeeded {
		t.Fatal("初始授权调用失败", result, err)
	}
	if err := db.AssignRole(ctx, user.ID, perm.RoleViewer); err != nil {
		t.Fatal(err)
	}
	if fresh, ok := freshClientIdentity(ctx, client); !ok || client.SameIdentity(fresh) {
		t.Fatal("旧WebSocket快照未识别角色变更")
	}
	req.IdempotencyKey = "after-revoke"
	if _, err := operations.Execute(ctx, principal, req); !errors.Is(err, operation.ErrDenied) {
		t.Fatal("后台保存的旧权限仍可执行工具", err)
	}
	if err := db.AssignRole(ctx, user.ID, perm.RoleOwner); err != nil {
		t.Fatal(err)
	}
	if err := db.SetScope(ctx, user.ID, perm.ScopeGroup, []string{"allowed"}); err != nil {
		t.Fatal(err)
	}
	group := "other"
	hub.DeviceScopeResolver = func(string) (string, string) { return user.TenantID, group }
	flowCtx := operation.WithPrincipal(ctx, principal)
	if err := flows.AuthorizeRun(flowCtx, "phone"); err == nil {
		t.Fatal("后台流程继续使用旧的全部设备范围")
	}
	group = "allowed"
	if err := flows.AuthorizeRun(flowCtx, "phone"); err != nil {
		t.Fatal("当前授权范围不可用", err)
	}
	if err := db.DeleteSession(ctx, sid); err != nil {
		t.Fatal(err)
	}
	if _, ok := freshClientIdentity(ctx, client); ok {
		t.Fatal("删除的登录会话仍被长连接识别为有效")
	}
	if err := db.RemoveMember(ctx, user.TenantID, user.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := currentPrincipal(ctx, principal); !errors.Is(err, operation.ErrDenied) {
		t.Fatal("停用用户仍可执行后台任务", err)
	}
}
