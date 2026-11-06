package app

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"autogov1/v2/adapters/agentws"
	"autogov1/v2/adapters/integration"
	"autogov1/v2/capability"
	"autogov1/v2/core/execution"
	"autogov1/v2/core/execution/dispatch"
	"autogov1/v2/core/identity/access"
	"autogov1/v2/core/operation"
	"autogov1/v2/core/results"
	"autogov1/v2/core/workflow/engine"
)

// automationDispatchInput 是多设备计划的固定快照。只允许 AI 和已注册设备动作，禁止递归派发。
type automationDispatchInput struct {
	Results           *results.Destination `json:"results,omitempty"`
	Name              string               `json:"name"`
	Capability        string               `json:"capability"`
	CapabilityVersion string               `json:"capabilityVersion"`
	DeviceIDs         []string             `json:"deviceIds"`
	Input             json.RawMessage      `json:"input"`
}

type automationDeviceWork struct {
	Device            string            `json:"device"`
	CapabilityVersion string            `json:"capabilityVersion"`
	Request           operation.Request `json:"request"`
}

// automationChildRequest 由服务端绑定单台设备，不接受调用方另传目标。
func automationChildRequest(ctx context.Context, actor perm.Identity, batch automationDispatchInput, device string) (operation.Request, error) {
	// 批次绑定的设备必须独立校验，不能只依赖能力参数位置的声明。
	if hub.DeviceScopeResolver == nil {
		return operation.Request{}, operation.ErrDenied
	}
	tenant, group := hub.DeviceScopeResolver(device)
	if tenant != actor.TenantID || !actor.CanTouchDevice(tenant, group) {
		return operation.Request{}, operation.ErrDenied
	}
	definition, ok := operations.Registry.GetFor(actor.TenantID, batch.Capability)
	if !ok || definition.Version != batch.CapabilityVersion || !actor.Can(perm.Point(definition.Permission)) ||
		(batch.Capability != "ai.task" && (!strings.HasPrefix(batch.Capability, "device.") || !definition.DynamicTarget || definition.TargetKind != "device")) {
		return operation.Request{}, fmt.Errorf("能力版本、权限或设备执行类型不可用")
	}
	var input map[string]json.RawMessage
	if json.Unmarshal(batch.Input, &input) != nil || input == nil {
		return operation.Request{}, fmt.Errorf("任务参数必须是对象")
	}
	if batch.Capability == "ai.task" {
		input["device"], _ = json.Marshal(device)
	}
	body, err := json.Marshal(input)
	if err != nil {
		return operation.Request{}, err
	}
	validate, err := integration.Validator(definition.InputSchema)
	if err != nil {
		return operation.Request{}, err
	}
	if err := validate(body); err != nil {
		return operation.Request{}, fmt.Errorf("任务参数无效: %w", err)
	}
	request := operation.Request{Capability: batch.Capability, Target: operation.Target{Kind: definition.TargetKind, ID: device}, Input: body}
	if !scheduleDevicesAllowed(actor, request) {
		return operation.Request{}, operation.ErrDenied
	}
	return request, nil
}

func registerAutomationDispatch() error {
	if err := dispatchQ.RegisterWork("automation.device", "1", func(ctx context.Context, principal operation.Principal, raw json.RawMessage, gate flows.Gate) (execution.Outcome, error) {
		outcome := execution.Outcome{StopReason: "execution_failed", SuccessBy: "none"}
		var work automationDeviceWork
		if json.Unmarshal(raw, &work) != nil || work.Device == "" {
			return outcome, operation.ErrNotExecuted
		}
		actor, err := currentPrincipal(ctx, principal)
		if err != nil || !actor.Can(perm.ToolInvoke) || !actor.Can(perm.DeviceControl) {
			return outcome, operation.ErrDenied
		}
		// 排队期间能力或权限可能改变，每台开始时按固定版本重新校验。
		request, err := automationChildRequest(ctx, actor, automationDispatchInput{Capability: work.Request.Capability, CapabilityVersion: work.CapabilityVersion, Input: work.Request.Input}, work.Device)
		if err != nil {
			return outcome, err
		}
		if err := gate(0, 1); err != nil {
			return outcome, err
		}
		run, ok := execution.RunFromContext(ctx)
		if !ok || run.TenantID != principal.TenantID {
			return outcome, operation.ErrDenied
		}
		// 同一设备子任务重取时沿用同一操作键，不重放已经发出的未知动作。
		request.IdempotencyKey = "automation:" + run.RunID
		if controlled, release, err := h.Controls.AcquireWithin(ctx, work.Device, principal.TenantID, "automation:preflight:"+run.RunID, "tool", 5*time.Second); err == nil {
			schedulePreflight(controlled, work.Device)
			release()
		} else {
			return outcome, fmt.Errorf("设备前置控制权不可用: %w", err)
		}
		result, err := operations.Execute(ctx, principal, request)
		// 保留 AI 的总结、记账和工具返回，供通用成果归档使用。
		outcome.Output = result.Output
		if len(outcome.Output) > 16<<10 {
			outcome.Output, _ = json.Marshal(map[string]any{"operationId": result.Operation.ID, "message": "返回内容超过任务摘要上限，请查看工具操作结果", "truncated": true})
		}
		if err != nil {
			return outcome, err
		}
		if err := result.ExecutionError(); err != nil {
			return outcome, err
		}
		outcome.StopReason = "finished"
		if request.Capability == "ai.task" {
			outcome.SuccessBy = "model"
		}
		// 工具回执不等于业务成功，沿用执行记录的待验证状态。
		return outcome, gate(1, 1)
	}); err != nil {
		return err
	}
	definition := capability.Definition{Name: "automation.dispatch", Version: "1", Description: "将同一 AI 任务或设备动作预约到多台设备，返回批次标识；业务结果需查看各设备执行记录", TargetKind: "function", TargetID: "automation.dispatch", Permission: string(perm.DeviceControl), TimeoutMS: 15000,
		DeviceInput: "deviceIds", DeviceInputArray: true, TaskSubmission: true,
		InputSchema: json.RawMessage(`{"type":"object","additionalProperties":false,"required":["name","capability","capabilityVersion","deviceIds","input"],"properties":{"name":{"type":"string","minLength":1,"maxLength":128},"capability":{"type":"string","minLength":1,"maxLength":96},"capabilityVersion":{"type":"string","minLength":1,"maxLength":32},"deviceIds":{"type":"array","minItems":1,"maxItems":100,"uniqueItems":true,"items":{"type":"string","minLength":1,"maxLength":128}},"input":{"type":"object"},"results":` + results.DestinationSchema + `}}`)}
	return integration.RegisterFunction(operations, definition, func(ctx context.Context, principal operation.Principal, raw json.RawMessage) (json.RawMessage, error) {
		if _, running := execution.RunFromContext(ctx); running {
			return nil, operation.ErrNotExecuted
		}
		var input automationDispatchInput
		if json.Unmarshal(raw, &input) != nil || len(raw) > 64<<10 {
			return nil, operation.ErrNotExecuted
		}
		actor, err := currentPrincipal(ctx, principal)
		if err != nil || !actor.Can(perm.ToolInvoke) || !actor.Can(perm.DeviceControl) {
			return nil, operation.ErrDenied
		}
		record, ok := operation.RecordFromContext(ctx)
		if !ok {
			return nil, operation.ErrNotExecuted
		}
		if err := validateResultDestination(ctx, principal, input.Results); err != nil {
			return nil, fmt.Errorf("%w: 归档位置不可用", operation.ErrNotExecuted)
		}
		jobs := make([]dispatch.WorkJob, 0, len(input.DeviceIDs))
		for _, device := range input.DeviceIDs {
			request, err := automationChildRequest(ctx, actor, input, device)
			if err != nil {
				return nil, fmt.Errorf("%w: %v", operation.ErrNotExecuted, err)
			}
			if err := db.CheckDeviceAdmission(ctx, device); err != nil {
				return nil, fmt.Errorf("%w: 设备存在待核对操作", operation.ErrNotExecuted)
			}
			payload, err := json.Marshal(automationDeviceWork{Device: device, CapabilityVersion: input.CapabilityVersion, Request: request})
			if err != nil {
				return nil, operation.ErrNotExecuted
			}
			snapshot, err := execution.NewSnapshot("automation", map[string]string{"capability": input.Capability, "version": input.CapabilityVersion}, json.RawMessage(request.Input), nil)
			if err != nil {
				return nil, operation.ErrNotExecuted
			}
			if err := results.Attach(snapshot, principal, input.Results); err != nil {
				return nil, operation.ErrNotExecuted
			}
			jobs = append(jobs, dispatch.WorkJob{DeviceID: device, Title: input.Name, Steps: 1, Snapshot: snapshot, Recovery: &dispatch.RecoverableWork{Type: "automation.device", Version: "1", Input: payload}})
		}
		digest := sha256.Sum256(raw)
		batch, err := dispatchQ.SubmitWorkForKey(actor, hub.DeviceScopeResolver, input.Name, jobs, "automation:"+record.ID, hex.EncodeToString(digest[:]))
		if err != nil {
			return nil, fmt.Errorf("%w: 多设备任务预约失败: %v", operation.ErrNotExecuted, err)
		}
		return json.Marshal(map[string]any{"batchId": batch.ID, "accepted": len(jobs), "status": "queued"})
	})
}
