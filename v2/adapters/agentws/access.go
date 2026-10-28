package hub

import (
	"autogov1/v2/protocol/compat"
	"slices"
)

func (h *Hub) SupportsFeature(device, feature string) bool {
	h.mu.RLock()
	defer h.mu.RUnlock()
	d := h.devices[device]
	return d != nil && slices.Contains(d.Features, feature)
}

// Devices 返回当前在线设备摘要(只读快照)。
// 供 mcp 等外部包只读枚举设备用;不改动任何已有状态。
// Devices 返回某租户可见的在线设备(MCP 的 list_devices 等用)。
func (h *Hub) Devices(tenantID string) []proto.DeviceInfo { return h.snapshotFor(tenantID) }

func (h *Hub) IsOnline(deviceID string) bool {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return h.devices[deviceID] != nil
}

// deviceListForClient 同时过滤租户和设备组，首次快照与后续推送共用。
func (h *Hub) deviceListForClient(c *Client) []proto.DeviceInfo {
	out := []proto.DeviceInfo{}
	for _, device := range h.deviceListFor(c.tenantID) {
		if c.visibleTo(device.ID) {
			out = append(out, device)
		}
	}
	return out
}
