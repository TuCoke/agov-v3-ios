package hub

import "autogov1/server/proto"

// Devices 返回当前在线设备摘要(只读快照)。
// 供 mcp 等外部包只读枚举设备用;不改动任何已有状态。
// Devices 返回某租户可见的在线设备(MCP 的 list_devices 等用)。
func (h *Hub) Devices(tenantID string) []proto.DeviceInfo { return h.snapshotFor(tenantID) }
