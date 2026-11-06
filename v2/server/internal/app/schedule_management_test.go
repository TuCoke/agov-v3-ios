package app

import (
	"encoding/json"
	"testing"

	"autogov1/v2/adapters/agentws"
	"autogov1/v2/core/identity/access"
	"autogov1/v2/core/operation"
	"autogov1/v2/core/scheduling"
)

// 管理员可管理本租户 Token 创建的任务，但不能借管理员身份跨租户或跨设备分组。
func TestScheduleManagementAcrossLoginIdentities(t *testing.T) {
	installScheduleTestCapabilities(t)
	previous := hub.DeviceScopeResolver
	t.Cleanup(func() { hub.DeviceScopeResolver = previous })
	hub.DeviceScopeResolver = func(string) (string, string) { return "tenant-a", "group-a" }
	schedule := scheduling.Definition{TenantID: "tenant-a", Principal: operation.Principal{TenantID: "tenant-a", CredentialID: "service-token"}, Request: operation.Request{Capability: "ai.task", Target: operation.Target{Kind: "function", ID: "phone"}, Input: json.RawMessage(`{"device":"phone"}`)}}
	cases := []struct {
		name    string
		actor   perm.Identity
		allowed bool
	}{
		{"同租户管理员登录", perm.Identity{TenantID: "tenant-a", UserID: "admin", Role: perm.RoleOwner, Scope: perm.ScopeAll}, true},
		{"同一创建Token", perm.Identity{TenantID: "tenant-a", CredentialID: "service-token", Role: perm.RoleOwner, Scope: perm.ScopeAll}, true},
		{"其他操作员", perm.Identity{TenantID: "tenant-a", UserID: "operator", Role: perm.RoleOperator, Scope: perm.ScopeAll}, false},
		{"只读成员", perm.Identity{TenantID: "tenant-a", UserID: "viewer", Role: perm.RoleViewer, Scope: perm.ScopeAll}, false},
		{"其他租户管理员", perm.Identity{TenantID: "tenant-b", UserID: "admin-b", Role: perm.RoleOwner, Scope: perm.ScopeAll}, false},
		{"管理员无设备分组权限", perm.Identity{TenantID: "tenant-a", UserID: "limited-admin", Role: perm.RoleOwner, Scope: perm.ScopeGroup, Groups: []string{"group-b"}}, false},
	}
	for _, item := range cases {
		t.Run(item.name, func(t *testing.T) {
			if got := canManageSchedule(item.actor, schedule); got != item.allowed {
				t.Fatalf("管理权限=%v，期望=%v", got, item.allowed)
			}
		})
	}
	admin := cases[0].actor
	if ownsSchedule(admin, schedule) {
		t.Fatal("管理权限不应篡改创建者身份")
	}
	if schedule.Principal.CredentialID != "service-token" {
		t.Fatal("执行凭据被修改")
	}
}
