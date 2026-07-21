// Package hub 是服务端的状态中枢:设备/客户端注册表、广播、视频、截图、日志、存活巡检。
// 上层(automation/router/main)通过导出方法使用;hub 只依赖 proto。
package hub

import (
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

	conn *SafeConn

	subscribers map[*Client]bool // 正在看该设备视频的客户端;空=无人看,停编码

	vidMu  sync.Mutex
	vidSPS []byte // 最近含 SPS(NAL 7)的原始负载
	vidKey []byte // 最近含 IDR(NAL 5)的原始负载

	shotMu      sync.Mutex
	shotWaiters []chan []byte

	// 按需控件树:等待 agent 回 ui_result 的请求者(agentv2 编排用)
	uiMu      sync.Mutex
	uiWaiters []chan []byte
}

// NewDevice 由注册帧 + 连接建设备。
func NewDevice(reg proto.AgentMsg, conn *SafeConn) *Device {
	return &Device{
		ID: reg.DeviceID, Name: reg.Name, Model: reg.Model,
		Width: reg.Width, Height: reg.Height, AndroidVer: reg.AndroidVer,
		conn: conn,
	}
}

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
	h.mu.Unlock()
	h.Logf(d.ID, "ok", "设备上线 %s %dx%d", d.Model, d.Width, d.Height)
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
	for c := range dev.subscribers {
		delete(c.subs, dev.ID)
	}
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

func (h *Hub) snapshot() []proto.DeviceInfo {
	h.mu.RLock()
	defer h.mu.RUnlock()
	list := make([]proto.DeviceInfo, 0, len(h.devices))
	for _, d := range h.devices {
		list = append(list, proto.DeviceInfo{
			ID: d.ID, Name: d.Name, Model: d.Model,
			Width: d.Width, Height: d.Height,
			Online: true, Battery: d.Battery, FgApp: d.FgApp,
		})
	}
	return list
}

func (h *Hub) BroadcastDeviceList() { h.broadcast(proto.ServerMsg{Type: "devices", Devices: h.snapshot()}) }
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
