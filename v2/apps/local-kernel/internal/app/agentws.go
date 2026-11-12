package app

import (
	"encoding/json"
	"log"
	"net/http"
	"time"

	"autogov1/v2/adapters/agentws"
	"autogov1/v2/adapters/localdevice"
	"autogov1/v2/protocol"
	"autogov1/v2/protocol/compat"

	"github.com/gorilla/websocket"
)

// upgrader 本地 WS 升级器。CheckOrigin 全放行:这个端点只绑回环,
// 连上来的只可能是本机自己的 session。
var upgrader = websocket.Upgrader{
	ReadBufferSize:  4096,
	WriteBufferSize: 4096,
	CheckOrigin:     func(*http.Request) bool { return true },
}

// handleAgent 设备腿 —— 本机的 core.Session 连到这里。
//
// 这是云控版 server/main.go 里 handleAgent 的【单机版孪生】:去掉了
// 鉴权、租户登记、名额校验、LAN 端点下发、反代地址校正(单机版一台设备、
// 一个用户、连的是回环,那些全都没有意义),消息分发部分逐条对齐。
//
// ⚠️ 改动这里的 switch 时要想一下云控那份 —— 两边处理的是同一套 proto 消息。
// 少一个 case 的表现是"某类回执永远等不到"(比如控件树 dump 超时),很难查。
func (k *kernel) handleAgent(w http.ResponseWriter, r *http.Request) {
	if !localdevice.Authorized(r, k.apiToken) {
		http.Error(w, "设备接入认证失败", 401)
		return
	}
	raw, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("[agent] 升级失败: %v", err)
		return
	}
	conn := hub.NewSafeConn(raw)
	defer conn.Close()

	mt, data, err := conn.ReadMessage()
	if err != nil || mt != websocket.TextMessage {
		log.Printf("[agent] 未发送 register 文本帧,断开")
		return
	}
	var reg proto.AgentMsg
	if err := json.Unmarshal(data, &reg); err != nil || reg.Type != "register" || reg.DeviceID == "" {
		log.Printf("[agent] register 无效: %v", err)
		return
	}
	if reg.DeviceID != k.deviceID {
		conn.CloseReason(4003, "设备标识与单机运行时不一致")
		return
	}
	if protocol.ValidateRegistration(reg) != nil {
		conn.CloseReason(4003, "设备协议元数据无效")
		return
	}

	dev := hub.NewDevice(reg, conn)
	dev.AuthTenant = localdevice.Principal(reg.DeviceID).TenantID
	if protocol.WantsRegistrationAck(reg) {
		if err := conn.WriteJSONTimeout(protocol.RegistrationAck{Type: "register_ack", DeviceID: reg.DeviceID, SessionID: reg.SessionID, ServerTimeMS: time.Now().UnixMilli()}, 5*time.Second); err != nil {
			return
		}
	}
	k.h.AddDevice(dev)
	defer k.h.RemoveDevice(dev)
	log.Printf("[agent] 本机设备已注册: %s (%dx%d)", reg.DeviceID, reg.Width, reg.Height)

	for {
		mt, data, err := conn.ReadMessage()
		if err != nil {
			return
		}
		if !k.h.CurrentDevice(dev) {
			return
		}
		// 收到任何一帧都算"还活着":存活判定不依赖某一种心跳(它可能被 shell 卡住)。
		k.h.Touch(dev.ID)
		switch mt {
		case websocket.BinaryMessage:
			if len(data) < 1 {
				continue
			}
			switch data[0] { // [type][payload]
			case proto.BinVideo:
				k.h.RelayVideo(dev.ID, data[1:])
			case proto.BinThumbnail:
				k.h.RelayThumbnail(dev.ID, data[1:])
			case proto.BinScreenshot:
				// brain 每一步的"眼睛"就走这条 —— MCP 的截图工具在等它。
				k.h.OnScreenshot(dev.ID, data[1:])
			}
		case websocket.TextMessage:
			var m proto.AgentMsg
			if err := json.Unmarshal(data, &m); err != nil {
				continue
			}
			switch m.Type {
			case "heartbeat":
				k.h.UpdateDeviceStatus(dev.ID, m.Battery, m.FgApp)
			case "result":
				k.h.ForwardResult(dev.ID, &m)
			case "findtap_result":
				k.h.ForwardFindtap(dev.ID, &m)
			case "op_result":
				// 先看是不是某个查询往返在等的回执(按 id 配对);是则交付,不落日志。
				if !k.h.DeliverOpResult(dev, m.ID, m.OK, m.Msg, m.Data, m.State) {
					// video_key 是系统自愈命令(催关键帧,fire-and-forget),它的回执
					// 不是用户动作;screenrecord 源每丢一帧就回一次"不支持"会把日志刷爆。
					if m.Msg == "当前视频源不支持按需关键帧" || m.Msg == "已请求关键帧" {
						continue
					}
					lvl := "ok"
					if !m.OK {
						lvl = "warn"
					}
					k.h.LogFromDevice(dev, lvl, m.Msg)
				}
			case "yolo_result":
				k.h.ForwardYolo(dev.ID, &m)
			case "ocr_result":
				k.h.ForwardOCR(dev.ID, &m)
			case "ui_result":
				// 先看是不是内部请求的控件树(按 id 精确配对);不是才广播。
				// 动作类 ui_result 无 id → 走广播,不会误消费 dump 等待者。
				if !k.h.OnUITree(dev.ID, m.ID, m.Nodes) {
					k.h.ForwardUI(dev.ID, &m)
				}
			case "webrtc_offer":
				// 单机版没有远程观看端,但留着:APK 里以后要本地看画面就用它。
				k.h.WebRTCAgentOffer(dev, m.SDP)
			case "webrtc_ice":
				k.h.WebRTCAgentICE(dev, m.ICE)
			}
		}
	}
}
