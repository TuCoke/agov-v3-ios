package jsrunner

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strconv"

	"autogov1/v2/capability"
	"autogov1/v2/core/execution"
	"autogov1/v2/core/execution/dispatch"
	perm "autogov1/v2/core/identity/access"
	"autogov1/v2/core/operation"
	"autogov1/v2/core/results"
	flows "autogov1/v2/core/workflow/engine"
)

// Host 是插件的一次性装配点；身份、队列、设备范围、工具治理仍由原系统提供。
type Host struct {
	Operations      *operation.Service
	Queue           *dispatch.Queue
	Identity        func(context.Context, operation.Principal) (perm.Identity, error)
	ResolveDevice   func(string) (string, string)
	Admission       func(context.Context, string) error
	Preflight       func(context.Context, string)
	Log             func(device, message string)
	ValidateResults func(context.Context, operation.Principal, *results.Destination) error
}

type Plugin struct {
	host    Host
	runner  *Runner
	catalog *Catalog
}
type SubmitInput struct {
	Results    *results.Destination `json:"results,omitempty"`
	Digest     string               `json:"digest"`
	TemplateID string               `json:"templateId"`
	Version    string               `json:"version"`
	DeviceIDs  []string             `json:"deviceIds"`
	Params     json.RawMessage      `json:"params"`
}
type deviceWork struct {
	TemplateID string          `json:"templateId"`
	Version    string          `json:"version"`
	Digest     string          `json:"digest"`
	Device     string          `json:"device"`
	Params     json.RawMessage `json:"params"`
}

// RegisterUnavailable 保证关闭插件或缺失 Node 后，旧的未开始任务可以明确失败并交接。
// 不注册提交能力，也不重放脚本，避免恢复扫描卡在缺失的处理器上。
func RegisterUnavailable(queue *dispatch.Queue) error {
	return queue.RegisterWork("script.device", "1", func(context.Context, operation.Principal, json.RawMessage, flows.Gate) (execution.Outcome, error) {
		return execution.Outcome{StopReason: "script_unavailable", SuccessBy: "none"}, operation.ErrNotExecuted
	})
}

const submitSchema = `{"type":"object","additionalProperties":false,"required":["templateId","version","digest","deviceIds","params"],"properties":{"digest":{"type":"string","pattern":"^[0-9a-f]{64}$"},"templateId":{"type":"string","minLength":1,"maxLength":64},"version":{"type":"string","minLength":1,"maxLength":32},"deviceIds":{"type":"array","minItems":1,"maxItems":100,"uniqueItems":true,"items":{"type":"string","minLength":1,"maxLength":128}},"params":{"type":"object"},"results":` + results.DestinationSchema + `}}`

// Register 只在启动时调用。新增业务模板不再修改核心、调度器或路由。
func Register(host Host, runner *Runner, catalog *Catalog) (*Plugin, error) {
	if host.Operations == nil || host.Queue == nil || host.Identity == nil || host.ResolveDevice == nil || host.Admission == nil || runner == nil || catalog == nil {
		return nil, fmt.Errorf("JS 插件装配缺少依赖")
	}
	p := &Plugin{host: host, runner: runner, catalog: catalog}
	validate, err := capability.Validator(json.RawMessage(submitSchema))
	if err != nil {
		return nil, err
	}
	if err := host.Queue.RegisterWork("script.device", "1", p.execute); err != nil {
		return nil, err
	}
	definition := capability.Definition{Name: "script.dispatch", Version: "1", Description: "执行平台只读 JS 模板，返回批次 ID；各设备串行排队，结果另查运行记录", TargetKind: "function", TargetID: "script.dispatch", Permission: string(perm.DeviceControl), TimeoutMS: 15000, DeviceInput: "deviceIds", DeviceInputArray: true, TaskSubmission: true, InputSchema: json.RawMessage(submitSchema)}
	err = host.Operations.Register(definition, func(raw json.RawMessage) error {
		if len(raw) > 64<<10 {
			return fmt.Errorf("模板提交参数超过 64KB")
		}
		if err := validate(raw); err != nil {
			return err
		}
		var input SubmitInput
		if err := json.Unmarshal(raw, &input); err != nil {
			return err
		}
		t, ok := catalog.Lookup(input.TemplateID, input.Version)
		if !ok || input.Digest != t.digest {
			return fmt.Errorf("模板版本或摘要已变化，请重新核对模板")
		}
		return t.Validate(input.Params)
	}, p.submit)
	if err != nil {
		return nil, err
	}
	return p, nil
}

func (p *Plugin) toolsAllowed(principal operation.Principal, t Template) bool {
	for _, required := range t.manifest.Tools {
		d, ok := p.host.Operations.Registry.GetFor(principal.TenantID, required.Capability)
		if !ok || d.Version != required.Version || !principal.Can(d.Permission) || d.TaskSubmission || d.Class == capability.ClassInput || d.Class == capability.ClassControl ||
			(d.DynamicTarget && d.TargetKind != "device" && !(d.TargetKind == "function" && d.DeviceInput != "" && !d.DeviceInputArray)) {
			return false
		}
	}
	return principal.Can(string(perm.ToolInvoke)) && principal.Can(string(perm.DeviceControl))
}

func (p *Plugin) List(principal operation.Principal) []Manifest {
	items := []Manifest{}
	for _, m := range p.catalog.List() {
		t, _ := p.catalog.Lookup(m.ID, m.Version)
		if p.toolsAllowed(principal, t) {
			items = append(items, m)
		}
	}
	return items
}

func (p *Plugin) authorize(ctx context.Context, principal operation.Principal, device string, t Template) (perm.Identity, error) {
	actor, err := p.host.Identity(ctx, principal)
	if err != nil || actor.TenantID == "" || actor.TenantID != principal.TenantID || !p.toolsAllowed(actor.OperationPrincipal(), t) || !p.toolsAllowed(principal, t) {
		return perm.Identity{}, operation.ErrDenied
	}
	tenant, group := p.host.ResolveDevice(device)
	if tenant != actor.TenantID || !actor.CanTouchDevice(tenant, group) {
		return perm.Identity{}, operation.ErrDenied
	}
	return actor, nil
}

func (p *Plugin) submit(ctx context.Context, principal operation.Principal, raw json.RawMessage) (json.RawMessage, error) {
	if _, nested := execution.RunFromContext(ctx); nested {
		return nil, operation.ErrNotExecuted
	}
	var input SubmitInput
	if json.Unmarshal(raw, &input) != nil {
		return nil, operation.ErrNotExecuted
	}
	if input.Results != nil && input.Results.Enabled {
		if p.host.ValidateResults == nil {
			return nil, operation.ErrNotExecuted
		}
		if err := p.host.ValidateResults(ctx, principal, input.Results); err != nil {
			return nil, fmt.Errorf("%w: 归档位置不可用", operation.ErrNotExecuted)
		}
	}
	t, ok := p.catalog.Lookup(input.TemplateID, input.Version)
	if !ok || input.Digest != t.digest {
		return nil, operation.ErrNotExecuted
	}
	record, ok := operation.RecordFromContext(ctx)
	if !ok {
		return nil, operation.ErrNotExecuted
	}
	jobs := make([]dispatch.WorkJob, 0, len(input.DeviceIDs))
	var actor perm.Identity
	for _, device := range input.DeviceIDs {
		var err error
		actor, err = p.authorize(ctx, principal, device, t)
		if err != nil {
			return nil, fmt.Errorf("%w: 无权使用模板或指定设备", operation.ErrNotExecuted)
		}
		if err := p.host.Admission(ctx, device); err != nil {
			return nil, fmt.Errorf("%w: 设备存在待核对结果", operation.ErrNotExecuted)
		}
		payload, _ := json.Marshal(deviceWork{TemplateID: input.TemplateID, Version: input.Version, Digest: t.digest, Device: device, Params: input.Params})
		snapshot, err := execution.NewSnapshot("script", t.Manifest(), json.RawMessage(input.Params), map[string]string{"templateDigest": t.digest, "templateVersion": input.Version})
		if err != nil {
			return nil, operation.ErrNotExecuted
		}
		if err := results.Attach(snapshot, principal, input.Results); err != nil {
			return nil, operation.ErrNotExecuted
		}
		jobs = append(jobs, dispatch.WorkJob{DeviceID: device, Title: t.manifest.Name, Steps: 1, Snapshot: snapshot, Recovery: &dispatch.RecoverableWork{Type: "script.device", Version: "1", Input: payload}})
	}
	digest := sha256.Sum256(raw)
	batch, err := p.host.Queue.SubmitWorkForKey(actor, p.host.ResolveDevice, t.manifest.Name, jobs, "script:"+record.ID, hex.EncodeToString(digest[:]))
	if err != nil {
		return nil, fmt.Errorf("%w: 模板任务预约失败: %v", operation.ErrNotExecuted, err)
	}
	return json.Marshal(map[string]any{"batchId": batch.ID, "accepted": len(jobs), "status": "queued"})
}

func (p *Plugin) execute(ctx context.Context, principal operation.Principal, raw json.RawMessage, gate flows.Gate) (execution.Outcome, error) {
	outcome := execution.Outcome{StopReason: "script_failed", SuccessBy: "none"}
	var work deviceWork
	if json.Unmarshal(raw, &work) != nil {
		return outcome, operation.ErrNotExecuted
	}
	t, ok := p.catalog.Lookup(work.TemplateID, work.Version)
	// 恢复只能用原版本及摘要；删除旧版本后明确失败，绝不换新代码重放。
	if !ok || work.Digest != t.digest {
		return outcome, fmt.Errorf("%w: 固定模板版本或摘要不可用", operation.ErrNotExecuted)
	}
	if _, err := p.authorize(ctx, principal, work.Device, t); err != nil {
		return outcome, err
	}
	run, ok := execution.RunFromContext(ctx)
	if !ok || run.TenantID != principal.TenantID {
		return outcome, operation.ErrDenied
	}
	if err := gate(0, 1); err != nil {
		return outcome, err
	}
	if p.host.Preflight != nil {
		p.host.Preflight(ctx, work.Device)
	}
	invoke := func(callCtx context.Context, call Call) (json.RawMessage, error) {
		if _, err := p.authorize(callCtx, principal, work.Device, t); err != nil {
			return nil, err
		}
		d, ok := p.host.Operations.Registry.GetFor(principal.TenantID, call.Capability)
		if !ok {
			return nil, operation.ErrDenied
		}
		var input map[string]json.RawMessage
		if json.Unmarshal(call.Input, &input) != nil || input == nil {
			return nil, operation.ErrInvalid
		}
		if d.DeviceInput != "" {
			if d.DeviceInputArray {
				return nil, operation.ErrDenied
			}
			if value, exists := input[d.DeviceInput]; exists {
				var device string
				if json.Unmarshal(value, &device) != nil || device != work.Device {
					return nil, operation.ErrDenied
				}
			}
			input[d.DeviceInput], _ = json.Marshal(work.Device)
		}
		body, _ := json.Marshal(input)
		target := operation.Target{Kind: d.TargetKind, ID: d.TargetID}
		if d.DynamicTarget {
			target.ID = work.Device
		}
		result, err := p.host.Operations.Execute(callCtx, principal, operation.Request{Capability: call.Capability, Target: target, Input: body, IdempotencyKey: "js:" + run.RunID + ":" + strconv.Itoa(call.Sequence)})
		if err != nil {
			if result.Operation.State == operation.Unknown || result.Operation.State == operation.Running {
				return nil, operation.ErrUncertain
			}
			return nil, err
		}
		if err := result.ExecutionError(); err != nil {
			return nil, err
		}
		return result.Output, nil
	}
	output, err := withInputMethodCleanup(ctx, t, invoke, func(managed Invoke) (json.RawMessage, error) {
		return p.runner.Run(ctx, t, RunInput{DeviceID: work.Device, Params: work.Params, Log: func(message string) {
			if p.host.Log != nil {
				p.host.Log(work.Device, "任务 "+run.RunID+": "+message)
			}
		}}, managed)
	})
	if err != nil {
		return outcome, err
	}
	return scriptOutcome(output, gate)
}

// scriptOutcome 保留固定模板明确上报的部分成果，同时保持任务失败语义。
// 这不是独立业务验证；模板不得凭返回资料把未完成任务标为成功。
func scriptOutcome(output json.RawMessage, gate flows.Gate) (execution.Outcome, error) {
	outcome := execution.Outcome{StopReason: "script_returned", SuccessBy: "none", Output: output}
	var report struct {
		Execution struct {
			State  string `json:"state"`
			Reason string `json:"reason"`
		} `json:"execution"`
	}
	if json.Unmarshal(output, &report) == nil && report.Execution.State == "failed" {
		outcome.StopReason = "script_partial_failed"
		outcome.SuccessBy = "script"
		return outcome, fmt.Errorf("%w: 脚本部分完成，具体原因见保留的成果报告", operation.ErrExecutionFailed)
	}
	return outcome, gate(1, 1)
}
