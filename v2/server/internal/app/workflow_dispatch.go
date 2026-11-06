package app

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"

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

// registerWorkflowDispatch 供定时任务或 API 按固定版本预约整条流程，不把预约成功当成执行成功。
func registerWorkflowDispatch() error {
	definition := capability.Definition{Name: "workflow.dispatch", Version: "1", DeviceInput: "deviceIds", DeviceInputArray: true, TaskSubmission: true, Description: "按固定版本预约流程，返回批次标识；需另查运行状态", TargetKind: "function", TargetID: "workflow.dispatch", Permission: string(perm.FlowRun), TimeoutMS: 15000, InputSchema: json.RawMessage(`{"type":"object","additionalProperties":false,"required":["flow","revision","deviceIds"],"properties":{"flow":{"type":"string","minLength":1,"maxLength":128},"revision":{"type":"string","minLength":1,"maxLength":64},"deviceIds":{"type":"array","minItems":1,"maxItems":100,"uniqueItems":true,"items":{"type":"string","minLength":1,"maxLength":128}},"params":{"type":"object","additionalProperties":{"type":"string"}},"results":` + results.DestinationSchema + `}}`)}
	return integration.RegisterFunction(operations, definition, func(ctx context.Context, p operation.Principal, input json.RawMessage) (json.RawMessage, error) {
		// 当前还没有子流程的持久调用深度契约，禁止在运行内部递归派发无限子任务。
		if _, running := execution.RunFromContext(ctx); running {
			return nil, operation.ErrNotExecuted
		}
		var request struct {
			Flow     string               `json:"flow"`
			Revision string               `json:"revision"`
			Devices  []string             `json:"deviceIds"`
			Params   map[string]string    `json:"params"`
			Results  *results.Destination `json:"results,omitempty"`
		}
		if json.Unmarshal(input, &request) != nil {
			return nil, operation.ErrNotExecuted
		}
		actor, err := currentPrincipal(ctx, p)
		if err != nil || !actor.Can(perm.FlowRun) || !actor.Can(perm.DeviceControl) || hub.DeviceScopeResolver == nil {
			return nil, operation.ErrNotExecuted
		}
		for _, device := range request.Devices {
			tenant, group := hub.DeviceScopeResolver(device)
			if tenant != actor.TenantID || !actor.CanTouchDevice(tenant, group) {
				return nil, operation.ErrNotExecuted
			}
			if err := db.CheckDeviceAdmission(ctx, device); err != nil {
				return nil, operation.ErrNotExecuted
			}
		}
		library, err := flows.ForTenant(actor.TenantID)
		if err != nil {
			return nil, operation.ErrNotExecuted
		}
		flow, err := library.Get(request.Flow)
		if err != nil || flow.Revision != request.Revision || flow.Status == "draft" {
			return nil, fmt.Errorf("%w: 流程版本已变化或尚未验证", operation.ErrNotExecuted)
		}
		record, ok := operation.RecordFromContext(ctx)
		if !ok {
			return nil, operation.ErrNotExecuted
		}
		jobs := make([]dispatch.Job, 0, len(request.Devices))
		if err := validateResultDestination(ctx, p, request.Results); err != nil {
			return nil, fmt.Errorf("%w: 归档位置不可用", operation.ErrNotExecuted)
		}
		for _, device := range request.Devices {
			snapshot, err := execution.NewSnapshot("workflow", flow, request.Params, map[string]string{"flowRevision": flow.Revision})
			if err != nil {
				return nil, operation.ErrNotExecuted
			}
			if err := results.Attach(snapshot, p, request.Results); err != nil {
				return nil, operation.ErrNotExecuted
			}
			jobs = append(jobs, dispatch.Job{Snapshot: snapshot, Revision: flow.Revision, DeviceID: device, Title: flow.Name, Steps: flow.Steps, Params: request.Params})
		}
		digest := sha256.Sum256(input)
		batch, err := dispatchQ.SubmitForKey(actor, hub.DeviceScopeResolver, flow.Name, jobs, "workflow:"+record.ID, hex.EncodeToString(digest[:]))
		if err != nil {
			return nil, fmt.Errorf("%w: 流程预约未完成", operation.ErrNotExecuted)
		}
		return json.Marshal(map[string]any{"batchId": batch.ID, "accepted": len(jobs), "status": "queued"})
	})
}
