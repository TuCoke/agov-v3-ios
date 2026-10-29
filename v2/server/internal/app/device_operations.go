package app

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"autogov1/v2/adapters/agentws"
	"autogov1/v2/adapters/integration"
	"autogov1/v2/capability"
	"autogov1/v2/capability/definitions"
	"autogov1/v2/core/audit"
	"autogov1/v2/core/identity/access"
	"autogov1/v2/core/operation"
	"autogov1/v2/protocol"
	"autogov1/v2/protocol/compat"
)

func authorizeDeviceTarget(ctx context.Context, p operation.Principal, d capability.Definition, target operation.Target) error {
	if err := authorizeScheduleExecution(ctx); err != nil {
		return err
	}
	if !d.DynamicTarget {
		return nil
	}
	actor, err := currentPrincipal(ctx, p)
	if err != nil || hub.DeviceScopeResolver == nil || target.Kind != "device" || !actor.Can(perm.Point(d.Permission)) {
		return operation.ErrDenied
	}
	tenant, group := hub.DeviceScopeResolver(target.ID)
	if tenant != actor.TenantID || !actor.CanTouchDevice(tenant, group) {
		return operation.ErrDenied
	}
	return nil
}

// deviceCommandClass 决定一条设备命令走哪条执行通道。
//
// 这里是"命令 → 通道"的唯一判定处,权限点只回答"谁能做",不回答"怎么做"。
// 两者混在一起就会出现"触摸帧被当成业务动作":帧要的是低延迟直发,
// 动作要的是独占、幂等、审计 —— 用同一套机制处理,抬起帧必然被挤掉。
func deviceCommandClass(command string, point perm.Point) capability.Class {
	switch command {
	case "touch":
		// 按下/移动/抬起是同一个手势的三段,不是三个动作。
		return capability.ClassInput
	}
	if point == perm.DeviceView {
		return capability.ClassObservation
	}
	return capability.ClassAction
}

// registerDeviceOperations 把设备写命令登记为能力，目标设备由受授权的 Target 指定。
func registerDeviceOperations() error {
	operations.AuthorizeTarget = authorizeDeviceTarget
	operations.AcquireExecution = func(ctx context.Context, p operation.Principal, d capability.Definition, target operation.Target) (context.Context, func(), error) {
		if target.Kind != "device" {
			return ctx, func() {}, nil
		}
		if err := authorizeDeviceTarget(ctx, p, d, target); err != nil {
			return nil, nil, err
		}
		owner := "operation:" + rand.Text()
		if record, ok := operation.RecordFromContext(ctx); ok {
			owner = "operation:" + record.ID
		}
		return h.Controls.AcquireWithin(operation.WithPrincipal(ctx, p), target.ID, p.TenantID, owner, "tool", 5*time.Second)
	}
	operations.OnUncertain = func(ctx context.Context, record operation.Record) {
		if record.Target.Kind == "device" {
			_ = h.HoldDevice(operation.WithRecord(ctx, record), record.Target.ID)
		}
	}
	for command, permission := range perm.DeviceCommand {
		if permission == perm.DeviceView {
			continue
		}
		name, point := command, permission
		definition := definitions.Device(name, string(point))
		definition.Class = deviceCommandClass(name, point)
		validator, err := integration.Validator(definition.InputSchema)
		if err != nil {
			return err
		}
		if err := operations.Register(definition, validator, func(ctx context.Context, p operation.Principal, input json.RawMessage) (out json.RawMessage, outErr error) {
			defer func() {
				if outErr != nil {
				}
			}()
			record, ok := operation.RecordFromContext(ctx)
			if !ok {
				return nil, operation.ErrNotExecuted
			}
			var cmd proto.Cmd
			decoder := json.NewDecoder(bytes.NewReader(input))
			decoder.DisallowUnknownFields()
			if decoder.Decode(&cmd) != nil || cmd.ID != "" || cmd.Type != "" || cmd.Fence != 0 || (cmd.Cmd != "" && cmd.Cmd != name) {
				return nil, fmt.Errorf("%w: 命令参数无效", operation.ErrNotExecuted)
			}
			cmd.Cmd = name
			if name == "shell" && (cmd.Value < 1 || cmd.Value > 120 || len(cmd.Text) > 1<<20) {
				return nil, operation.ErrNotExecuted
			}
			if err := authorizeDeviceTarget(ctx, p, definition, record.Target); err != nil {
				return nil, fmt.Errorf("%w: %v", operation.ErrNotExecuted, err)
			}
			controlled, release, err := h.Controls.AcquireWithin(operation.WithPrincipal(ctx, p), record.Target.ID, p.TenantID, "operation:"+record.ID, "tool", 5*time.Second)
			if err != nil {
				return nil, fmt.Errorf("%w: 设备控制权不可用", operation.ErrNotExecuted)
			}
			defer release()
			if err := authorizeDeviceTarget(controlled, p, definition, record.Target); err != nil {
				return nil, operation.ErrNotExecuted
			}
			if err := appendInteraction(controlled, deviceOperationEvent(name, record.Target.ID, "requested")); err != nil {
				return nil, operation.ErrNotExecuted
			}
			if err := authorizeDeviceTarget(controlled, p, definition, record.Target); err != nil {
				return nil, operation.ErrNotExecuted
			}
			reply, err := h.QueryContext(controlled, record.Target.ID, &cmd, 150*time.Second)
			if err == nil && !reply.OK {
				if reply.State == "rejected" || reply.State == "canceled" {
					err = operation.ErrNotExecuted
				} else {
					err = hub.ErrExecutionUnknown
					_ = h.HoldDevice(controlled, record.Target.ID)
				}
			}
			phase := "returned"
			if err != nil {
				phase = "failed"
			}
			if errors.Is(err, hub.ErrExecutionUnknown) {
				phase = "unknown"
			}
			if auditErr := appendInteraction(controlled, deviceOperationEvent(name, record.Target.ID, phase)); auditErr != nil {
				_ = h.HoldDevice(controlled, record.Target.ID)
				return nil, hub.ErrExecutionUnknown
			}
			if err != nil {
				if !errors.Is(err, hub.ErrExecutionUnknown) {
					return nil, fmt.Errorf("%w: 设备命令未下发", operation.ErrNotExecuted)
				}
				return nil, err
			}
			return json.Marshal(reply)
		}); err != nil {
			return err
		}
	}
	h.ExecuteDeviceCommand = func(ctx context.Context, device string, cmd *proto.Cmd, timeout time.Duration) (hub.OpReply, error) {
		if cmd == nil {
			return hub.OpReply{}, operation.ErrInvalid
		}
		point, known := perm.DeviceCommand[cmd.Cmd]
		if !known {
			return hub.OpReply{}, operation.ErrDenied
		}
		if point == perm.DeviceView {
			return h.QueryContext(ctx, device, cmd, timeout)
		}
		if protocol.RequiresActionAcknowledgment(cmd.Cmd) && !h.SupportsFeature(device, protocol.ActionAcknowledgmentV1) {
			return hub.OpReply{}, hub.ErrAcknowledgmentUnsupported
		}
		actor := auditIdentity(ctx)
		principal, ok := operation.PrincipalFromContext(ctx)
		if !ok {
			principal = operationPrincipal(identityOf(ctx))
		}
		if principal.TenantID == "" || (actor.TenantID != "" && actor.TenantID != principal.TenantID) {
			return hub.OpReply{}, operation.ErrDenied
		}
		request := *cmd
		request.ID = ""
		request.Type = ""
		input, err := json.Marshal(request)
		if err != nil {
			return hub.OpReply{}, err
		}
		callCtx, cancel := context.WithTimeout(ctx, timeout)
		defer cancel()
		result, err := operations.Execute(callCtx, principal, operation.Request{Capability: "device." + cmd.Cmd, Target: operation.Target{Kind: "device", ID: device}, Input: input, IdempotencyKey: "dc" + rand.Text()})
		if result.Operation.State == operation.Unknown {
			_ = h.HoldDevice(operation.WithRecord(ctx, result.Operation), device)
			return hub.OpReply{}, hub.ErrExecutionUnknown
		}
		if err != nil {
			return hub.OpReply{}, err
		}
		if result.Operation.State != operation.Succeeded {
			// 原来只返回"设备命令未执行",把 target_busy / canceled_before_start /
			// authorization_revoked 这些真实原因全丢了,排查只能靠猜。
			return hub.OpReply{}, fmt.Errorf("设备命令未执行(%s)", result.Operation.ErrorCode)
		}
		var reply hub.OpReply
		if json.Unmarshal(result.Output, &reply) != nil {
			_ = h.HoldDevice(ctx, device)
			return hub.OpReply{}, hub.ErrExecutionUnknown
		}
		return reply, nil
	}
	return nil
}

func deviceOperationEvent(command, device, phase string) audit.Event {
	return audit.Event{Source: "operation", Action: "device." + command, TargetKind: "device", TargetID: device, Phase: phase}
}