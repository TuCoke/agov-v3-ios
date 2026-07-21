package hub

import "autogov1/server/proto"

// Subscribe 客户端订阅某设备视频流。首个观看者触发 Agent 开始编码;中途加入者补发关键帧。
func (h *Hub) Subscribe(c *Client, deviceID string) {
	h.mu.Lock()
	d := h.devices[deviceID]
	if d == nil {
		h.mu.Unlock()
		return
	}
	wasEmpty := len(d.subscribers) == 0
	d.subscribers[c] = true
	c.subs[deviceID] = true
	conn := d.conn
	h.mu.Unlock()

	if wasEmpty {
		h.Logf(deviceID, "info", "开始投屏")
		_ = conn.WriteJSON(proto.Cmd{Type: "cmd", Cmd: "video_start"})
	} else {
		d.vidMu.Lock()
		sps, key := d.vidSPS, d.vidKey
		d.vidMu.Unlock()
		if sps != nil {
			_ = c.conn.WriteBinary(packBinary(proto.BinVideo, deviceID, sps))
		}
		if key != nil {
			_ = c.conn.WriteBinary(packBinary(proto.BinVideo, deviceID, key))
		}
	}
}

// Unsubscribe 退订;观看者归零则通知 Agent 停止编码并清空关键帧缓存。
func (h *Hub) Unsubscribe(c *Client, deviceID string) {
	h.mu.Lock()
	d := h.devices[deviceID]
	if d == nil {
		delete(c.subs, deviceID)
		h.mu.Unlock()
		return
	}
	delete(d.subscribers, c)
	delete(c.subs, deviceID)
	nowEmpty := len(d.subscribers) == 0
	conn := d.conn
	h.mu.Unlock()

	if nowEmpty {
		h.Logf(deviceID, "info", "停止投屏")
		_ = conn.WriteJSON(proto.Cmd{Type: "cmd", Cmd: "video_stop"})
		d.vidMu.Lock()
		d.vidSPS, d.vidKey = nil, nil
		d.vidMu.Unlock()
	}
}

// RelayVideo 把某设备的 H.264 帧转发给正在看它的客户端,并更新关键帧缓存。
func (h *Hub) RelayVideo(deviceID string, payload []byte) {
	frame := packBinary(proto.BinVideo, deviceID, payload)
	h.mu.RLock()
	d := h.devices[deviceID]
	var targets []*Client
	if d != nil {
		targets = make([]*Client, 0, len(d.subscribers))
		for c := range d.subscribers {
			targets = append(targets, c)
		}
	}
	h.mu.RUnlock()

	if d != nil {
		hasSPS, hasIDR := scanNAL(payload)
		if hasSPS || hasIDR {
			cp := make([]byte, len(payload))
			copy(cp, payload)
			d.vidMu.Lock()
			if hasSPS {
				d.vidSPS = cp
			}
			if hasIDR {
				d.vidKey = cp
			}
			d.vidMu.Unlock()
		}
	}
	for _, c := range targets {
		_ = c.conn.WriteBinary(frame)
	}
}

// scanNAL 在 Annex-B 负载里探测是否含 SPS(7)/ IDR(5)。
func scanNAL(b []byte) (hasSPS, hasIDR bool) {
	for i := 0; i+3 < len(b); i++ {
		if b[i] == 0 && b[i+1] == 0 && b[i+2] == 1 {
			t := b[i+3] & 0x1f
			if t == 7 {
				hasSPS = true
			} else if t == 5 {
				hasIDR = true
			}
			i += 3
		}
	}
	return
}
