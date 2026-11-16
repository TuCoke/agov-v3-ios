// Package hub 是服务端的状态中枢:设备/客户端注册表、广播、视频、截图、日志、存活巡检。
// 上层(automation/router/main)通过导出方法使用;hub 只依赖 proto。
package hub

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"net"
	"slices"
	"sync"
	"time"

	"autogov1/v2/adapters/media"
	"autogov1/v2/core/devices"
	"autogov1/v2/core/identity/access"
	"autogov1/v2/protocol"
	"autogov1/v2/protocol/compat"
)

// Device 代表一台已连接的 Agent(手机)。
type Device struct {
	InferenceSecure bool // 仅内部用于判断是否允许传递模型凭据，不对外广播。
	ConnectedAt     time.Time
	Kernel          *protocol.KernelIdentity
	// opClosed 由 opMu 保护，阻止断线清理之后新增等待者。
	opClosed bool
	// AuthTenant 在认证注册时绑定，连接存活期间不可更改。
	AuthTenant   string
	AuthIdentity perm.Identity
	ID           string
	Name         string
	Model        string
	Width        int
	Height       int
	Platform     string
	OSVersion    string
	AndroidVer   string
	Features     []string
	SessionID    string
	Commands     []string
	Battery      int
	FgApp        string
	LastSeen     time.Time

	Conn string // 连接类型:adb|lan|wan(按远端地址判定)
	Addr string // 客户端远端地址 ip:port

	// 【投屏参数不在这里】。Device 对象是【随连接重建】的(AddDevice 直接
	// h.devices[id] = 新对象),把设置存在这里,设备重连一次就丢 ——
	// 表现是"设了码率,手机重连后悄悄回默认",而没人会把这两件事联系起来。
	// 所以它存在 Hub.videoCfg(按设备 id 存,不随连接生死),见 hub/video.go。

	conn *SafeConn

	// 实时输入的指针状态:哪几个指针当前按在屏幕上。
	// 只用于【异常收尾】——会话失效或连接被换掉时,按下没抬的手指必须补一个抬起,
	// 否则设备端会一直处于按住状态,下一次触摸进来就变成拖拽/长按。
	inputMu sync.Mutex
	pressed map[int]bool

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
type OpReply = devices.Reply

func (h *Hub) Controller() *devices.Controller { return h.Controls }

// NewDevice 由注册帧 + 连接建设备。连接类型/远端地址由 WS 远端地址推定。
func NewDevice(reg proto.AgentMsg, conn *SafeConn) *Device {
	addr := conn.RemoteAddr()
	platform := reg.Platform
	if platform == "" && reg.AndroidVer != "" {
		platform = "android"
	}
	connection := classifyConn(addr)
	if platform == "ios" && connection == "adb" {
		connection = "forward"
	}
	return &Device{
		ID: reg.DeviceID, Name: reg.Name, Model: reg.Model, Kernel: reg.Kernel,
		Platform: platform, OSVersion: reg.OSVersion,
		Width: reg.Width, Height: reg.Height, AndroidVer: reg.AndroidVer, Features: protocol.NormalizeFeatures(reg.Features),
		SessionID: reg.SessionID, Commands: protocol.NormalizeCommands(reg.Commands),
		conn: conn,
		Addr: addr,
		Conn: connection,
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
	controlID string
	conn      *SafeConn
	// identity 这条连接是谁。握手时解析一次,之后整条连接不变 ——
	// 它决定了这个客户端能看到哪些设备的快照、日志、视频,以及能对它们做什么。
	//
	// 【身份只在握手时解析一次】是个有意的取舍:每条指令都重查库太贵
	// (点击/滑动是高频的),代价是改了角色不会立刻生效。所以改角色、
	// 移除成员时必须主动踢掉他的会话和连接 —— 见 store.KickUser。
	identity perm.Identity
	// tenantID 从 identity 里冗余一份:广播过滤是每帧都要比的,
	// 走一层结构体字段访问不值得,而它在连接生命周期内不会变。
	tenantID string
	// token 这条连接用的 token 明文。
	//
	// 存它【只为一件事】:服务端内部再次以这个用户的身份发起请求时要带上它 ——
	// 目前就是 brain,它跑 AI 任务时要回连自己的 /mcp。那条链路不经过浏览器,
	// 拿不到请求头,而库里只有 hash、反推不出明文,所以只能在连上时留一份。
	//
	// 不是新的暴露面:它本来就在这条连接的 URL query 里传过来。
	// 宽松模式下匿名连接这里是空串,brain 也就照旧走匿名(和以前行为一致)。
	token string
	subs  map[string]bool // 订阅了视频流的 deviceId 集合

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
//
// tenantID 由 /client 端点的鉴权中间件解析卡密得出,连上之后就不会变 ——
// 它是这条连接【能看到什么】的唯一依据。
// token 是同一次鉴权里的明文,给服务端内部代表这个用户再发请求用(见 Client.token)。
func NewClient(conn *SafeConn, id perm.Identity, token string) *Client {
	c := &Client{
		controlID: "ws:" + rand.Text(),
		conn:      conn,
		identity:  id,
		tenantID:  id.TenantID,
		token:     token,
		vidCh:     make(chan []byte, videoQueueDepth),
		vidDone:   make(chan struct{}),
	}
	go c.videoPump()
	return c
}

// Tenant 返回该客户端所属租户(广播过滤据此)。
func (c *Client) Tenant() string { return c.tenantID }

// Identity 返回这条连接的完整身份,命令分发处据此判权限和数据范围。
func (c *Client) Identity() perm.Identity { return c.identity }

// ControlID 标识当前连接的控制者，既不是凭据，也不包含进程内存地址。
func (c *Client) ControlID() string { return c.controlID }

func (c *Client) Close() {
	c.closeVideo()
	if c.conn != nil {
		c.conn.Close()
	}
}

// SameIdentity 只比较授权声明，顺序不同但相同的分组不会导致重复断线。
func (c *Client) SameIdentity(id perm.Identity) bool {
	old := c.identity
	if old.TenantID != id.TenantID || old.UserID != id.UserID || old.CredentialID != id.CredentialID || old.Role != id.Role || old.Scope != id.Scope || old.PlatformAdmin != id.PlatformAdmin || old.Anonymous != id.Anonymous {
		return false
	}
	a, b := slices.Clone(old.Groups), slices.Clone(id.Groups)
	slices.Sort(a)
	slices.Sort(b)
	return slices.Equal(a, b)
}

// KickUser 在成员撤权后关闭本进程的旧连接，避免握手时的权限快照继续生效。
func (h *Hub) KickUser(tenant, user string) int {
	if tenant == "" || user == "" {
		return 0
	}
	n := 0
	for _, c := range h.clientList() {
		if c.identity.TenantID == tenant && c.identity.UserID == user {
			if c.conn != nil {
				c.conn.Close()
			}
			n++
		}
	}
	return n
}

// Token 返回这条连接的 token 明文(匿名连接为空串)。
// 只给"服务端代表该用户再发一次请求"的场景用,别拿它做授权判断 —— 那是 Tenant() 的事。
func (c *Client) Token() string { return c.token }

// TenantResolver 由 main 注入:deviceID → 所属租户 id。设备不存在时返回空串。
//
// hub 不直接依赖 store —— 它是状态中枢,不该知道数据怎么存的。
// 和 ProfileResolver 同样的路子(那个解析备注名,这个解析归属)。
var TenantResolver func(deviceID string) string

// DeviceScopeResolver 查询设备当前租户和分组，用于读取授权。
// 未配置解析器时，对受限身份默认拒绝。
var DeviceScopeResolver func(deviceID string) (tenantID, group string)

// visibleTo 判断某条与设备相关的消息该不该发给这个客户端。
//
// 规则:设备归属查不到时【谁都看不到】—— 宁可漏发一条日志,也不能把
// 别人的设备状态推给不相干的租户。查不到通常意味着设备还没登记档案,
// 那种半初始化状态下更不该扩散。
//
// deviceID 为空 = 全局消息(如任务列表),不做设备维度的过滤。
func (c *Client) visibleTo(deviceID string) bool {
	if deviceID == "" {
		return true
	}
	if !c.identity.Can(perm.DeviceView) {
		return false
	}
	if DeviceScopeResolver != nil {
		tenant, group := DeviceScopeResolver(deviceID)
		return tenant != "" && c.identity.CanTouchDevice(tenant, group)
	}
	if TenantResolver == nil {
		return false
	}
	tenant := TenantResolver(deviceID)
	return tenant != "" && tenant == c.tenantID && c.identity.Scope == perm.ScopeAll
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
	OnLog          func(proto.LogEntry) // 可选诊断日志出口，不能替代操作审计
	ValidateClient func(context.Context, *Client) bool
	ValidateDevice func(context.Context, *Device) bool
	ownershipMu    sync.Mutex // 串行化注册与旧身份媒体撤销，不包围数据库事务
	// ExecuteDeviceCommand 为编排入口注入统一 Operation，QueryContext 保留为驱动层原语。
	ExecuteDeviceCommand func(context.Context, string, *proto.Cmd, time.Duration) (OpReply, error)
	// BeginDeviceWrite 先持久登记待确认命令，完成函数在回执、断线或取消后关闭登记。
	BeginDeviceWrite func(context.Context, string, string) (devices.WriteReservation, error)
	RecordUncertain  func(context.Context, string) error
	// OnDeviceOnline 在新连接注册完成、设备进入 devices 表后异步调用(不阻塞注册)。
	//
	// 【为什么挂在 Hub 上】注册路径只有 AddDevice 一条,重连也走它。
	// 内核版本比对必须覆盖"重连"这条最容易漏的路径,所以钩子放这里最稳。
	// 参数是刚上线设备的指针,调用方只读。
	OnDeviceOnline func(*Device)
	stopReaper     chan struct{}
	stopOnce       sync.Once
	Controls       *devices.Controller
	mu             sync.RWMutex
	devices        map[string]*Device
	clients        map[*Client]bool

	// videoCfg 每台设备的投屏参数,按设备 id 存。
	//
	// 【为什么单开一张表,不放进 Device】Device 是随连接重建的(重连时 AddDevice
	// 直接换成新对象),放里面的设置一重连就丢。这类"服务端记住的设备级设置"
	// 都该活在连接之外 —— 以后加别的(比如默认画质档、是否允许投屏)照这个放。
	videoCfg map[string]videoCfg

	logMu  sync.Mutex
	logBuf []proto.LogEntry

	rtc *webrtc.Gateway // WebRTC SFU 网关(main 里注入;nil = 未启用,投屏退化为纯 WS)
}

// videoCfg 一台设备的投屏参数。0 = 让 agent 用它自己的默认值。
type videoCfg struct {
	bitrate int
	width   int
}

func New() *Hub {
	h := &Hub{
		stopReaper: make(chan struct{}),
		Controls:   devices.NewController(),
		devices:    make(map[string]*Device),
		clients:    make(map[*Client]bool),
		videoCfg:   make(map[string]videoCfg),
	}
	// 巡检兜底:超 120s 没有【任何入站帧】才判离线并移除(见 Touch)。给足余量是刻意的 ——
	// reaper 只是最后兜底,真死有三条快路径先触发:TCP 断开(读循环立刻报错)、下发命令写超时
	// (WriteJSONTimeout 关连接)、agent 端 get-state 自检。设成 15s 时,一台还活着的设备只要
	// 业务心跳被 shell 卡几拍就被误杀。
	h.StartReaper(120*time.Second, 5*time.Second)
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
		if msg.Type == "log" {
			if msg.Log == nil || !c.visibleLog(*msg.Log) {
				continue
			}
		} else {
			// 租户隔离:带 deviceId 的消息(日志、任务回执、设备状态)只发给
			// 拥有这台设备的租户。A 能看到 B 的操作日志同样算泄露 ——
			// 日志里有 App 名、点击坐标、任务内容,足够还原对方在做什么。
			if !c.visibleTo(msg.DeviceID) {
				continue
			}
		}
		// 不能同步死等:Logf 走这条路,而它在 brain 的任务循环里每步都调 ——
		// 有一个不读数据的客户端(切后台、脚本退出但没关连接),整个自动化任务就跟着停摆。
		if err := c.conn.WriteJSONTimeout(msg, broadcastWriteTimeout); err != nil {
			// 写超时后连接已废(gorilla 语义),关掉它 —— 读循环会随之退出并把客户端摘除。
			// 宁可掉一个观察者,也不能让它拖住正在跑的任务。
			c.conn.Close()
		}
	}
}

// broadcastBinary 广播二进制帧(缩略图)。deviceID 用来做租户过滤 ——
// 帧本身也带 id(包头里),但那是给前端分发用的,这里要在【发出去之前】就拦住。
func (h *Hub) broadcastBinary(deviceID string, frame []byte) {
	for _, c := range h.clientList() {
		if !c.visibleTo(deviceID) {
			continue // 别人的设备缩略图 —— 那是实时画面,泄露程度不亚于视频
		}
		// 缩略图广播:每台设备每 3 秒一帧,设备多了这条路很热。
		// 同步阻塞写会让一个不读数据的客户端拖住【所有】设备的缩略图上报。
		if err := c.conn.WriteBinaryTimeout(frame, broadcastWriteTimeout); err != nil {
			c.conn.Close()
		}
	}
}

// ---------- 设备注册 / 注销 ----------

func (h *Hub) AddDevice(d *Device) {
	h.ownershipMu.Lock()
	defer h.ownershipMu.Unlock()
	if !d.authorizedOwner() {
		_ = d.conn.Close()
		return
	}
	// 归属不同的旧连接不能把媒体会话继承给新租户。
	h.mu.RLock()
	previous := h.devices[d.ID]
	h.mu.RUnlock()
	if previous != nil && previous.AuthTenant != d.AuthTenant && h.rtc != nil {
		h.rtc.RevokeDevice(d.ID)
	}
	if h.rtc != nil {
		h.rtc.PruneUnauthorized()
		h.rtc.DetachPublisher(d.ID)
	}
	h.mu.Lock()
	if old := h.devices[d.ID]; old != nil && old != d {
		old.failWaiters()
		old.conn.Close()
	}
	// 【设备重连 = 旧控制会话作废】。旧连接上的控制会话属于上一条连接,
	// 它一旦残留就会在后台一直续租,把设备的写入权永久占住 —— 现象是设备明明
	// 在线,新操作却一律"派发执行权正在使用",而且没人能看出来是谁占的。
	if h.Controls != nil {
		h.Controls.ResetDevice(d.ID)
	}
	d.subscribers = make(map[*Client]bool)
	d.LastSeen = time.Now()
	d.ConnectedAt = d.LastSeen
	h.devices[d.ID] = d
	// 重连恢复:仍想看该设备的客户端(c.subs 里还记着)重新挂进新连接的订阅表,
	// 下面据此补发 video_start —— 否则重连(如切换连接方式)后画面不再刷新(点击仍可,命令即发即走)。
	resub := false
	for c := range h.clients {
		if c.subs[d.ID] && c.visibleTo(d.ID) {
			d.subscribers[c] = true
			resub = true
		}
	}
	conn := d.conn
	// 【必须在锁内组装,并且必须带上投屏参数】——
	// 这是"设了码率、手机重连一次就悄悄回默认"最容易发生的地方。
	startCmd := h.videoStartCmd(d.ID)
	h.mu.Unlock()

	h.Logf(d.ID, "ok", "设备上线 %s %dx%d", d.Model, d.Width, d.Height)
	// 【重连恢复投屏】WebRTC 观众优先:它们不走 c.subs(上面的 resub 看不到),须单独据 SFU 的
	// HasViewers 判断,让新 agent 重新用 WebRTC 发布(StartPublish 发 video_start mode=webrtc)。
	// 新发布端接上同一条转发 track,已有观众无感恢复。否则(WS 观众)走原来的 WS resub。
	switch {
	case h.rtc != nil && h.rtc.HasViewers(d.ID):
		h.Logf(d.ID, "info", "重连:恢复 WebRTC 投屏")
		h.StartPublish(d.ID)
	case resub:
		h.Logf(d.ID, "info", "重连:恢复投屏")
		if err := conn.WriteJSONTimeout(startCmd, deviceWriteTimeout); err != nil {
			conn.Close()
		}
	}
	h.BroadcastDeviceList()
	// 【上线钩子】内核版本比对就挂在这里:新连接(含重连)一注册就能被比到。
	// 异步调用,避免数据库抖动卡住注册流程。
	if hook := h.OnDeviceOnline; hook != nil {
		go hook(d)
	}
}

// RemoveDevice 移除设备。**按实例身份校验**:若该 id 已被新连接顶替(重连),
// 旧连接的 defer 不能误删活着的新设备。
func (h *Hub) RemoveDevice(dev *Device) {
	h.ownershipMu.Lock()
	defer h.ownershipMu.Unlock()
	dev.failWaiters()
	h.mu.Lock()
	if cur, ok := h.devices[dev.ID]; !ok || cur != dev {
		h.mu.Unlock()
		return // 已被新连接顶替或已移除,跳过
	}
	// 注意:不清 c.subs —— 那是"客户端仍想看该设备"的意向,要跨设备重连保留,
	// 好让重连后的 AddDevice 恢复投屏。c.subs 只在客户端退订/断开时清(见 Unsubscribe / RemoveClient)。
	delete(h.devices, dev.ID)
	h.mu.Unlock()
	if h.rtc != nil {
		h.rtc.DetachPublisher(dev.ID)
	}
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
	c.closeVideo()         // 停掉视频发送协程,别泄漏
	h.WebRTCCloseViewer(c) // 退掉它的所有 WebRTC 订阅(nil-safe)
}

// ---------- 命令下发 ----------

func (h *Hub) SendCmd(deviceID string, cmd *proto.Cmd) {
	_ = h.SendCmdResult(deviceID, cmd)
}

// SendCmdResult 报告下发失败；网络写成功仍不代表手机已经执行完成。
func (h *Hub) SendCmdResult(deviceID string, cmd *proto.Cmd) error {
	if cmd == nil {
		return fmt.Errorf("命令不能为空")
	}
	h.mu.RLock()
	d := h.devices[deviceID]
	h.mu.RUnlock()
	if !h.CurrentDevice(d) {
		return fmt.Errorf("设备不在线或连接归属已失效")
	}
	request := *cmd
	request.Type = "cmd"
	request.SessionID = d.SessionID
	// 必须带超时:这是所有下发设备命令的必经之路(几十个调用点),
	// 而设备可能在 4G / 公网弱网上。同步阻塞写一旦卡住,卡的不是这条命令,
	// 是调用它的整个任务(MCP 工具、brain 决策循环都在这条链上)。
	// 写超时说明这条连接已经废了(gorilla 语义),关掉让读循环退出、设备自然重连。
	if err := d.conn.WriteJSONTimeout(&request, deviceWriteTimeout); err != nil {
		d.conn.Close()
		// 打开应用的前台状态可在下一会话重新观测；连接失败仍上报未知，不能永久锁设备。
		// 点击、输入等非幂等写入继续保留隔离保护。
		if permission, known := perm.DeviceCommand[cmd.Cmd]; cmd.Cmd != "open_app" && (!known || permission != perm.DeviceView) {
			_ = h.HoldDevice(context.Background(), deviceID)
		}
		return fmt.Errorf("下发失败，%w: %w", ErrExecutionUnknown, err)
	}
	return nil
}

// HoldDevice 先安装内存闸门，再保存持久隔离。存储故障不能使下一任务继续自动操作。
func (h *Hub) HoldDevice(ctx context.Context, device string) error {
	if h.RecordUncertain == nil {
		return nil
	}
	var previous, version uint64
	if h.Controls != nil {
		previous, version = h.Controls.BlockWithPrevious(device)
	}
	err := h.RecordUncertain(ctx, device)
	if errors.Is(err, devices.ErrHoldResolved) {
		if h.Controls != nil {
			h.Controls.RestoreBlockVersion(device, version, previous)
		}
		return nil
	}
	if err != nil && h.Controls != nil {
		h.Controls.Block(device)
	}
	return err
}

// Close 关闭已劫持的 WebSocket；http.Server.Shutdown 本身不会关闭这些连接。
func (h *Hub) Close() {
	h.stopOnce.Do(func() {
		if h.stopReaper != nil {
			close(h.stopReaper)
		}
	})
	if h.Controls != nil {
		h.Controls.Close()
	}
	h.mu.RLock()
	devices := make([]*Device, 0, len(h.devices))
	for _, d := range h.devices {
		devices = append(devices, d)
	}
	clients := make([]*Client, 0, len(h.clients))
	for c := range h.clients {
		clients = append(clients, c)
	}
	h.mu.RUnlock()
	for _, c := range clients {
		c.closeVideo()
		if c.conn != nil {
			c.conn.Close()
		}
	}
	for _, d := range devices {
		d.failWaiters()
		if d.conn != nil {
			d.conn.Close()
		}
	}
}

// Kick 主动断开某台设备的连接,返回它当时是否在线。
//
// 【移除设备时必须调】。移除只改库:设备档案没了,广播过滤(TenantResolver)立刻
// 让所有控制台都看不到它 —— 但那条 WebSocket 还好好地挂着,agent 继续上传缩略图、
// 继续发心跳,占着 hub 里的一个槽位,而界面上谁也看不到它。这种"看不见但还连着"的
// 僵尸最难查:用户以为移除了,服务器上却还在跑流量。
//
// 断开的是连接、不是设备:手机上的 agent 会照常重连,而重连时 EnsureDevice
// 会用移除后的库状态重新判一次(已移除 → ErrRemoved 拒掉)。也就是说
// "断开 + 库里拒绝"两件事合起来才等于真的移除,少任何一半都不成立。
func (h *Hub) Kick(deviceID, reason string) bool {
	h.mu.RLock()
	d := h.devices[deviceID]
	h.mu.RUnlock()
	if d == nil {
		return false
	}
	// 先记日志再关:关掉之后读循环会走 RemoveDevice,那时这台设备已经从库里没了,
	// 广播过滤会把日志丢掉 —— 顺序反了这行就永远看不到。
	h.Logf(deviceID, "warn", "已断开连接:%s", reason)
	d.conn.Close()
	return true
}

// ---------- 设备列表广播 ----------

// ProfileResolver 由 main 注入(指向 devices 档案查询),快照广播时套用备注名/分组/备注。
// 用注入而非直接 import,保持 hub 只依赖 proto。返回 ok=false 表示该设备无档案。
var ProfileResolver func(id string) (name, group, note string, ok bool)

// RosterResolver 由 main 注入(指向 store.ListDevices):返回某租户【花名册】里的全部设备
// (默认 Online:false)。只给控制台的设备列表用(deviceListFor),让掉线设备留在列表里标灰,
// 而不是一掉线就从界面消失。返回 nil = 未注入/查询失败,退化成"只显示在线",不误伤。
var RosterResolver func(tenantID string) []proto.DeviceInfo

// Snapshot 导出设备快照(router/tasks 拿设备备注名用)。
// Snapshot 返回某租户可见的在线设备。
func (h *Hub) Snapshot(tenantID string) []proto.DeviceInfo { return h.snapshotFor(tenantID) }

// snapshotFor 返回某租户可见的在线设备快照。
//
// tenantID 为空 = 不过滤(内部诊断用)。正常路径一定要带,
// 否则控制台会看到别人的设备 —— 那是这次改造要防的第一件事。
func (h *Hub) snapshotFor(tenantID string) []proto.DeviceInfo {
	all := h.snapshot()
	if tenantID == "" || TenantResolver == nil {
		return all
	}
	out := make([]proto.DeviceInfo, 0, len(all))
	for _, d := range all {
		if TenantResolver(d.ID) == tenantID {
			out = append(out, d)
		}
	}
	return out
}

// deviceListFor 是【给控制台看的】设备列表:本租户在线设备 + DB 花名册里【不在线】的设备(标灰)。
//
// 和 snapshotFor(只在线,给任务/agent 枚举用)分开:一掉线就从 h.devices 移除是对的
// (那条连接确实断了),但设备不该从【界面】消失 —— 否则重连一次就"下线又上线"闪一下,
// 读起来像系统在抽风。让它变灰留着,重连再变回在线。
func (h *Hub) deviceListFor(tenantID string) []proto.DeviceInfo {
	live := h.snapshotFor(tenantID)
	if tenantID == "" || RosterResolver == nil {
		return live
	}
	seen := make(map[string]bool, len(live))
	for _, d := range live {
		seen[d.ID] = true
	}
	for _, d := range RosterResolver(tenantID) {
		if seen[d.ID] {
			continue // 在线的实时字段(电量/前台/尺寸)优先,不被花名册的静态档案覆盖
		}
		d.Online = false
		live = append(live, d)
	}
	return live
}

func (h *Hub) snapshot() []proto.DeviceInfo {
	h.mu.RLock()
	defer h.mu.RUnlock()
	list := make([]proto.DeviceInfo, 0, len(h.devices))
	for _, d := range h.devices {
		if !d.authorizedOwner() {
			continue
		}
		info := proto.DeviceInfo{
			ID: d.ID, Name: d.Name, Model: d.Model,
			Width: d.Width, Height: d.Height,
			Online: true, Battery: d.Battery, FgApp: d.FgApp,
			Platform: d.Platform, OSVersion: d.OSVersion,
			AndroidVer: d.AndroidVer,
			Features:   append([]string(nil), d.Features...),
			Commands:   append([]string(nil), d.Commands...),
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

// BroadcastFor 为每个观看者分别生成已经过滤资源范围的快照。
func (h *Hub) BroadcastFor(build func(*Client) proto.ServerMsg) {
	for _, c := range h.clientList() {
		h.SendTo(c, build(c))
	}
}

// SendTo 只发给某一个控制端(新连接时补发快照)。
func (h *Hub) SendTo(c *Client, msg proto.ServerMsg) { _ = c.Send(msg) }

// BroadcastDeviceList 把设备列表推给所有控制端。
//
// 【每个客户端拿到的是各自租户的那一份】,所以不能像别的消息那样广播同一条 ——
// 设备列表本身就是要隔离的内容。这里逐个构造、逐个发。
//
// 代价是租户多了会重复算快照;真成问题的时候按 tenantID 缓存一轮即可,
// 但现在设备数是个位数,先要正确性。
func (h *Hub) BroadcastDeviceList() {
	for _, c := range h.clientList() {
		msg := proto.ServerMsg{Type: "devices", Devices: h.deviceListForClient(c)}
		if err := c.conn.WriteJSONTimeout(msg, broadcastWriteTimeout); err != nil {
			c.conn.Close()
		}
	}
}
func (h *Hub) sendDeviceListTo(c *Client) {
	// 新客户端补发快照:慢客户端不该拖住注册流程
	if err := c.conn.WriteJSONTimeout(proto.ServerMsg{Type: "devices", Devices: h.deviceListForClient(c)}, broadcastWriteTimeout); err != nil {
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

// DevicePlatform 仅提供内部路由元数据，不能代替入口的租户和设备权限校验。
func (h *Hub) DevicePlatform(id string) string {
	h.mu.RLock()
	defer h.mu.RUnlock()
	if d := h.devices[id]; d != nil {
		return d.Platform
	}
	return ""
}

// DeviceInferenceReady 只读取已鉴权连接的能力；调用方仍须持有授权设备 Session。
func (h *Hub) DeviceInferenceReady(id string) bool {
	h.mu.RLock()
	defer h.mu.RUnlock()
	d := h.devices[id]
	if d == nil {
		return false
	}
	if !d.InferenceSecure {
		return false
	}
	for _, cmd := range d.Commands {
		if cmd == protocol.DeviceInferenceCommand {
			return true
		}
	}
	return false
}
