package app

import (
	"context"
	"encoding/json"
	"testing"

	"autogov1/v2/adapters/agentws"
	"autogov1/v2/capability"
	"autogov1/v2/core/identity/access"
	"autogov1/v2/core/operation"
)

// 批次的输入设备由服务端逐台绑定，不能沿用第一台设备或接受递归派发。
func TestAutomationChildBindingAndVersion(t *testing.T) {
	previousService, previousResolver := operations, hub.DeviceScopeResolver
	t.Cleanup(func() { operations, hub.DeviceScopeResolver = previousService, previousResolver })
	operations = &operation.Service{}
	definition := capability.Definition{Name: "ai.task", Version: "1", TargetKind: "function", DynamicTarget: true, Permission: string(perm.DeviceControl), TimeoutMS: 300000, InputSchema: json.RawMessage(aiTaskInputSchema)}
	if err := operations.Registry.Register(definition); err != nil {
		t.Fatal(err)
	}
	hub.DeviceScopeResolver = func(device string) (string, string) {
		if device == "phone-a" || device == "phone-b" {
			return "tenant-a", "group-a"
		}
		return "tenant-b", "group-a"
	}
	actor := perm.Identity{TenantID: "tenant-a", Role: perm.RoleOperator, Scope: perm.ScopeAll}
	batch := automationDispatchInput{Capability: "ai.task", CapabilityVersion: "1", Input: json.RawMessage(`{"prompt":"查询天气","device":"phone-a"}`)}
	request, err := automationChildRequest(context.Background(), actor, batch, "phone-b")
	if err != nil {
		t.Fatal(err)
	}
	var input map[string]any
	if err := json.Unmarshal(request.Input, &input); err != nil {
		t.Fatal(err)
	}
	if request.Target.Kind != "function" || request.Target.ID != "phone-b" || input["device"] != "phone-b" {
		t.Fatal("第二台设备未绑定独立编排目标和输入", request.Target)
	}
	if _, err := automationChildRequest(context.Background(), actor, batch, "foreign-phone"); err == nil {
		t.Fatal("接受了跨租户设备")
	}
	batch.CapabilityVersion = "2"
	if _, err := automationChildRequest(context.Background(), actor, batch, "phone-b"); err == nil {
		t.Fatal("接受了不同版本的能力")
	}
	batch.Capability = "automation.dispatch"
	if _, err := automationChildRequest(context.Background(), actor, batch, "phone-b"); err == nil {
		t.Fatal("接受了递归批次")
	}
}
