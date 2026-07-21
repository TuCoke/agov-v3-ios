package hub

import "time"

// UpdateDeviceStatus 更新心跳字段(电量/前台应用/最近可见时刻)。
func (h *Hub) UpdateDeviceStatus(id string, battery int, fgApp string) {
	h.mu.Lock()
	if d, ok := h.devices[id]; ok {
		d.LastSeen = time.Now()
		if battery > 0 {
			d.Battery = battery
		}
		if fgApp != "" {
			d.FgApp = fgApp
		}
	}
	h.mu.Unlock()
}

// StartReaper 后台巡检:超过 ttl 没心跳的设备判离线,关闭连接并移除。
func (h *Hub) StartReaper(ttl, interval time.Duration) {
	go func() {
		t := time.NewTicker(interval)
		defer t.Stop()
		for range t.C {
			now := time.Now()
			var dead []*Device
			h.mu.RLock()
			for _, d := range h.devices {
				if now.Sub(d.LastSeen) > ttl {
					dead = append(dead, d)
				}
			}
			h.mu.RUnlock()
			for _, d := range dead {
				h.Logf(d.ID, "warn", "心跳超时 %.0fs,判离线", now.Sub(d.LastSeen).Seconds())
				if d.conn != nil {
					_ = d.conn.Close()
				}
				h.RemoveDevice(d)
			}
		}
	}()
}
