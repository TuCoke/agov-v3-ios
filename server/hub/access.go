package hub

import "autogov1/server/proto"

// Devices 返回当前在线设备摘要(只读快照)。
// 供 mcp 等外部包只读枚举设备用;不改动任何已有状态。
func (h *Hub) Devices() []proto.DeviceInfo { return h.snapshot() }
