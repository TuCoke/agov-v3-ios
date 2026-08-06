// Package hub 是服务端的状态中枢:设备/客户端注册表、广播、视频、截图、日志、存活巡检。
// 上层(automation/router/main)通过导出方法使用;hub 只依赖 proto。
package hub

import (
	"encoding/json"
	"net"
	"sync"
	"time"

	"autogov1/server/proto"
)

// Device 代表一台已连接的 Agent(手机)。
type Device struct {
	ID         string
	Name       string
	Model      string
	Width      int
	Height     int
	AndroidVer string
	Battery    int
	FgApp      string
	LastSeen   time.Time

	Conn string // 连接类型:adb|lan|wan(按远端地址判定)
	Addr string // 客户端远端地址 ip:port

	conn *SafeConn

	subscribers map[*Client]bool // 正在看该设备视频的客户端;空=无人看,停编码

	vidMu  sync.Mutex
	vidSPS []byte // 最近含 SPS(NAL 7)的原始负载
	vidKey []byte // 最近含 IDR(NAL 5)的原始负载

	shotMu      sync.Mutex
	shotWaiters []chan []byte

	// 按需控件树:按请求 id 等待 agent 回 ui_result 的请求者(agentv2/brain/MCP 编排用)。
	// 用 map 按 id 精确配对(照 opWaiters 的做法),而非 FIFO —— 否则 ui_click/ui_scroll 等
	// 动作类 ui_result(无 nodes)会被 dump 等待者误消费成空树。
	uiMu      sync.Mutex
	uiWaiters map[string]chan []byte

	// 通用查询往返:按请求 id 等待 agent 回 op_result 的请求者(app_list/device_info 等查询类命令用)
	opMu      sync.Mutex
	opWaiters map[string]chan OpReply
}

// OpReply 是一条 op_result 的回执(查询往返用)。
type OpReply struct {
	OK   bool
	Msg  string
	Data json.RawMessage
}

// NewDevice 由注册帧 + 连接建设备。连接类型/远端地址由 WS 远端地址推定。
func NewDevice(reg proto.AgentMsg, conn *SafeConn) *Device {
	addr := conn.RemoteAddr()
	return &Device{
		ID: reg.DeviceID, Name: reg.Name, Model: reg.Model,
		Width: reg.Width, Height: reg.Height, AndroidVer: reg.AndroidVer,
		conn: conn,
		Addr: addr,
		Conn: classifyConn(addr),
	}
}

// classifyConn 按 agent 连接的远端地址判断连接方式:
//   - 回环(127.0.0.1/::1)= adb reverse 隧道(USB/本机转发在服务端呈现为回环)
//   - 私网/链路本地 = 局域网直连(WiFi 直接连 PC 的 LAN IP)
//   - 其余 = 公网(如日后 frp 穿透后的来源;注:frp 若在本机转发也会呈现回环)
func classifyConn(addr string) string {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		host = addr
	}
	ip := net.ParseIP(host)
	switch {
	case ip == nil:
		return "?"
	case ip.IsLoopback():
		return "adb"
	case ip.IsPrivate() || ip.IsLinkLocalUnicast():
		return "lan"
	default:
		return "wan"
	}
}

// ClassifyConn 导出版:供 main 用反代转发头(X-Forwarded-For/X-Real-IP)重判连接类型
// (经 nginx/frp 转发时 WS 远端地址是回环 127.0.0.1,直接判会误报 adb)。
func ClassifyConn(addr string) string { return classifyConn(addr) }

// Client 代表一个已连接的控制端(浏览器)。
type Client struct {
	conn *SafeConn
	subs map[string]bool // 订阅了视频流的 deviceId 集合
}

// NewClient 包装一个控制端连接。
func NewClient(conn *SafeConn) *Client { return &Client{conn: conn} }

// Send 给该控制端发一条 JSON 消息(供 automation/router 回结果用)。
func (c *Client) Send(v any) error { return c.conn.WriteJSON(v) }

// Hub 全局注册表 + 路由中枢。注册表变更在 mu 下;网络写在锁外(各 conn 自带写锁)。
type Hub struct {
	mu      sync.RWMutex
	devices map[string]*Device
	clients map[*Client]bool

	logMu  sync.Mutex
	logBuf []proto.LogEntry
}

func New() *Hub {
	h := &Hub{
		devices: make(map[string]*Device),
		clients: make(map[*Client]bool),
	}
	h.StartReaper(15*time.Second, 5*time.Second)
	return h
}

// ---------- 广播辅助 ----------

func (h *Hub) clientList() []*Client {
	h.mu.RLock()
	defer h.mu.RUnlock()
	targets := make([]*Client, 0, len(h.clients))
	for c := range h.clients {
		targets = append(targets, c)
	}
	return targets
}

func (h *Hub) broadcast(msg proto.ServerMsg) {
	for _, c := range h.clientList() {
		_ = c.conn.WriteJSON(msg)
	}
}

func (h *Hub) broadcastBinary(frame []byte) {
	for _, c := range h.clientList() {
		_ = c.conn.WriteBinary(frame)
	}
}

// ---------- 设备注册 / 注销 ----------

func (h *Hub) AddDevice(d *Device) {
	h.mu.Lock()
	d.subscribers = make(map[*Client]bool)
	d.LastSeen = time.Now()
	h.devices[d.ID] = d
	// 重连恢复:仍想看该设备的客户端(c.subs 里还记着)重新挂进新连接的订阅表,
	// 下面据此补发 video_start —— 否则重连(如切换连接方式)后画面不再刷新(点击仍可,命令即发即走)。
	resub := false
	for c := range h.clients {
		if c.subs[d.ID] {
			d.subscribers[c] = true
			resub = true
		}
	}
	conn := d.conn
	h.mu.Unlock()

	h.Logf(d.ID, "ok", "设备上线 %s %dx%d", d.Model, d.Width, d.Height)
	if resub {
		h.Logf(d.ID, "info", "重连:恢复投屏")
		_ = conn.WriteJSON(proto.Cmd{Type: "cmd", Cmd: "video_start"})
	}
	h.BroadcastDeviceList()
}

// RemoveDevice 移除设备。**按实例身份校验**:若该 id 已被新连接顶替(重连),
// 旧连接的 defer 不能误删活着的新设备。
func (h *Hub) RemoveDevice(dev *Device) {
	h.mu.Lock()
	if cur, ok := h.devices[dev.ID]; !ok || cur != dev {
		h.mu.Unlock()
		return // 已被新连接顶替或已移除,跳过
	}
	// 注意:不清 c.subs —— 那是"客户端仍想看该设备"的意向,要跨设备重连保留,
	// 好让重连后的 AddDevice 恢复投屏。c.subs 只在客户端退订/断开时清(见 Unsubscribe / RemoveClient)。
	delete(h.devices, dev.ID)
	h.mu.Unlock()
	h.Logf(dev.ID, "warn", "设备下线")
	h.BroadcastDeviceList()
}

// ---------- 客户端注册 / 注销 ----------

func (h *Hub) AddClient(c *Client) {
	h.mu.Lock()
	c.subs = make(map[string]bool)
	h.clients[c] = true
	h.mu.Unlock()
	h.sendDeviceListTo(c)
	h.sendLogsTo(c)
}

func (h *Hub) RemoveClient(c *Client) {
	h.mu.RLock()
	ids := make([]string, 0, len(c.subs))
	for id := range c.subs {
		ids = append(ids, id)
	}
	h.mu.RUnlock()
	for _, id := range ids {
		h.Unsubscribe(c, id)
	}
	h.mu.Lock()
	delete(h.clients, c)
	h.mu.Unlock()
}

// ---------- 命令下发 ----------

func (h *Hub) SendCmd(deviceID string, cmd *proto.Cmd) {
	h.mu.RLock()
	d := h.devices[deviceID]
	h.mu.RUnlock()
	if d == nil {
		return
	}
	cmd.Type = "cmd"
	_ = d.conn.WriteJSON(cmd)
}

// ---------- 设备列表广播 ----------

// ProfileResolver 由 main 注入(指向 devices 档案查询),快照广播时套用备注名/分组/备注。
// 用注入而非直接 import,保持 hub 只依赖 proto。返回 ok=false 表示该设备无档案。
var ProfileResolver func(id string) (name, group, note string, ok bool)

func (h *Hub) snapshot() []proto.DeviceInfo {
	h.mu.RLock()
	defer h.mu.RUnlock()
	list := make([]proto.DeviceInfo, 0, len(h.devices))
	for _, d := range h.devices {
		info := proto.DeviceInfo{
			ID: d.ID, Name: d.Name, Model: d.Model,
			Width: d.Width, Height: d.Height,
			Online: true, Battery: d.Battery, FgApp: d.FgApp,
			AndroidVer: d.AndroidVer,
			Conn:       d.Conn, Addr: d.Addr,
		}
		// 套用设备档案:备注名覆盖显示名,补分组/备注(重连不丢)。
		// 用注入的 ProfileResolver,保持 hub 只依赖 proto(见包注释)。
		if ProfileResolver != nil {
			if name, group, note, ok := ProfileResolver(d.ID); ok {
				if name != "" {
					info.Name = name
				}
				info.Group, info.Note = group, note
			}
		}
		list = append(list, info)
	}
	return list
}

func (h *Hub) BroadcastDeviceList() {
	h.broadcast(proto.ServerMsg{Type: "devices", Devices: h.snapshot()})
}
func (h *Hub) sendDeviceListTo(c *Client) {
	_ = c.conn.WriteJSON(proto.ServerMsg{Type: "devices", Devices: h.snapshot()})
}

// packBinary 组装 Server->Client 二进制帧: [type][idLen][deviceId][payload]
func packBinary(typ byte, deviceID string, payload []byte) []byte {
	id := []byte(deviceID)
	buf := make([]byte, 2+len(id)+len(payload))
	buf[0] = typ
	buf[1] = byte(len(id))
	copy(buf[2:], id)
	copy(buf[2+len(id):], payload)
	return buf
}
