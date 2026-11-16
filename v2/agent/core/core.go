// Package core 是 agent 的薄核心(仿 AutoGo:核心只管连接与分发,不认识具体命令)。
// 分层:能力包(motion/images/...)纯净不依赖 core;commands 层把"命令名→能力调用"
// 注册进来;main 只做装配。加新命令 = 在 commands 里 Register,core 与 main 不用动。
package core

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"autogov1/v2/agent/inference"
	"autogov1/v2/agent/transport"
	"autogov1/v2/protocol"
	"autogov1/v2/sdk/capture"
	"autogov1/v2/sdk/device"
)

// Publisher 是 WebRTC 发布端的最小接口(实体在 agent/webrtc)。
// 用接口而不是直接依赖 webrtc 包,让薄核心不反向依赖上层(同 VideoSource 的路子)。
type Publisher interface {
	HandleAnswer(sdp string) error
	HandleICE(ice json.RawMessage) error
	WriteSample(chunk []byte, ptsUs int64)
	Close()
	// Samples 返回已送进 track 的帧数,用于判断连上了却一帧没出(静止画面会这样)。
	Samples() int64
}

// Ctx 是命令执行上下文:handler 通过它访问连接、设备信息、视频流。
type Ctx struct {
	Inference *inference.Engine
	Context   context.Context
	complete  func(string, bool, string, any)
	workers   *sync.WaitGroup
	Conn      *transport.Conn
	ID        string
	W, H      int
	Video     capture.VideoSource
	// Pub 当前 WebRTC 发布端(video_start mode=webrtc 时建;WS 模式为 nil)。
	// 仅媒体通道访问；业务和观察使用各自 Ctx，不能并发替换发布端。
	Pub Publisher
}

// Handler 是命令处理器。耗时动作必须通过 core.Go 开协程并回执，执行队列会等待处理器实际退出；
// 快操作(点击/按键)可直接执行。
type Handler func(ctx *Ctx, c Cmd)

var registry = map[string]Handler{}

// Register 注册命令处理器(各能力在 init() 里调用)。
func Register(name string, h Handler) {
	if name == "" || h == nil {
		panic("命令注册缺少名称或处理器")
	}
	if _, dup := registry[name]; dup {
		panic("命令重复注册: " + name)
	}
	registry[name] = h
}

// Replace 只供启动装配显式替换已注册实现，避免普通注册悄悄覆盖另一个能力。
func Replace(name string, h Handler) {
	if registry[name] == nil || h == nil {
		panic("替换命令不存在或处理器无效: " + name)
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
// 为什么要能改:默认落在 /data/local/tmp/autogov2 —— 那是 shell 私有目录,root 跑过一次会把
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
	RequireFence bool // 云端会话要求持久写入栅栏；单机内核使用独立本地串行控制
	Server       string
	ID, Name     string
	W, H         int
	video        capture.VideoSource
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
	journal, err := executionJournal()
	if err != nil {
		return fmt.Errorf("设备执行日志不可用: %w", err)
	}
	sessionCtx, cancelSession := context.WithCancel(context.Background())
	defer cancelSession()
	sessionID := "as" + rand.Text()
	conn, err := transport.Dial(s.Server)
	if err != nil {
		return err
	}
	defer conn.Close()
	defer s.video.Stop()

	features := []string{protocol.ActionAcknowledgmentV1, protocol.CommandJournalV1, protocol.RegistrationAckV1}
	var kernelIdentity *protocol.KernelIdentity
	if KernelIdentity != nil {
		identity := KernelIdentity()
		if identity.SHA256 != "" {
			kernelIdentity = &identity
			features = append(features, protocol.KernelIdentityV1)
		}
	}
	if s.RequireFence {
		features = append(features, protocol.CommandFenceV1)
	}
	if err := conn.WriteJSON(map[string]any{
		"type": "register", "deviceId": s.ID, "name": s.Name,
		"model": device.Model(), "w": s.W, "h": s.H,
		"androidVer": device.AndroidVersion(),
		"features":   features,
		"sessionId":  sessionID,
		"commands":   registeredCommands(),
		"kernel":     kernelIdentity,
	}); err != nil {
		return err
	}
	// 写出 register 不等于服务端已接受，只有绑定本次会话的确认才能清除回滚标记。
	acknowledgement, err := conn.ReadRegistration(15 * time.Second)
	if err != nil {
		return fmt.Errorf("注册确认失败: %w", err)
	}
	var ack protocol.RegistrationAck
	if json.Unmarshal(acknowledgement, &ack) != nil || ack.Type != "register_ack" || ack.DeviceID != s.ID || ack.SessionID != sessionID {
		return fmt.Errorf("注册确认身份或连接代次无效")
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

	ctx := &Ctx{Inference: inference.New(), Context: sessionCtx, Conn: conn, ID: s.ID, W: s.W, H: s.H, Video: s.video}
	mediaCtx := *ctx
	expired := func(c Cmd) {
		if c.ID != "" {
			ctx.Reply(c.ID, false, "排队请求已过期，未执行", nil)
		}
	}
	media := newCommandLane(sessionCtx, 128, 0, func(c Cmd) { executeAuxiliary(&mediaCtx, c) }, expired)
	observation := newCommandLane(sessionCtx, 8, 5*time.Second, func(c Cmd) {
		local := *ctx
		queryCtx, cancel := context.WithTimeout(sessionCtx, 15*time.Second)
		defer cancel()
		local.Context = queryCtx
		executeAuxiliary(&local, c)
	}, expired)
	modelLane := newCommandLane(sessionCtx, 1, 5*time.Second, func(c Cmd) {
		local := *ctx
		task, done := context.WithTimeout(sessionCtx, 120*time.Second)
		defer done()
		local.Context = task
		executeAuxiliary(&local, c)
	}, expired)
	defer func() { cancelSession(); <-modelLane.done }()
	pressed := false
	input := newCommandLane(sessionCtx, 64, 500*time.Millisecond, func(c Cmd) {
		// 旧原生动作尚未结束时不能与它重叠，也不能等待后再补发过期触摸。
		if !acquireRealtime(sessionCtx) {
			cancelSession()
			conn.Close()
			return
		}
		defer actionSerial.Unlock()
		defer func() {
			if recover() != nil {
				log.Printf("[输入通道] 注入异常，结束当前会话")
				cancelSession()
				conn.Close()
			}
		}()
		if sessionCtx.Err() != nil {
			return
		}
		if c.Action != 1 {
			pressed = true
		}
		dispatch(ctx, c)
		pressed = c.Action != 1
	}, func(c Cmd) {
		// 不补发迟到的按下/移动。结束连接后在清理中抬起，防止幽灵触摸。
		cancelSession()
		conn.Close()
	})
	defer func() {
		cancelSession()
		conn.Close()
		<-input.done
		if pressed {
			actionSerial.Lock()
			dispatch(ctx, Cmd{Cmd: "touch", Action: 1})
			actionSerial.Unlock()
		}
		<-media.done
		<-observation.done
		if mediaCtx.Pub != nil {
			mediaCtx.Pub.Close()
		}
	}()

	// 命令 worker:读循环只解析入队,worker 顺序执行 —— 慢命令(如 input text)不再卡住读循环,
	// 且保持命令顺序(touch down/move/up 不会乱序;耗时命令的 handler 自己 go 开协程)。
	cmds := make(chan Cmd, 64)
	actionsDone := make(chan struct{})
	go func() {
		defer close(actionsDone)
		for c := range cmds {
			executeRecorded(ctx, journal, c)
		}
	}()
	defer func() { cancelSession(); close(cmds); <-actionsDone }()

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
		if err := protocol.ValidateCommand(c); err != nil {
			writeReceipt(ctx, protocol.CommandReceipt{ID: c.ID, State: "rejected", Msg: err.Error()})
			continue
		}
		if c.SessionID != "" && c.SessionID != sessionID {
			writeReceipt(ctx, protocol.CommandReceipt{ID: c.ID, State: "rejected", Msg: "连接代次已失效"})
			continue
		}
		if c.Cmd == "command_result" || c.Cmd == "command_cancel" {
			if c.SessionID != sessionID {
				writeReceipt(ctx, protocol.CommandReceipt{ID: c.ID, State: "rejected", Msg: "缺少当前连接代次"})
				continue
			}
			if c.Cmd == "command_cancel" && strings.HasPrefix(c.RequestID, "model") {
				ctx.Inference.Cancel(c.RequestID)
				writeReceipt(ctx, protocol.CommandReceipt{ID: c.ID, State: "returned", OK: true})
				continue
			}
			var receipt protocol.CommandReceipt
			if c.Cmd == "command_cancel" {
				receipt, err = journal.Cancel(c.RequestID)
			} else {
				receipt, err = journal.Result(c.RequestID)
			}
			if err != nil {
				writeReceipt(ctx, protocol.CommandReceipt{ID: c.ID, State: "rejected", Msg: "原请求不存在或记录不可读"})
			} else {
				writeReceipt(ctx, protocol.CommandReceipt{ID: c.ID, State: "returned", OK: true, Data: receipt})
			}
			continue
		}
		if c.Cmd == protocol.DeviceInferenceCommand {
			if !modelLane.offer(c) {
				expired(c)
			}
			continue
		}
		if mediaCommand(c) {
			if !media.offer(c) {
				return laneFull("媒体")
			}
			continue
		}
		if protocol.IsObservation(c) || c.Cmd == "screenshot" || c.Cmd == "snap" {
			if !observation.offer(c) {
				expired(c)
			}
			continue
		}
		if protocol.IsControlSignal(c.Cmd) {
			dispatch(ctx, c) // 仅保留轻量端点更新，不执行投屏或查询。
			continue
		}
		// 实时输入帧(手势流):没有请求标识就是"手现在在哪"的连续采样,
		// 直接分发,不写回执、不进动作队列。带标识的说明是一次受控动作
		// (工具/MCP 调 device.touch),仍走下面的完整回执路径。
		//
		// 连接代次仍然要校验:旧连接的触摸帧不能进新会话,否则重连瞬间
		// 会把"按下"打到新会话里,没人再发"抬起"。
		if protocol.IsInputFrame(c) && c.ID == "" {
			if c.SessionID != sessionID {
				writeReceipt(ctx, protocol.CommandReceipt{ID: c.ID, State: "rejected", Msg: "输入帧连接代次过期"})
				continue
			}
			if !input.offer(c) {
				return laneFull("实时输入")
			}
			continue
		}
		if c.ID == "" || c.SessionID != sessionID {
			writeReceipt(ctx, protocol.CommandReceipt{ID: c.ID, State: "rejected", Msg: "动作必须携带请求标识和当前连接代次"})
			continue
		}
		if s.RequireFence && c.Fence <= 0 && c.Cmd != "ime_off" {
			writeReceipt(ctx, protocol.CommandReceipt{ID: c.ID, State: "rejected", Msg: "设备写命令缺少持久栅栏"})
			continue
		}
		if registry[c.Cmd] == nil {
			writeReceipt(ctx, protocol.CommandReceipt{ID: c.ID, State: "rejected", Msg: "设备不支持此命令"})
			continue
		}
		receipt, fresh, reserveErr := journal.Reserve(c)
		if reserveErr != nil {
			writeReceipt(ctx, protocol.CommandReceipt{ID: c.ID, State: "unknown", Msg: "设备执行日志预约失败，未启动新动作"})
			continue
		}
		if !fresh {
			writeReceipt(ctx, receipt)
			continue
		}
		select {
		case cmds <- c:
		default:
			receipt, _ = journal.Cancel(c.ID)
			writeReceipt(ctx, receipt)
		}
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

// KernelIdentity 在启动装配阶段注入，返回实际运行二进制的身份而非磁盘待启动版本。
var KernelIdentity func() protocol.KernelIdentity
