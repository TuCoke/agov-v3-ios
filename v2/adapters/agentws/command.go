package hub

import (
	"autogov1/v2/core/devices"
	"autogov1/v2/protocol/compat"
	"context"
	"time"
)

// CommandContext 优先经过云端 Operation；未装配的嵌入程序仍使用驱动原语。
func (h *Hub) CommandContext(ctx context.Context, device string, cmd *proto.Cmd, timeout time.Duration) (OpReply, error) {
	if cmd != nil && cmd.Cmd == "ime_off" && devices.IsCleanup(ctx, device) {
		return h.QueryContext(ctx, device, cmd, timeout)
	}
	if h.ExecuteDeviceCommand != nil {
		return h.ExecuteDeviceCommand(ctx, device, cmd, timeout)
	}
	return h.QueryContext(ctx, device, cmd, timeout)
}
