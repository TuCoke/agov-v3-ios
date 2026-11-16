package app

import (
	"autogov1/v2/protocol"
	"context"
	"crypto/rand"
	"fmt"
	"time"

	"autogov1/v2/adapters/mcp"
	"autogov1/v2/core/ai"
	"autogov1/v2/core/devices"
	"autogov1/v2/core/execution"
	"autogov1/v2/core/operation"
	"autogov1/v2/core/workflow/engine"
)

// installLocalAIBridge 使内部 AI 在整趟运行内持有设备控制权，并与外部 MCP 共享执行策略。
func installLocalAIBridge() {
	mcp.DeviceVisionAsk = func(ctx context.Context, device, sys, user string) (string, error) {
		if flows.AuthorizeRun == nil {
			return "", operation.ErrDenied
		}
		if err := flows.AuthorizeRun(ctx, device); err != nil {
			return "", err
		}
		principal, ok := operation.PrincipalFromContext(ctx)
		if !ok {
			return "", operation.ErrDenied
		}
		if !h.DeviceInferenceReady(device) {
			return "", fmt.Errorf("设备未支持安全的手机模型通道，请升级内核并使用 WSS")
		}
		controlled, release, err := h.Controls.AcquireWithin(ctx, device, principal.TenantID, "vision:"+rand.Text(), "ai", 5*time.Second)
		if err != nil {
			return "", err
		}
		defer release()
		if mcp.ResolveVisionContext == nil {
			return "", fmt.Errorf("租户模型配置未装配")
		}
		base, key, model, ok := mcp.ResolveVisionContext(controlled)
		if !ok {
			return "", fmt.Errorf("当前身份没有可用模型")
		}
		client := &deviceModelClient{base: controlled, device: device, cfg: brain.Config{BaseURL: base, APIKey: key, Model: model}}
		reply, err := client.Chat(controlled, []brain.Msg{{Role: "system", Content: sys}, {Role: "user", Content: user}}, nil, brain.ChatOpts{MaxTokens: 2000, Temperature: 0})
		if err != nil {
			return "", err
		}
		text, _ := reply.Content.(string)
		return text, nil
	}
	invoker := mcp.NewLocalInvoker(h, "agent")
	brain.LocalBridgeFactory = func(ctx context.Context, device string) (context.Context, brain.ToolBridge, func(), error) {
		principal, ok := operation.PrincipalFromContext(ctx)
		if !ok {
			return ctx, nil, nil, operation.ErrDenied
		}
		if flows.AuthorizeRun == nil {
			return ctx, nil, nil, operation.ErrDenied
		}
		if err := flows.AuthorizeRun(ctx, device); err != nil {
			return ctx, nil, nil, err
		}
		if run, ok := execution.RunFromContext(ctx); ok && run.TenantID == principal.TenantID {
			ctx = devices.WithSessionRun(ctx, run.TenantID, run.RunID)
		}
		controlled, release, err := h.Controls.AcquireWithin(ctx, device, principal.TenantID, "ai:"+rand.Text(), "ai", 5*time.Second)
		if err != nil {
			return ctx, nil, nil, err
		}
		actor, err := currentPrincipal(controlled, principal)
		if err != nil {
			release()
			return ctx, nil, nil, err
		}
		controlled = context.WithValue(controlled, ctxTenant, actor)
		if !h.DeviceInferenceReady(device) {
			release()
			return ctx, nil, nil, fmt.Errorf("设备未支持安全的手机直连模型，请升级内核并使用 WSS 接入；不会回退服务端传图")
		}
		// 先持有本次控制会话，再准备屏幕，避免排队期间提前唤醒或抢占其他任务。
		for _, target := range h.Snapshot(principal.TenantID) {
			if target.ID == device && target.Platform == "ios" {
				h.Logf(device, "info", "🧠 任务准备：唤醒屏幕、检查解锁并返回首页")
				reply, prepErr := h.QueryContext(controlled, device, &protocol.Cmd{Cmd: "prepare_task"}, 15*time.Second)
				if prepErr != nil || !reply.OK {
					release()
					if prepErr != nil {
						return ctx, nil, nil, fmt.Errorf("任务屏幕准备失败: %w", prepErr)
					}
					return ctx, nil, nil, fmt.Errorf("任务屏幕准备失败: %s", reply.Msg)
				}
				h.Logf(device, "ok", "🧠 任务准备完成：设备已解锁并回到首页")
				break
			}
		}
		return controlled, &deviceModelBridge{ToolBridge: brain.NewTextOnlyLocalBridge(controlled, invoker), base: controlled, device: device}, release, nil
	}
}
