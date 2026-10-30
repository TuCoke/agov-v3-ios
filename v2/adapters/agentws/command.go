package hub

import (
	"autogov1/v2/core/devices"
	"autogov1/v2/protocol/compat"
	"context"
	"time"
)

// CommandContext 优先经过云端 Operation；未装配的嵌入程序仍使用驱动原语。
func (h *Hub) CommandContext(ctx context.Context, device string, cmd *proto.Cmd, timeout time.Duration) (OpReply, error) {
	// ime_on / ime_off 都属于【会话级输入法开关】(幂等、可核对)，见 query.go 的说明。
	// 以前只放行 ime_off，导致会话开头这条 ime_on 在收尾被取消时留下 unknown 隔离，
	// 之后所有写操作 —— 包括内核热更新 —— 都会被挡。
	if cmd != nil && (cmd.Cmd == "ime_off" || cmd.Cmd == "ime_on") && devices.IsCleanup(ctx, device) {
		return h.QueryContext(ctx, device, cmd, timeout)
	}
	if h.ExecuteDeviceCommand != nil {
		return h.ExecuteDeviceCommand(ctx, device, cmd, timeout)
	}
	return h.QueryContext(ctx, device, cmd, timeout)
}
