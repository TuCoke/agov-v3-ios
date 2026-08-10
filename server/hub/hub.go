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

	// 视频 GOP 缓存:中途加入的观看者靠它秒开且不花屏。
	//
	// 之前只缓存"最近一个 SPS"和"最近一个 IDR"两个孤立帧,新观众解完那个 IDR 后
	// 接到的是**当前时刻**的 P 帧,中间整段 P 帧永久缺失 → 参考帧断层 → 花屏,
	// 得等下一个 IDR 才自愈。正确做法(SRS 的 gop_cache)是缓存**从 IDR 起的一整组**,
	// 新观众一次性收完就能连续解码追到当前位置。
	vidMu     sync.Mutex
	vidSPS    []byte   // 最近含 SPS(NAL 7)的原始负载(SPS 与 IDR 不在同一块时用它补头)
	gop       [][]byte // 从含 IDR 的那块起、按序累积的负载
	gopSize   int      // gop 累计字节数
	gopCut    bool     // 本组超过上限被截断:只发头部,不假装完整
	gopFrames int      // 本组块数(仅用于日志/诊断)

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

	// 视频专用发送队列。视频是唯一的大流量,必须与 JSON 消息分开走:
	// 转发时只往这个有界队列里塞(非阻塞),真正的网络写在自己的 goroutine 里做。
	// 这样任何一个慢客户端都只会撑爆自己的队列并被丢帧,不会卡住 agent 读循环。
	vidCh    chan []byte
	vidDone  chan struct{}
	vidStop  sync.Once
	vidMu    sync.Mutex
	needKey  bool // 刚丢过帧:在等下一个关键帧,期间 P 帧一律丢(按 GOP 边界丢)
	vidDrops int  // 丢帧次数(诊断用)
}

// 每客户端视频队列深度。
//
// 要能一次装下整组 GOP:新观众订阅时会把缓存的一整组灌进来(实测 2.5 Mbps、
// 约 2.5s 关键帧间隔下有 70+ 块),装不下就会当场触发丢帧,把刚补的组丢掉,
// 白补一场。深度大不会让正常延迟变高 —— videoPump 立刻就消费掉了,
// 队列只有在客户端跟不上时才会积压,而积压满就整组丢弃。
const videoQueueDepth = 256

// 单次视频写超时。超时说明这个客户端已经收不动了,直接放弃它,
// 不能让它拖着整条转发路径。
const videoWriteTimeout = 5 * time.Second

// NewClient 包装一个控制端连接,并起一条视频发送协程。
func NewClient(conn *SafeConn) *Client {
	c := &Client{
		conn:    conn,
		vidCh:   make(chan []byte, videoQueueDepth),
		vidDone: make(chan struct{}),
	}
	go c.videoPump()
	return c
}

// videoPump 串行把队列里的帧写给这个客户端。写失败/超时即收摊:
// 连接已经废了(gorilla 写超时后不可再用),留着只会继续浪费。
func (c *Client) videoPump() {
	for {
		select {
		case frame, ok := <-c.vidCh:
			if !ok {
				return
			}
			if err := c.conn.WriteBinaryTimeout(frame, videoWriteTimeout); err != nil {
				c.closeVideo()
				return
			}
		case <-c.vidDone:
			return
		}
	}
}

func (c *Client) closeVideo() { c.vidStop.Do(func() { close(c.vidDone) }) }

// resetVideo 清空积压并解除"等关键帧"状态。订阅时调用:
// 接下来要补发一整组完整 GOP,不该被上一次的丢帧状态挡住。
func (c *Client) resetVideo() {
	for {
		select {
		case <-c.vidCh:
		default:
			c.vidMu.Lock()
			c.needKey = false
			c.vidMu.Unlock()
			return
		}
	}
}

// pushVideo 非阻塞投递一帧。这是"不等最慢的客户端"这条原则的落点。
//
// 丢帧策略照流媒体服务器的做法:队列一满就把积压全倒掉,并进入"等关键帧"状态 ——
// 只丢半截会让后续 P 帧找不到参考帧、画面烂掉,所以必须丢到 GOP 边界,
// 让这个客户端从下一个完整关键帧重新开始。
func (c *Client) pushVideo(frame []byte, isKey bool) {
	c.vidMu.Lock()
	if c.needKey && !isKey {
		c.vidMu.Unlock()
		return // 还在等关键帧,中间的 P 帧发过去也是花屏
	}
	if isKey {
		c.needKey = false
	}
	c.vidMu.Unlock()

	select {
	case <-c.vidDone:
		return
	case c.vidCh <- frame:
	default:
		// 队列满 = 这个客户端跟不上。倒空积压,等下一个关键帧重新起步。
		for {
			select {
			case <-c.vidCh:
			default:
				goto drained
			}
		}
	drained:
		c.vidMu.Lock()
		c.needKey = true
		c.vidDrops++
		c.vidMu.Unlock()
	}
}

// Send 给该控制端发一条 JSON 消息(供 automation/router 回结果用)。
// Send 给这个客户端发一条消息。
//
// 带超时不是可选项:调用方常是任务/命令的收尾回执(brain 的 onDone 就是),
// 对端不读时同步写会一直卡着,任务就永远收不了尾 —— 表现为日志停在半路、既不报错也不结束。
func (c *Client) Send(v any) error { return c.conn.WriteJSONTimeout(v, broadcastWriteTimeout) }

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

// broadcastWriteTimeout 广播单个客户端的写上限。
// 控制台消息都很小,正常瞬间就写完;超过这个时间只可能是对端根本没在读。
const broadcastWriteTimeout = 5 * time.Second

// deviceWriteTimeout 下发设备命令的写上限。
// 比客户端宽一点:手机可能在 4G / 公网上,握手抖动比浏览器常见。
// 但绝不能没有 —— 卡住的会是整条任务链,不只是这一条命令。
const deviceWriteTimeout = 8 * time.Second

func (h *Hub) broadcast(msg proto.ServerMsg) {
	for _, c := range h.clientList() {
		// 不能同步死等:Logf 走这条路,而它在 brain 的任务循环里每步都调 ——
		// 有一个不读数据的客户端(切后台、脚本退出但没关连接),整个自动化任务就跟着停摆。
		if err := c.conn.WriteJSONTimeout(msg, broadcastWriteTimeout); err != nil {
			// 写超时后连接已废(gorilla 语义),关掉它 —— 读循环会随之退出并把客户端摘除。
			// 宁可掉一个观察者,也不能让它拖住正在跑的任务。
			c.conn.Close()
		}
	}
}

func (h *Hub) broadcastBinary(frame []byte) {
	for _, c := range h.clientList() {
		// 缩略图广播:每台设备每 3 秒一帧,设备多了这条路很热。
		// 同步阻塞写会让一个不读数据的客户端拖住【所有】设备的缩略图上报。
		if err := c.conn.WriteBinaryTimeout(frame, broadcastWriteTimeout); err != nil {
			c.conn.Close()
		}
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
		if err := conn.WriteJSONTimeout(proto.Cmd{Type: "cmd", Cmd: "video_start"}, deviceWriteTimeout); err != nil {
			conn.Close()
		}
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
	c.closeVideo() // 停掉视频发送协程,别泄漏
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
	// 必须带超时:这是所有下发设备命令的必经之路(几十个调用点),
	// 而设备可能在 4G / 公网弱网上。同步阻塞写一旦卡住,卡的不是这条命令,
	// 是调用它的整个任务(MCP 工具、brain 决策循环都在这条链上)。
	// 写超时说明这条连接已经废了(gorilla 语义),关掉让读循环退出、设备自然重连。
	if err := d.conn.WriteJSONTimeout(cmd, deviceWriteTimeout); err != nil {
		d.conn.Close()
	}
}

// ---------- 设备列表广播 ----------

// ProfileResolver 由 main 注入(指向 devices 档案查询),快照广播时套用备注名/分组/备注。
// 用注入而非直接 import,保持 hub 只依赖 proto。返回 ok=false 表示该设备无档案。
var ProfileResolver func(id string) (name, group, note string, ok bool)

// Snapshot 导出设备快照(router/tasks 拿设备备注名用)。
func (h *Hub) Snapshot() []proto.DeviceInfo { return h.snapshot() }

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

// Broadcast 广播任意一条 ServerMsg 给所有控制端(任务状态推送等)。
func (h *Hub) Broadcast(msg proto.ServerMsg) { h.broadcast(msg) }

// SendTo 只发给某一个控制端(新连接时补发快照)。
func (h *Hub) SendTo(c *Client, msg proto.ServerMsg) { _ = c.Send(msg) }

func (h *Hub) BroadcastDeviceList() {
	h.broadcast(proto.ServerMsg{Type: "devices", Devices: h.snapshot()})
}
func (h *Hub) sendDeviceListTo(c *Client) {
	// 新客户端补发快照:慢客户端不该拖住注册流程
	if err := c.conn.WriteJSONTimeout(proto.ServerMsg{Type: "devices", Devices: h.snapshot()}, broadcastWriteTimeout); err != nil {
		c.conn.Close()
	}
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
