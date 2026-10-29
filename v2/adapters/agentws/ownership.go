package hub

import (
	"context"
	"time"
)

// authorizedOwner 不接受空的云端连接身份；未配置租户解析器仅用于隔离测试。
func (d *Device) authorizedOwner() bool {
	if d == nil {
		return false
	}
	if TenantResolver == nil {
		return true
	}
	return d.AuthTenant != "" && TenantResolver(d.ID) == d.AuthTenant
}

// RevokeDeviceAccess 先拆投屏再断设备连接，避免媒体通道脱离 WS 独立存活。
func (h *Hub) RevokeDeviceAccess(id string) {
	h.ownershipMu.Lock()
	defer h.ownershipMu.Unlock()
	h.mu.Lock()
	d := h.devices[id]
	delete(h.devices, id)
	h.mu.Unlock()
	if h.rtc != nil {
		h.rtc.RevokeDevice(id)
	}
	if d != nil {
		d.failWaiters()
		_ = d.conn.Close()
	}
}

// currentConnection 仅检查连接代次，适合媒体转发热路径；归属和凭据另由入口及巡检核对。
func (h *Hub) currentConnection(d *Device) bool {
	if d == nil {
		return false
	}
	h.mu.RLock()
	defer h.mu.RUnlock()
	return h.devices[d.ID] == d
}

// StartOwnershipWatch 处理其他实例修改归属的情况。周期检查不等于同步全局撤销。
func (h *Hub) StartOwnershipWatch(ctx context.Context) <-chan struct{} {
	done := make(chan struct{})
	go func() {
		defer close(done)
		ticker := time.NewTicker(time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
			}
			h.mu.RLock()
			list := make([]*Device, 0, len(h.devices))
			for _, d := range h.devices {
				list = append(list, d)
			}
			h.mu.RUnlock()
			for _, d := range list {
				if ctx.Err() != nil {
					return
				}
				valid := d.authorizedOwner()
				if valid && h.ValidateDevice != nil {
					checkCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
					valid = h.ValidateDevice(checkCtx, d)
					cancel()
				}
				if !valid {
					// 检查并移除精确的旧连接，不能误关已经注册的新连接。
					h.ownershipMu.Lock()
					h.mu.Lock()
					if h.devices[d.ID] != d {
						h.mu.Unlock()
						h.ownershipMu.Unlock()
						continue
					}
					delete(h.devices, d.ID)
					h.mu.Unlock()
					d.failWaiters()
					if h.rtc != nil {
						h.rtc.RevokeDevice(d.ID)
					}
					_ = d.conn.Close()
					h.ownershipMu.Unlock()
				}
			}
			if h.ValidateClient != nil {
				for _, c := range h.clientList() {
					if ctx.Err() != nil {
						return
					}
					checkCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
					valid := h.ValidateClient(checkCtx, c)
					cancel()
					if !valid {
						h.WebRTCCloseViewer(c)
						c.Close()
					}
				}
			}
			if h.rtc != nil {
				h.rtc.PruneUnauthorized()
			}
		}
	}()
	return done
}
