package hub

import "autogov1/server/proto"

// GOP 缓存上限。超过就停止累积并标记截断 —— 只为兜住异常情况
// (码率过高 / 关键帧间隔过长),正常一组在 2 Mbps、1s 关键帧间隔下约 250KB。
// 不设上限的话,一台迟迟不出关键帧的设备能把服务端内存吃干净。
const maxGOPBytes = 4 << 20 // 4 MB

// Subscribe 客户端订阅某设备视频流。首个观看者触发 Agent 开始编码;
// 中途加入者补发缓存的整组 GOP —— 秒开且不花屏。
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
		if err := conn.WriteJSONTimeout(proto.Cmd{Type: "cmd", Cmd: "video_start"}, deviceWriteTimeout); err != nil {
			conn.Close()
		}
		return
	}

	// 已经有人在看:把当前这一组 GOP 整个补给新观众。
	// 只发孤立的 SPS+IDR 是不够的 —— 那样他解完 IDR 接到的是当前时刻的 P 帧,
	// 中间整段缺失,会一直花屏到下一个关键帧。
	//
	// 关键:补发必须走和实时帧同一条队列。此刻该客户端已在 subscribers 里,
	// RelayVideo 随时会往它的队列推新帧;如果这里直接写连接,两边并发写同一条
	// WebSocket —— 写锁只保证不交错,不保证顺序,结果可能是
	// 「GOP第1块 → 实时帧 → GOP第2块」,解码直接乱掉。走队列由 videoPump 串行发出。
	d.vidMu.Lock()
	sps := d.vidSPS
	gop := make([][]byte, len(d.gop))
	copy(gop, d.gop)
	cut := d.gopCut
	d.vidMu.Unlock()

	c.resetVideo() // 清掉上一次订阅可能残留的积压/等关键帧状态

	if len(gop) == 0 {
		// 还没等到关键帧,先把 SPS 给他,等 agent 的下一个 IDR
		if sps != nil {
			c.pushVideo(packBinary(proto.BinVideo, deviceID, sps), false)
		}
		return
	}

	// GOP 第一块通常自带 SPS/PPS;万一没带就用单独缓存的补上,否则解码器起不来
	if hasSPS, _ := scanNAL(gop[0]); !hasSPS && sps != nil {
		c.pushVideo(packBinary(proto.BinVideo, deviceID, sps), false)
	}
	send := gop
	if cut {
		// 这一组被截断了,后面接不上。只给关键帧那块,让他先出画面,
		// 下一个 IDR 到了自然就正常了 —— 别把不连续的片段当完整组发过去。
		send = gop[:1]
	}
	for _, f := range send {
		_, isKey := scanNAL(f)
		c.pushVideo(packBinary(proto.BinVideo, deviceID, f), isKey)
	}
}

// Unsubscribe 退订;观看者归零则通知 Agent 停止编码并清空 GOP 缓存。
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
		if err := conn.WriteJSONTimeout(proto.Cmd{Type: "cmd", Cmd: "video_stop"}, deviceWriteTimeout); err != nil {
			conn.Close()
		}
		d.vidMu.Lock()
		d.vidSPS, d.gop, d.gopSize, d.gopCut, d.gopFrames = nil, nil, 0, false, 0
		d.vidMu.Unlock()
	}
}

// RelayVideo 把某设备的 H.264 负载转发给正在看它的客户端,并维护 GOP 缓存。
//
// 这里绝不能做阻塞的网络写:本函数是在 agent 的 WebSocket 读循环里调的,
// 一旦卡住,这台设备的日志/命令回执/心跳全部堵在后面,严重时会被判离线。
// 所以只往每个客户端的有界队列里塞,慢的自己丢帧。
func (h *Hub) RelayVideo(deviceID string, payload []byte) {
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

	hasSPS, hasIDR := scanNAL(payload)

	if d != nil {
		cp := make([]byte, len(payload))
		copy(cp, payload)

		d.vidMu.Lock()
		if hasSPS {
			d.vidSPS = cp
		}
		if hasIDR {
			// 新一组开始:旧的整组作废(这也是"丢就丢整组"的边界)
			d.gop = d.gop[:0]
			d.gopSize, d.gopCut, d.gopFrames = 0, false, 0
		}
		// 只有在已经见过 IDR(组已开头)之后才累积,否则缓存的是无法独立解码的片段
		if hasIDR || len(d.gop) > 0 {
			if d.gopSize+len(cp) <= maxGOPBytes {
				d.gop = append(d.gop, cp)
				d.gopSize += len(cp)
				d.gopFrames++
			} else {
				d.gopCut = true
			}
		}
		d.vidMu.Unlock()
	}

	frame := packBinary(proto.BinVideo, deviceID, payload)
	for _, c := range targets {
		c.pushVideo(frame, hasIDR)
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
