// Package core 是 agent 的薄核心(仿 AutoGo:核心只管连接与分发,不认识具体命令)。
// 分层:能力包(motion/images/...)纯净不依赖 core;commands 层把"命令名→能力调用"
// 注册进来;main 只做装配。加新命令 = 在 commands 里 Register,core 与 main 不用动。
package core

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"autogov1/agent/capture"
	"autogov1/agent/device"
	"autogov1/agent/transport"
)

// Cmd 是服务端下发的命令载荷(各字段按需使用)。
type Cmd struct {
	Cmd    string  `json:"cmd"`
	ID     string  `json:"id"` // 请求-响应配对用(查询类命令原样回填到 op_result.id)
	X      float64 `json:"x"`
	Y      float64 `json:"y"`
	X2     float64 `json:"x2"`
	Y2     float64 `json:"y2"`
	Dur    int     `json:"dur"`
	Action int     `json:"action"`
	Text   string  `json:"text"`
	Key    int     `json:"key"`
	Tpl    string  `json:"tpl"`    // findtap: base64 PNG 模板
	Thresh float64 `json:"thresh"` // findtap/yolo: 阈值
	Tap    bool    `json:"tap"`    // findtap: 命中是否点击
	Pkg    string  `json:"pkg"`    // open_app/app_*: 包名
	Path   string  `json:"path"`   // app_install: APK 路径 / 文件路径
	Value  int     `json:"value"`  // set_brightness/set_volume/vibrate: 数值
	Stream int     `json:"stream"` // get_volume/set_volume: 音量流 3=媒体 5=通知 4=闹钟 2=铃声
	On     bool    `json:"on"`     // 开关类(screen 等)
	Sys    bool    `json:"sys"`    // app_list: 是否含系统应用
	Status int     `json:"status"` // set_battery: 电池状态 1没充2充3没插4不充5满
	By     string  `json:"by"`     // ui_click: 选择器类型 text|textContains|desc|id|class
	Val    string  `json:"val"`    // ui_click: 选择器值
	Color  string  `json:"color"`  // find_color: 颜色串 "RRGGBB-偏色|..." / 多点色串
	// 投屏参数(video_start / video_cfg)。0 = 用 agent 启动时的默认值(-bitrate / -vwidth)。
	//
	// 【为什么下发而不是只用启动参数】启动参数是每台机器一个固定值,改一次要改设备上的
	// 启动脚本再重启 agent;而"网络卡了当场降码率"必须能在控制台上随时下发。
	Bitrate int     `json:"bitrate"` // H.264 码率(bps)
	VWidth  int     `json:"vwidth"`  // 编码宽度上限,按设备比例等比缩
	VFps    int     `json:"vfps"`    // 编码帧率(0 = agent 自己的默认值 20)
	Sim     float64 `json:"sim"`     // find_color: 相似度 0.1..1(默认 0.9)
	Dir     int     `json:"dir"`     // find_color: 查找方向 0-3
	Intent  *Intent `json:"intent"`  // start_activity: Intent 规格

	// 投屏模式 + WebRTC 信令(video_start / webrtc_answer / webrtc_ice)。
	Mode string          `json:"mode"` // video_start: "webrtc"=WebRTC 发布;""/"ws"=WS 二进制上传
	SDP  string          `json:"sdp"`  // webrtc_answer: server 的 answer
	ICE  json.RawMessage `json:"ice"`  // webrtc_ice: ICE 候选(webrtc.ICECandidateInit 的 JSON)

	// video_start(mode=webrtc):server 下发的 STUN/TURN —— 手机在封 UDP 的网络下靠 TURN
	// 中继才能连上 SFU。凭证不硬编在 agent,随命令发下来。空则只走直连。
	ICEServers []ICEServer `json:"iceServers"`
}

// ICEServer 和浏览器原生 RTCIceServer 同形(STUN 无需账号;TURN 要 username/credential)。
type ICEServer struct {
	URLs       []string `json:"urls"`
	Username   string   `json:"username"`
	Credential string   `json:"credential"`
}

// Intent 是 start_activity 的 Intent 规格(与 app.IntentOptions 对应)。
type Intent struct {
	Action     string            `json:"action,omitempty"`
	Data       string            `json:"data,omitempty"`
	Mime       string            `json:"mime,omitempty"`
	Pkg        string            `json:"pkg,omitempty"`
	Class      string            `json:"class,omitempty"`
	Categories []string          `json:"cats,omitempty"`
	Extras     map[string]string `json:"extras,omitempty"`
	Flags      []string          `json:"flags,omitempty"`
}

// Publisher 是 WebRTC 发布端的最小接口(实体在 agent/webrtc)。
// 用接口而不是直接依赖 webrtc 包,让薄核心不反向依赖上层(同 VideoSource 的路子)。
type Publisher interface {
	HandleAnswer(sdp string) error
	HandleICE(ice json.RawMessage) error
	WriteSample(chunk []byte, ptsUs int64)
	Close()
}

// Ctx 是命令执行上下文:handler 通过它访问连接、设备信息、视频流。
type Ctx struct {
	Conn  *transport.Conn
	ID    string
	W, H  int
	Video capture.VideoSource
	// Pub 当前 WebRTC 发布端(video_start mode=webrtc 时建;WS 模式为 nil)。
	// 命令按顺序单 worker 执行(见 Session.Run 的 cmds worker),读写它无需加锁。
	Pub Publisher
}

// Handler 是命令处理器。约定:耗时操作(找图/检测/拉起App/滑动/截图)自行 go 开协程,
// 快操作(点击/按键)可直接执行。
type Handler func(ctx *Ctx, c Cmd)

var registry = map[string]Handler{}

// Register 注册命令处理器(各能力在 init() 里调用)。
func Register(name string, h Handler) {
	if _, dup := registry[name]; dup {
		log.Printf("[core] 命令重复注册: %s", name)
	}
	registry[name] = h
}

// ---- 连接方式切换(switch_conn 命令 → main 重连循环消费)----

// switchCh 传"下次连哪个具体地址"(缓冲 1,新的覆盖旧的)。
//
// 【为什么是"一个具体地址",不是"一种偏好"】
// 老实现传的是 adb|lan|wan 这种偏好,由重连循环去【重排整张端点表】。那张表是长期变量,
// 每次切换都把它永久改一次,而且会累积:
//
//	切 WiFi → LAN 排最前;再切公网 → 公网插最前、LAN 还留在第二
//	→ 公网一掉线立刻跑回 LAN(而不是重试公网)
//
// 也就是"切换的结果取决于你之前切过什么" —— 用户实测到的就是这个。
// 现在:kind→地址在命令层解析好,这里只传地址;重连循环【只连它】,
// 连不上就如实报错并退回原表(表本身一个字节都不改)。
var switchCh = make(chan string, 1)

// RequestSwitch 由 switch_conn 命令处理器调用:记下要连的【具体地址】,
// 并关闭当前连接 → 触发 Run() 读循环报错返回 → 外层重连循环去连它。
//
// 调用方注意:关连接之后回执就发不出去了,所以【先回执、再调这个】。
func RequestSwitch(ctx *Ctx, url string) {
	select { // 清掉未消费的旧请求
	case <-switchCh:
	default:
	}
	select {
	case switchCh <- url:
	default:
	}
	log.Printf("[conn] 切换连接:只连 %s(先断开当前连接)", url)
	if ctx != nil && ctx.Conn != nil {
		ctx.Conn.Close()
	}
}

// TakeSwitch 由 main 重连循环非阻塞取一次切换请求;无则返回 ""。
func TakeSwitch() string {
	select {
	case v := <-switchCh:
		return v
	default:
		return ""
	}
}

// ---- 连接状态(供 -heartbeat 状态文件上报给无 root APK 壳显示真实运行/连接态)----

var (
	connMu sync.Mutex
	connUp bool
	connEP string
)

// SetConnected 记录当前与服务端的连接状态(会话连上/断开时调用)。
func SetConnected(up bool, endpoint string) {
	connMu.Lock()
	connUp, connEP = up, endpoint
	connMu.Unlock()
}

// Connected 返回当前是否已连上服务端 + 连到的端点。
func Connected() (bool, string) {
	connMu.Lock()
	defer connMu.Unlock()
	return connUp, connEP
}

// ---- 服务端上报的可达端点(B 方案:免在 APK 写死 IP)----
// agent 先经任意方式连上(如 adb reverse),服务端注册后把自己的局域网地址下发过来
// (server_endpoints 命令),这里记下并持久化到二进制同目录。拔 USB / 重启后,main 重连
// 循环把这些学到的 LAN 端点并进列表 —— 服务端 IP 变了下次注册自动上报,全程不用手配。

var (
	learnedMu sync.Mutex
	learned   []string
)

// EndpointsDir 端点文件的存放目录,由 main 注入(通常 = -heartbeat 文件所在目录,
// 即 APK 壳的外部私有目录)。为空则退回二进制同目录。
//
// 为什么要能改:默认落在 /data/local/tmp —— 那是 shell 私有目录,root 跑过一次会把
// agent_endpoints.txt 留成 600 root:root,之后以 shell uid 跑就读不了也写不了,
// 已学到的 LAN 端点每次重启凭空消失(实测踩过)。写到 app 外部私有目录就没这个死结。
var EndpointsDir string

func endpointsFile() string {
	if EndpointsDir != "" {
		return filepath.Join(EndpointsDir, "agent_endpoints.txt")
	}
	if exe, err := os.Executable(); err == nil {
		return filepath.Join(filepath.Dir(exe), "agent_endpoints.txt")
	}
	return "agent_endpoints.txt"
}

// AddLearnedEndpoints 记录服务端下发的可达端点(保序去重)并持久化。由 server_endpoints 命令调用。
func AddLearnedEndpoints(eps []string) {
	learnedMu.Lock()
	changed := false
	for _, e := range eps {
		if e = strings.TrimSpace(e); e == "" {
			continue
		}
		dup := false
		for _, x := range learned {
			if x == e {
				dup = true
				break
			}
		}
		if !dup {
			learned = append(learned, e)
			changed = true
		}
	}
	snap := append([]string(nil), learned...)
	learnedMu.Unlock()
	if changed {
		log.Printf("[conn] 记下服务端可达端点: %v", snap)
		// 必须报错:root 跑过一次会把该文件留成 600 root:root,之后以 shell uid 跑就写不进去。
		// 原来这里静默吞掉,现象是"学到的 LAN 端点重启后凭空消失",极难查。
		if err := os.WriteFile(endpointsFile(), []byte(strings.Join(snap, "\n")), 0644); err != nil {
			log.Printf("[conn] 持久化端点失败(重启后将丢失已学到的地址): %v", err)
		}
	}
}

// Learned 返回已学到的端点快照(main 重连循环并进端点表)。
func Learned() []string {
	learnedMu.Lock()
	defer learnedMu.Unlock()
	return append([]string(nil), learned...)
}

// LoadPersistedEndpoints 启动时读回上次学到的端点(重启且没插 USB 也能直接连 LAN),并回填内存。
func LoadPersistedEndpoints() []string {
	b, err := os.ReadFile(endpointsFile())
	if err != nil {
		if !os.IsNotExist(err) { // 文件不存在是正常的(首次跑);读不动才是问题,别再静默
			log.Printf("[conn] 读端点文件失败(本次只用命令行给的端点): %v", err)
		}
		return nil
	}
	var out []string
	for _, l := range strings.Split(string(b), "\n") {
		if l = strings.TrimSpace(l); l != "" {
			out = append(out, l)
		}
	}
	learnedMu.Lock()
	learned = append([]string(nil), out...)
	learnedMu.Unlock()
	return out
}

// Session 是一次 agent 会话(连一次服务端)。可在断线重连循环里重复 Run。
type Session struct {
	Server   string
	ID, Name string
	W, H     int
	video    capture.VideoSource
}

// NewSession 建会话,自动补全 id(序列号)/name(机型)。
func NewSession(server, id, name string, w, h int) *Session {
	if id == "" {
		id = device.Serial()
	}
	if name == "" {
		name = device.Model() + " (" + id + ")"
	}
	return &Session{Server: server, ID: id, Name: name, W: w, H: h, video: capture.NewVideoSource()}
}

// Run 连接服务端 → 注册 → 起心跳/缩略图 → 进读循环分发命令。断开返回错误。
func (s *Session) Run() error {
	conn, err := transport.Dial(s.Server)
	if err != nil {
		return err
	}
	defer conn.Close()
	defer s.video.Stop()

	if err := conn.WriteJSON(map[string]any{
		"type": "register", "deviceId": s.ID, "name": s.Name,
		"model": device.Model(), "w": s.W, "h": s.H,
		"androidVer": device.AndroidVersion(),
	}); err != nil {
		return err
	}
	log.Printf("已连接并注册: %s", s.ID)
	SetConnected(true, s.Server)        // 供 APK 壳读状态文件显示"连到 X"
	defer SetConnected(false, s.Server) // 断开即清

	// 自更新落定点:走到这儿意味着新内核不只是起来了,还能连上服务端并完成注册 ——
	// 这才算"更新成功"。在此之前 pending 标记一直挂着,下次启动会自动回滚。
	//
	// 判据必须是"连上服务端"而不是"进程没崩":进程活着但连不上的设备等于失联,
	// 那种状态下你连推回滚指令的通道都没有,只能靠它自己退回去。
	if OnUpdateConfirmed != nil {
		OnUpdateConfirmed()
	}

	stop := make(chan struct{})
	defer close(stop)
	// WS 应用层 ping/pong:保活链路(挡 NAT/frp 空闲回收)+ 让半开连接能被读超时发现并重连。
	// 和下面 heartbeat(送 battery/fgApp 业务数据)并存:ping 管连接活性,heartbeat 管数据。
	stopPing := conn.StartHeartbeat()
	defer stopPing()
	go s.heartbeat(conn, stop)
	go s.thumbnail(conn, stop)

	ctx := &Ctx{Conn: conn, ID: s.ID, W: s.W, H: s.H, Video: s.video}

	// 命令 worker:读循环只解析入队,worker 顺序执行 —— 慢命令(如 input text)不再卡住读循环,
	// 且保持命令顺序(touch down/move/up 不会乱序;耗时命令的 handler 自己 go 开协程)。
	cmds := make(chan Cmd, 64)
	go func() {
		for c := range cmds {
			dispatch(ctx, c)
		}
	}()
	defer close(cmds)

	for {
		data, err := conn.ReadText()
		if err != nil {
			return err
		}
		if data == nil {
			continue
		}
		var c Cmd
		if json.Unmarshal(data, &c) != nil {
			continue
		}
		cmds <- c
	}
}

func dispatch(ctx *Ctx, c Cmd) {
	if h := registry[c.Cmd]; h != nil {
		h(ctx, c)
		return
	}
	log.Printf("未知命令: %s", c.Cmd)
}

// ForegroundApp 取当前前台应用包名。由 main 注入(核心不直接依赖能力包,同 capture.LiveGrab 的做法)。
// 心跳每 5s 上报一次:编排/LLM 据此知道"现在在哪个 App",
// 也是"打开 X"这类任务唯一能【客观】验收的依据(否则只能听模型自称完成)。
// OnUpdateConfirmed 在成功连上服务端并注册后调用一次(由 main 注入)。
// core 不该知道"自更新"这回事,所以用回调注入而不是直接 import selfupdate ——
// 那会让薄核心反过来依赖上层能力包。
var OnUpdateConfirmed func()

var ForegroundApp func() string

// OnScreenSize 每次心跳把【当前】屏幕尺寸报给上层(由 main 注入,实际是 motion.SetScreen)。
//
// 屏幕尺寸不是常量:竖屏 1440×3200 转横屏后是 3200×1440。而它原来只在 agent 启动时
// 读一次就一路用到底 —— 打开强制横屏的 App 后,归一化坐标仍按竖屏换算,
// (0.5,0.1) 会落到完全不同的像素上,表现为"点不中"。
//
// 用回调注入而不是让 core import motion:core 是薄核心,不该反过来依赖能力包
// (和上面 OnUpdateConfirmed 同样的理由)。
var OnScreenSize func(w, h int)

func (s *Session) heartbeat(conn *transport.Conn, stop <-chan struct{}) {
	t := time.NewTicker(5 * time.Second)
	defer t.Stop()
	for {
		select {
		case <-stop:
			return
		case <-t.C:
			fg := ""
			if ForegroundApp != nil {
				fg = ForegroundApp()
			}
			// 搭心跳的车刷新屏幕尺寸:旋转是低频事件,不值得给每次点击加一次
			// shell 往返(`wm size` 几十毫秒,而点击是最高频操作)。
			if OnScreenSize != nil {
				if w, h := device.CurrentSize(); w > 0 && h > 0 {
					OnScreenSize(w, h)
				}
			}
			_ = conn.WriteJSON(map[string]any{"type": "heartbeat", "battery": device.Battery(), "fgApp": fg})
		}
	}
}

func (s *Session) thumbnail(conn *transport.Conn, stop <-chan struct{}) {
	t := time.NewTicker(3 * time.Second)
	defer t.Stop()
	for {
		select {
		case <-stop:
			return
		case <-t.C:
			if s.video.Running() {
				continue
			}
			if jpg := capture.Thumbnail(240, 45); jpg != nil {
				_ = conn.WriteBinary(transport.BinThumbnail, jpg)
			}
		}
	}
}

// VideoSize 计算编码分辨率(长边限 target,偶数对齐)。供 video_start 用。
func VideoSize(w, h, target int) string {
	sw, sh := w, h
	if sw > target {
		sh = sh * target / sw
		sw = target
	}
	sw -= sw % 2
	sh -= sh % 2
	return fmt.Sprintf("%dx%d", sw, sh)
}
