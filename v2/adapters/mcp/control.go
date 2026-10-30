package mcp

import (
	"autogov1/v2/core/devices"
	"context"
	"crypto/rand"
	"errors"
	"strings"
	"time"

	"autogov1/v2/adapters/agentws"
	"autogov1/v2/core/identity/access"
	"github.com/mark3labs/mcp-go/mcp"
	mcpserver "github.com/mark3labs/mcp-go/server"
)

// RecordDeviceTool 只接收工具名称与阶段，不接收输入正文、截图或凭据。
var RecordDeviceTool func(context.Context, string, string, string) error

// controlMiddleware 使设备写工具与流程共用控制权，观察类工具仍可并发读取。
func controlMiddleware(h *hub.Hub) mcpserver.ToolHandlerMiddleware {
	return func(next mcpserver.ToolHandlerFunc) mcpserver.ToolHandlerFunc {
		return func(ctx context.Context, r mcp.CallToolRequest) (output *mcp.CallToolResult, handlerErr error) {
			device := r.GetString("device_id", "")
			need, known := perm.Tool[r.Params.Name]
			if device == "" || !known || need == perm.DeviceView || h.Controls == nil {
				return next(ctx, r)
			}
			var controlled context.Context
			var release func()
			var err error
			// ime_on / ime_off 是同一段会话的开关:本会话已经持有设备时,
			// 开头/收尾这一下不该再走"抢控制权 + 写隔离"的完整流程 ——
			// 否则任务一被中断,在途的 ime_on 就留下 unknown 隔离,
			// 之后所有写操作(含内核热更新)都会被挡在队列里。
			if (r.Params.Name == "ime_off" || r.Params.Name == "ime_on") && h.Controls.Owns(ctx, device) {
				controlled, release = devices.WithCleanup(ctx, device), func() {}
			} else {
				controlled, release, err = h.Controls.AcquireWithin(ctx, device, tenantFromCtx(ctx), "tool:"+rand.Text(), "tool", 5*time.Second)
			}
			if err != nil {
				if errors.Is(err, devices.ErrDeviceHeld) {
					return mcp.NewToolResultError(err.Error()), nil
				}
				return mcp.NewToolResultError("设备正在被其他控制会话使用"), nil
			}
			defer release()
			defer func() {
				if recover() != nil {
					_ = h.HoldDevice(controlled, device)
					output = mcp.NewToolResultError("execution_unknown: 设备工具执行异常，请核对现场")
					handlerErr = nil
				}
			}()
			if Authorize != nil {
				if ok, why := Authorize(controlled, r.Params.Name, device); !ok {
					return mcp.NewToolResultError(why), nil
				}
			}
			if RecordDeviceTool != nil {
				if err := RecordDeviceTool(controlled, r.Params.Name, device, "requested"); err != nil {
					return mcp.NewToolResultError("操作审计暂不可写入，未调用工具"), nil
				}
			}
			if err := controlled.Err(); err != nil {
				return nil, err
			}
			if Authorize != nil {
				if allowed, why := Authorize(controlled, r.Params.Name, device); !allowed {
					return mcp.NewToolResultError(why), nil
				}
			}
			result, callErr := next(controlled, r)
			if RecordDeviceTool != nil {
				phase := "returned"
				if callErr != nil || (result != nil && result.IsError) {
					phase = "failed"
				}
				if errors.Is(callErr, hub.ErrExecutionUnknown) {
					phase = "unknown"
				}
				if result != nil && result.IsError {
					for _, content := range result.Content {
						if text, ok := content.(mcp.TextContent); ok && strings.Contains(text.Text, "execution_unknown") {
							phase = "unknown"
						}
					}
				}
				if err := RecordDeviceTool(controlled, r.Params.Name, device, phase); err != nil {
					_ = h.HoldDevice(controlled, device)
					return mcp.NewToolResultError("execution_unknown: 工具结果审计未能保存，请核对后继续"), nil
				}
			}
			return result, callErr
		}
	}
}
