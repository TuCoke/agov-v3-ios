package app

// ai.task —— 「一句话 + 模型」型的定时任务能力。
//
// 【为什么要有它】在此之前，控制台里"让模型操作手机"只有一条路：控制台 WebSocket 的
// brain 消息。而定时任务是按「能力(capability)」执行的 —— 能力清单里没有 AI，
// 于是"每天 8 点让模型打开抖音搜番茄炒蛋"这种任务**根本创建不出来**。
//
// 这个能力把 brain.Manager 包成一个普通能力：
//   input  {prompt, model?, maxSteps?, timeoutSec?}
//   target device（操作哪台手机）
// 调度器、审计、幂等、重试全部沿用已有机制，不再另起一套。

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"autogov1/v2/adapters/integration"
	"autogov1/v2/capability"
	brain "autogov1/v2/core/ai"
	"autogov1/v2/core/devices"
	"autogov1/v2/core/execution"
	perm "autogov1/v2/core/identity/access"
	"autogov1/v2/core/operation"
)

const aiTaskInputSchema = `{
  "type": "object",
  "additionalProperties": false,
  "required": ["prompt", "device"],
  "properties": {
    "prompt":     {"type": "string", "maxLength": 8000, "description": "用一句话描述要做的事，例如：打开抖音搜索番茄炒蛋"},
    "device":     {"type": "string", "maxLength": 128, "description": "要操作哪台设备（设备 id）"},
    "model":      {"type": "string", "maxLength": 96, "description": "模型管理里的模型 id；留空用默认模型"},
    "maxSteps":   {"type": "integer", "minimum": 1, "maximum": 120, "description": "最多执行多少步（默认 40）"},
    "timeoutSec": {"type": "integer", "minimum": 30, "maximum": 280, "description": "整次任务超时秒数（默认 240，上限受能力 5 分钟约束）"}
  }
}`

// serviceTokenForTenant 取这个租户的一张可用卡密，给 AI 执行时调 MCP 用。
//
// brain 调 MCP 必须带 Bearer，而且这个 token 必须是**这个租户自己的**（否则跨租户）。
// 定时任务没有浏览器会话，所以从库里取一张未吊销、未过期的卡。
func serviceTokenForTenant(ctx context.Context, tenant string) (string, error) {
	list, err := db.ListTokens(ctx, tenant)
	if err != nil {
		return "", fmt.Errorf("读取卡密失败: %w", err)
	}
	now := time.Now().Unix()
	for _, item := range list {
		if item.Status != "active" {
			continue
		}
		if item.ExpiresAt > 0 && item.ExpiresAt < now {
			continue
		}
		plain, err := db.RevealToken(ctx, tenant, item.ID)
		if err != nil || plain == "" {
			continue
		}
		return plain, nil
	}
	return "", fmt.Errorf("该账号没有可用卡密；AI 执行需要一张有效卡密")
}

func registerAITaskOperation() error {
	def := capability.Definition{
		Name:        "ai.task",
		Version:     "1",
		Description: "用一句话让模型操作设备（看屏幕→决策→点击，多步执行）",
		// 【为什么是 function 而不是 device】
		//
		// 操作执行时会按 target 抢一把目标锁（tenant+kind+id），并持有到结束。
		// 如果这里声明成 device:xxx，模型随后下发的每条设备指令都要抢同一把锁，
		// 等 5 秒拿不到就记 canceled_before_start —— 整次 AI 执行全废（真机踩过）。
		// function:设备ID 让不同手机独立编排，且不与内部 device:设备ID 的命令锁冲突。
		// 旧调用 function:ai.task 继续接受；新批次必须按设备设置目标。
		TargetKind:    "function",
		TargetID:      "",
		DynamicTarget: true,
		DeviceInput:   "device",
		Permission:    string(perm.DeviceControl),
		ReadOnly:      false,
		Orchestrator:  true,
		TimeoutMS:     300000, // 上限 5 分钟（能力注册的硬上限）；模型执行实测一次 100 秒左右
		InputSchema:   json.RawMessage(aiTaskInputSchema),
	}
	validator, err := integration.Validator(def.InputSchema)
	if err != nil {
		return err
	}
	return operations.Register(def, validator, func(ctx context.Context, p operation.Principal, input json.RawMessage) (json.RawMessage, error) {
		record, ok := operation.RecordFromContext(ctx)
		if !ok {
			return nil, fmt.Errorf("%w: 缺少操作上下文", operation.ErrNotExecuted)
		}
		var req struct {
			Prompt     string `json:"prompt"`
			Device     string `json:"device"`
			Model      string `json:"model"`
			MaxSteps   int    `json:"maxSteps"`
			TimeoutSec int    `json:"timeoutSec"`
		}
		if err := json.Unmarshal(input, &req); err != nil {
			return nil, fmt.Errorf("%w: 参数不是合法 JSON", operation.ErrNotExecuted)
		}
		if strings.TrimSpace(req.Prompt) == "" {
			return nil, fmt.Errorf("%w: 缺少任务描述（prompt）", operation.ErrNotExecuted)
		}
		if strings.TrimSpace(req.Device) == "" {
			return nil, fmt.Errorf("%w: 缺少目标设备（device）", operation.ErrNotExecuted)
		}
		if record.Target.ID != "ai.task" && record.Target.ID != req.Device {
			return nil, fmt.Errorf("%w: AI 编排目标与输入设备不一致", operation.ErrNotExecuted)
		}
		// 目标锁在 ai.task 自己身上，所以设备级权限必须在这里显式校验：
		// 不能因为"能力是 function 类型"就跳过"这台设备是不是你的"。
		if err := authorizeDeviceTarget(ctx, p, capability.Definition{Name: "device.ai_execution", TargetKind: "device", DynamicTarget: true, Permission: string(perm.DeviceControl)},
			operation.Target{Kind: "device", ID: req.Device}); err != nil {
			return nil, fmt.Errorf("%w: %v", operation.ErrNotExecuted, err)
		}
		if rtr == nil || rtr.BrainManager() == nil {
			return nil, fmt.Errorf("%w: AI 执行器未就绪", operation.ErrNotExecuted)
		}
		cfg, err := brain.PickConfig(p.TenantID, req.Model)
		if err != nil {
			return nil, fmt.Errorf("%w: %v", operation.ErrNotExecuted, err)
		}
		token, err := serviceTokenForTenant(ctx, p.TenantID)
		if err != nil {
			return nil, fmt.Errorf("%w: %v", operation.ErrNotExecuted, err)
		}
		maxSteps := req.MaxSteps
		if maxSteps <= 0 {
			maxSteps = 40
		}
		device := req.Device
		done := make(chan brain.RunResult, 1)
		// 只取消本次子上下文，不按设备和创建时间猜测会话归属。
		timeoutSec := req.TimeoutSec
		if timeoutSec <= 0 {
			timeoutSec = 240
		}
		runCtx, cancelRun := context.WithTimeout(ctx, time.Duration(timeoutSec)*time.Second)
		defer cancelRun()
		logf := func(kind, msg string) {
			level := "info"
			switch kind {
			case "done", "resume":
				level = "ok"
			case "err", "pause":
				level = "warn"
			}
			h.Logf(device, level, "🧠[%s] %s", kind, msg)
		}
		start := time.Now()
		// 先摸清"本机装了哪些相关应用"，拼进任务描述。
		//
		// 模型是纯视觉的：看不见已安装列表，不告诉它就只能猜应用名
		// （真机猜过「小米笔记」「飞书」，而设备上实际是「笔记」）。这里只发**过滤后的几条**，
		// 不发全量 —— 一台机器 100+ 应用，全量既烧 token 又打散注意力。
		goal := req.Prompt
		if hint := appHintLine(runCtx, device, req.Prompt, 8); hint != "" {
			goal = req.Prompt + "\n\n（已知信息，无需再查）" + hint
			h.Logf(device, "info", "🧠 应用线索: %s", hint)
		}
		// 平台信息来自本次租户可见的在线设备注册，不能由模型或用户猜测。
		for _, target := range h.Snapshot(p.TenantID) {
			if target.ID == device && target.Platform == "ios" {
				goal = brain.WithDeviceContext(goal, target.Platform, target.OSVersion)
				break
			}
		}
		h.Logf(device, "info", "🧠 MCP 执行开始〔%s〕: %q", cfg.Label, req.Prompt)
		if err := rtr.BrainManager().StartContext(runCtx, device, goal, token, cfg,
			brain.RunOptions{Principal: p, MaxSteps: maxSteps}, logf,
			func(res brain.RunResult) { done <- res }); err != nil {
			return nil, fmt.Errorf("%w: %v", operation.ErrNotExecuted, err)
		}
		res, err := awaitAITaskResult(runCtx, done)
		if err != nil {
			return nil, err
		}
		out, _ := json.Marshal(map[string]any{
			"ok": res.OK(), "outcome": string(res.Outcome), "message": res.Message(),
			"summary": res.FinalMessage, "statusMessage": res.Human(),
			"steps": res.Steps, "elapsedMs": time.Since(start).Milliseconds(), "model": cfg.Label,
			"notes": res.Notes,
		})
		if err := aiTaskResultError(res); err != nil {
			h.Logf(device, "warn", "🧠 未达成目标: %s", res.Human())
			return out, err
		}
		h.Logf(device, "ok", "🧠 完成: %s（%d 步）", res.Human(), res.Steps)
		return out, nil
	})
}

// awaitAITaskResult 等待本次 AI 的清理完成通知，不能刚发停止信号就交接设备。
// 若执行器不能在清理期限内退出，结果保守为未知；不强制释放它持有的本地会话。
func awaitAITaskResult(ctx context.Context, done <-chan brain.RunResult) (brain.RunResult, error) {
	select {
	case res := <-done:
		return res, nil
	case <-ctx.Done():
	}
	timer := time.NewTimer(15 * time.Second)
	defer timer.Stop()
	select {
	case res := <-done:
		return res, nil
	case <-timer.C:
		return brain.RunResult{}, fmt.Errorf("%w: AI停止后尚未确认收尾完成", operation.ErrUncertain)
	}
}

// aiTaskResultError 保留真正未知的设备结果，不把业务失败伪装成“从未执行”。
func aiTaskResultError(res brain.RunResult) error {
	if errors.Is(res.Err, devices.ErrExecutionUnknown) || errors.Is(res.Err, operation.ErrUncertain) || errors.Is(res.Err, execution.ErrDispatchLeaseLost) || res.Outcome == brain.OutcomeCrashed {
		return fmt.Errorf("%w: %s", operation.ErrUncertain, res.Human())
	}
	if !res.OK() {
		return fmt.Errorf("%w: %s", operation.ErrExecutionFailed, res.Human())
	}
	return nil
}
