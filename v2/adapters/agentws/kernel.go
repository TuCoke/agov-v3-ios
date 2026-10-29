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

// DeviceOnline 只回答"这台设备此刻是否连着",不要求连接代次。
//
// 升级引导必须用它:连接代次(SessionID)是 v2 才有的握手字段,v1 内核没有。
// 若把"有连接代次"当成升级的前提,旧内核就永远升不上来 ——
// 与"写入栅栏卡住升级命令"是同一类错误(用新版能力给升新版设门禁)。
func (h *Hub) DeviceOnline(tenant, device string) bool {
	h.mu.RLock()
	d := h.devices[device]
	h.mu.RUnlock()
	return d != nil && d.AuthTenant == tenant && h.CurrentDevice(d)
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
