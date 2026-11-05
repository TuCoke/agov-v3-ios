package app

import (
	"encoding/json"
	"testing"

	"autogov1/v2/adapters/agentws"
	"autogov1/v2/core/identity/access"
	"autogov1/v2/core/operation"
)

// 验证 function 类型任务中的设备不会绕过租户和分组隔离。
func TestScheduleDeviceScopeForAIAndWorkflow(t *testing.T) {
	previous := hub.DeviceScopeResolver
	t.Cleanup(func() { hub.DeviceScopeResolver = previous })
	hub.DeviceScopeResolver = func(device string) (string, string) {
		switch device {
		case "allowed":
			return "tenant-a", "group-a"
		case "other-group":
			return "tenant-a", "group-b"
		case "other-tenant":
			return "tenant-b", "group-a"
		default:
			return "", ""
		}
	}
	actor := perm.Identity{TenantID: "tenant-a", Scope: perm.ScopeGroup, Groups: []string{"group-a"}}
	cases := []struct {
		name, capability, input string
		allowed                 bool
	}{
		{"AI本组设备", "ai.task", `{"device":"allowed"}`, true},
		{"AI跨组设备", "ai.task", `{"device":"other-group"}`, false},
		{"AI跨租户设备", "ai.task", `{"device":"other-tenant"}`, false},
		{"AI缺少设备", "ai.task", `{}`, false},
		{"工作流本组设备", "workflow.dispatch", `{"deviceIds":["allowed"]}`, true},
		{"工作流混合越权", "workflow.dispatch", `{"deviceIds":["allowed","other-tenant"]}`, false},
		{"工作流空设备", "workflow.dispatch", `{"deviceIds":[]}`, false},
		{"设备批次本组", "automation.dispatch", `{"deviceIds":["allowed"]}`, true},
		{"设备批次跨组", "automation.dispatch", `{"deviceIds":["allowed","other-group"]}`, false},
		{"输入损坏", "workflow.dispatch", `{`, false},
	}
	for _, item := range cases {
		t.Run(item.name, func(t *testing.T) {
			request := operation.Request{Capability: item.capability, Target: operation.Target{Kind: "function", ID: item.capability}, Input: json.RawMessage(item.input)}
			if got := scheduleDevicesAllowed(actor, request); got != item.allowed {
				t.Fatalf("设备范围判断=%v，期望=%v", got, item.allowed)
			}
		})
	}
}
