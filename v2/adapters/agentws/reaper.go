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

// Touch 只刷新"最近可见时刻",不碰电量/前台。
//
// 存活判定的正确信号是"这台设备还在跟服务端说话",不是"它发了那一种业务心跳":
// 读循环收到任何一帧(视频/缩略图/结果回执/心跳)都调它。否则一台正在投屏、正在回传结果的
// 设备,只要那条 5s 业务心跳被 shell 卡了一下,就会被 reaper 误判离线 —— 表现为"上线→20s→下线→
// 立刻又上线"的规律闪。UpdateDeviceStatus 仍在收到业务心跳时另外更新电量/前台。
func (h *Hub) Touch(id string) {
	h.mu.Lock()
	if d, ok := h.devices[id]; ok {
		d.LastSeen = time.Now()
	}
	h.mu.Unlock()
}

// StartReaper 后台巡检:超过 ttl 没心跳的设备判离线,关闭连接并移除。
func (h *Hub) StartReaper(ttl, interval time.Duration) {
	if ttl <= 0 || interval <= 0 {
		return
	}
	go func() {
		t := time.NewTicker(interval)
		defer t.Stop()
		for {
			select {
			case <-h.stopReaper:
				return
			case <-t.C:
			}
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
