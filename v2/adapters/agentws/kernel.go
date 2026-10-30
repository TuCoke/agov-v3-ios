package hub

import (
	"autogov1/v2/protocol"
	"time"
)

// KernelConnection 返回认证后当前连接声明的内核身份，不暴露跨租户在线设备。
func (h *Hub) KernelConnection(tenant, device string) (string, protocol.KernelIdentity, time.Time, bool) {
	h.mu.RLock()
	d := h.devices[device]
	h.mu.RUnlock()
	if d == nil || d.AuthTenant != tenant || !h.CurrentDevice(d) || d.Kernel == nil {
		return "", protocol.KernelIdentity{}, time.Time{}, false
	}
	return d.SessionID, *d.Kernel, d.ConnectedAt, true
}

func (h *Hub) DeviceSession(tenant, device string) (string, bool) {
	h.mu.RLock()
	d := h.devices[device]
	h.mu.RUnlock()
	if d == nil || d.AuthTenant != tenant || !h.CurrentDevice(d) || d.SessionID == "" {
		return "", false
	}
	return d.SessionID, true
}
