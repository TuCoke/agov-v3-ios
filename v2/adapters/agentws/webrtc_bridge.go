package hub

import (
	"encoding/json"
	"fmt"
	"time"

	"autogov1/v2/adapters/media"
	"autogov1/v2/protocol/compat"
)

// 本文件把 Hub 接成 webrtc.Bridge,并提供给 main(agent 读循环)/router(观看端)调用的
// 委托方法。SFU 的实现全在 server/webrtc;hub 只做"发信令给 agent/观看端 + 租户校验 +
// 按自己的码率参数让 agent 开始发布"这几件事。所有委托方法 nil-safe(未启用 WebRTC 时空转)。

// SetRTC 注入 SFU 网关(main 建好后调)。
func (h *Hub) SetRTC(g *webrtc.Gateway) { h.rtc = g }

// ViewerID 让 *Client 满足 webrtc.Viewer(仅日志/诊断用;身份/去重靠 *Client 指针本身)。
func (c *Client) ViewerID() string { return fmt.Sprintf("%p", c) }

// ---- webrtc.Bridge 实现 ----

// ToAgent 下发一条命令/信令给某设备的 agent(走 agent WS)。
func (h *Hub) ToAgent(deviceID string, cmd proto.Cmd) {
	h.mu.RLock()
	d := h.devices[deviceID]
	var conn *SafeConn
	if d != nil {
		conn = d.conn
	}
	h.mu.RUnlock()
	if conn != nil && h.CurrentDevice(d) {
		_ = conn.WriteJSONTimeout(cmd, deviceWriteTimeout)
	}
}

// ToViewer 把一条信令发给某观看端(走 client WS)。
func (h *Hub) ToViewer(v webrtc.Viewer, msg proto.ServerMsg) {
	if c, ok := v.(*Client); ok {
		_ = c.Send(msg)
	}
}

// VisibleTo 租户闸(复用 Client.visibleTo):该观看端能否看这台设备。
func (h *Hub) VisibleTo(v webrtc.Viewer, deviceID string) bool {
	c, ok := v.(*Client)
	if !ok || !c.visibleTo(deviceID) {
		return false
	}
	h.mu.RLock()
	d := h.devices[deviceID]
	h.mu.RUnlock()
	return h.CurrentDevice(d) && (d.AuthTenant == "" || d.AuthTenant == c.tenantID)
}

// StartPublish 通知 agent 用 WebRTC 开始发布,带上该设备当前的码率/帧率参数。
// 由 SFU 在首个观看端订阅时回调 —— 码率/帧率参数在 hub 这边(videoStartCmd)。
func (h *Hub) StartPublish(deviceID string) {
	h.mu.Lock()
	d := h.devices[deviceID]
	if d == nil {
		h.mu.Unlock()
		return
	}
	cmd := h.videoStartCmd(deviceID)
	cmd.Mode = "webrtc"
	conn := d.conn
	h.mu.Unlock()
	if conn != nil {
		// 先点亮屏幕再开编码：熄屏时采集端拿不到帧，画面全黑、统计 0 fps，
		// 而信令早已 connected —— 看起来像连接问题，实际是设备息屏（真机复现过）。
		h.wakeForViewing(deviceID, conn)
		_ = h.internalCmd(deviceID, 5*time.Second, cmd)
	}
	h.Logf(deviceID, "info", "开始投屏(WebRTC)")
}

// ---- 给 main(agent 读循环)/router(观看端)调用的委托(nil-safe)----

// WebRTCAgentOffer 发布腿:agent 出 offer,server 建发布 PC 并回 answer。
func (h *Hub) WebRTCAgentOffer(d *Device, sdp string) {
	if h.rtc == nil || !h.CurrentDevice(d) {
		return
	}
	if err := h.rtc.HandleAgentOffer(d.ID, sdp, func() bool { return h.currentConnection(d) }); err != nil {
		h.LogFromDevice(d, "warn", "WebRTC 发布信令失败")
	}
}

// WebRTCAgentICE 绑定当前连接；旧连接的候选不能写入新发布端。
func (h *Hub) WebRTCAgentICE(d *Device, ice json.RawMessage) {
	if h.rtc != nil && h.CurrentDevice(d) {
		_ = h.rtc.HandleAgentICE(d.ID, ice, func() bool { return h.currentConnection(d) })
	}
}

// WebRTCSubscribe 观看端订阅(租户闸在 SFU 内部把)。
func (h *Hub) WebRTCSubscribe(c *Client, deviceID string) {
	if h.rtc == nil || !h.VisibleTo(c, deviceID) {
		return
	}
	if err := h.rtc.Subscribe(c, deviceID); err != nil {
		h.Logf(deviceID, "warn", "WebRTC 订阅失败: %v", err)
	}
}

// WebRTCUnsubscribe 观看端主动退订(切设备/关面板;末位观看端会让 agent 停发布)。
func (h *Hub) WebRTCUnsubscribe(c *Client, deviceID string) {
	if h.rtc != nil {
		h.Logf(deviceID, "warn", "【诊断】收到观看端 webrtc_stop(主动退订)")
		h.rtc.Unsubscribe(c, deviceID)
	}
}

// WebRTCRequestKeyFrame 观看端主动催关键帧(硬解路径丢帧后自愈)。租户闸 + 去抖在 SFU 内部。
func (h *Hub) WebRTCRequestKeyFrame(c *Client, deviceID string) {
	if h.rtc != nil {
		h.rtc.RequestKeyFrame(c, deviceID)
	}
}

// WebRTCViewerAnswer 观看端的 answer。
func (h *Hub) WebRTCViewerAnswer(c *Client, deviceID, sdp string) {
	if h.rtc == nil {
		return
	}
	// 【不能吞错误】answer 被 pion 拒绝时原因写得很清楚,吞掉就只剩"观看端一直 connecting",
	// 日志里一片安静 —— 之前"进去一直转圈/黑屏"就是被这里吞掉的。
	if err := h.rtc.HandleViewerAnswer(c, deviceID, sdp); err != nil {
		h.Logf(deviceID, "warn", "观看端 answer 应用失败: %v", err)
	}
}

// WebRTCViewerICE 观看端的 ICE 候选。
func (h *Hub) WebRTCViewerICE(c *Client, deviceID string, ice json.RawMessage) {
	if h.rtc == nil {
		return
	}
	if err := h.rtc.HandleViewerICE(c, deviceID, ice); err != nil {
		h.Logf(deviceID, "warn", "观看端 ICE 候选应用失败: %v", err)
	}
}

// WebRTCCloseViewer 观看端 WS 断开时调:退掉它对所有设备的订阅。
func (h *Hub) WebRTCCloseViewer(c *Client) {
	if h.rtc != nil {
		h.Logf("", "warn", "【诊断】观看端 WS 断开 → 清其所有 WebRTC 订阅")
		h.rtc.CloseViewer(c)
	}
}
