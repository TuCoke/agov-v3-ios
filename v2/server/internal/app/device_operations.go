package app

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"log"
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

// observationCapability 判断一个只读命令要不要登记成"观察类能力"。
//
// 【为什么需要这份名单】
// 只读命令原先只从 MCP 工具走，不登记成能力。于是平台内置的固定脚本
// （business/scripts/templates/*）和工作流步骤"看不见东西"：
// 想截图、想看当前是哪个 App、想读设备信息，都没有能力可调 ——
// 内置模板 device-check 声明要用 device.device_info，因为查不到该能力，
// 直接被权限过滤掉，界面上永远看不到它。
//
// 【为什么只挑一部分】
// 其余只读命令是内部链路用的，暴露成能力只会增加误用面：
//   · video_* / webrtc_*：投屏信令，必须由媒体网关按会话顺序驱动；
//   · ui_wait：流程内部的等待原语，单独调用没有意义；
//   · snap：screenshot 的别名，两个能力做同一件事会让调用方无从选择；
//   · pixel / color_count / cmp_color：视觉底层，判断屏幕内容用 ocr 更稳。
//
// 名单是白名单而不是黑名单：新增只读命令默认不暴露，需要时显式加进来。
func observationCapability(command string) bool {
	switch command {
	case "input_info":
		return true
	case "screenshot", "ui_dump", "observe", "ocr", "yolo",
		"current_app", "device_info", "app_list", "app_info",
		"notifications", "proc_info", "cpu_usage", "kernel_info",
		"file_list", "file_info", "file_read", "view_file",
		"kv_get", "kv_list", "get_clipboard", "get_ime_list":
		return true
	}
	return false
}

func authorizeDeviceTarget(ctx context.Context, p operation.Principal, d capability.Definition, target operation.Target) error {
	if err := authorizeScheduleExecution(ctx); err != nil {
		return err
	}
	// AI 编排使用 function 目标避免嵌套设备锁；设备绑定和范围在其执行器中校验。
	if d.Name == "ai.task" && target.Kind == "function" {
		return nil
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
		// AI 是编排能力，不与内部设备命令争抢操作目标锁。
		// 设备独占由根任务/AI 桥接器持有的会话及数据库租约保证，内部工具继承会话。
		if d.Name == "ai.task" {
			return ctx, func() {}, nil
		}
		owner := "operation:" + rand.Text()
		if record, ok := operation.RecordFromContext(ctx); ok {
			owner = "operation:" + record.ID
		}
		return h.Controls.AcquireWithin(operation.WithPrincipal(ctx, p), target.ID, p.TenantID, owner, "tool", 5*time.Second)
	}
	// 【哪些命令"结果未知"不该锁设备】
	//
	// 隔离（hold）的意义是：命令可能有副作用、而结果不确定时，禁止后续写入，
	// 避免同一个副作用被执行两次。但有一类命令的"副作用"是【可观测且自纠正】的：
	// watch（盯图，最多点一下；下一轮重新看屏幕就知道现场）、findtap / find_text
	// （只找或点一下文字）、截图/OCR/控件树（根本没有副作用）。
	//
	// 对它们上隔离是纯亏：一次客户端中断或设备重连就把整台设备锁死，连下一次
	// watch 都发不出去。真机踩过：抢福袋控制台每点一次"停止"就锁一次设备，
	// 日志刷"设备有未核对的执行结果，已阻止自动执行"。
	// 白名单只有一份：selfCorrectingCommand（见 device_holds.go）。
	// 两条锁设备路径（命令级写预约 + 操作服务）必须用同一套规则，
	// 否则会出现"这条路径放过、那条路径仍然锁"的怪现象（刚才就踩了一次）。
	operations.OnUncertain = func(ctx context.Context, record operation.Record) {
		if record.Target.Kind != "device" {
			return
		}
		// AI 任务失败不锁设备：它没有直接下发设备命令，锁了只会让下一次任务连不上。
		if record.Capability == "ai.task" {
			return
		}
		if selfCorrectingCommand(record.Capability) {
			log.Printf("[隔离] %s 的 %s 结果未知，属于可自纠正命令，不锁设备",
				record.Target.ID, record.Capability)
			return
		}
		_ = h.HoldDevice(operation.WithRecord(ctx, record), record.Target.ID)
	}
	for command, permission := range perm.DeviceCommand {
		if permission == perm.DeviceView && !observationCapability(command) {
			// 观察类命令默认不登记成能力：它们只从 MCP 工具走。
			// 但平台内置 JS 模板/工作流需要"先看一眼"，见 observationCapability 的说明。
			continue
		}
		name, point := command, permission
		definition := definitions.Device(name, string(point))
		definition.Class = deviceCommandClass(name, point)
		// 只读查询失败不代表设备发生了未知写操作，不能占住后续动作目标。
		definition.ReadOnly = point == perm.DeviceView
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
			// 【shell 的参数校验必须给出原因】
			//
			// 这里原来是一行：
			//     if name == "shell" && (cmd.Value < 1 || cmd.Value > 120 || len(cmd.Text) > 1<<20) {
			//         return nil, operation.ErrNotExecuted
			//     }
			// 直接返回裸 ErrNotExecuted → 上层只能记 errorCode=execution_failed，
			// 调用方看到的是"执行失败"，完全不知道为什么（真机案例：传了 script 却要 text、
			// 没传 value=超时秒数，结果定时任务每次都在 120 毫秒内失败，日志一片空白）。
			//
			// 同时把两个容易踩的点做兼容：
			//   · script 是"脚本"的自然叫法，但 proto.Cmd 里脚本在 text 字段；
			//   · value 是超时秒数，绝大多数调用方不该关心，缺省给 30 秒。
			if name == "shell" {
				if cmd.Text == "" && cmd.Script != "" {
					cmd.Text = cmd.Script
				}
				if cmd.Text == "" {
					return nil, fmt.Errorf("%w: shell 缺少要执行的脚本（字段 text，也可用 script）", operation.ErrNotExecuted)
				}
				if cmd.Value == 0 {
					cmd.Value = 30
				}
				if cmd.Value < 1 || cmd.Value > 120 {
					return nil, fmt.Errorf("%w: shell 的超时必须是 1~120 秒，收到 %d", operation.ErrNotExecuted, cmd.Value)
				}
				if len(cmd.Text) > 1<<20 {
					return nil, fmt.Errorf("%w: shell 脚本超过 1MB（收到 %d 字节）", operation.ErrNotExecuted, len(cmd.Text))
				}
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
				// 【设备明确回了失败 = 确定失败,不是"结果未知"】。
				// agent 的正常回执 state 一律是 "returned"(失败也用它),只有拒绝类
				// 才带 rejected/canceled。原来把"returned + ok=false"也归成未知并隔离
				// 设备,后果是:任何一条失败命令(例如开 IME 失败)都会把设备锁死,
				// 后续所有写操作被拒 —— 现象是"点了没反应",原因却记成"结果未知"。
				// 只有回执自己声明未知/未完成时才算未知。
				switch reply.State {
				case "unknown", "running", "queued":
					err = hub.ErrExecutionUnknown
					_ = h.HoldDevice(controlled, record.Target.ID)
				default:
					if reply.Msg == "" {
						reply.Msg = "设备回报失败"
					}
					// 设备给的失败原因要让人看见:Operation 记录只存状态码,
					// 具体原因(例如"开 IME 会话失败: 未安装 ADBKeyboard")
					// 不推出来就等于又丢一次。
					h.Logf(record.Target.ID, "warn", "操作失败: %s", reply.Msg)
					err = fmt.Errorf("%w: %s", operation.ErrNotExecuted, reply.Msg)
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
					// 没下发成功也要说原因:这条分支以前完全静默,失败只留一个
					// execution_failed,连"是设备没声明能力还是连接掉了"都看不出。
					h.Logf(record.Target.ID, "warn", "命令未下发: %v", err)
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
