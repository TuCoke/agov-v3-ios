// Package core 是 agent 的薄核心(仿 AutoGo:核心只管连接与分发,不认识具体命令)。
// 分层:能力包(motion/images/...)纯净不依赖 core;commands 层把"命令名→能力调用"
// 注册进来;main 只做装配。加新命令 = 在 commands 里 Register,core 与 main 不用动。
package core

import (
	"encoding/json"
	"fmt"
	"log"
	"time"

	"autogov1/agent/capture"
	"autogov1/agent/device"
	"autogov1/agent/transport"
)

// Cmd 是服务端下发的命令载荷(各字段按需使用)。
type Cmd struct {
	Cmd    string  `json:"cmd"`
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
	Pkg    string  `json:"pkg"`    // open_app: 包名
	By     string  `json:"by"`     // ui_click: 选择器类型 text|textContains|desc|id|class
	Val    string  `json:"val"`    // ui_click: 选择器值
	Intent *Intent `json:"intent"` // start_activity: Intent 规格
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

// Ctx 是命令执行上下文:handler 通过它访问连接、设备信息、视频流。
type Ctx struct {
	Conn  *transport.Conn
	ID    string
	W, H  int
	Video *capture.H264Stream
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

// Session 是一次 agent 会话(连一次服务端)。可在断线重连循环里重复 Run。
type Session struct {
	Server   string
	ID, Name string
	W, H     int
	video    *capture.H264Stream
}

// NewSession 建会话,自动补全 id(序列号)/name(机型)。
func NewSession(server, id, name string, w, h int) *Session {
	if id == "" {
		id = device.Serial()
	}
	if name == "" {
		name = device.Model() + " (" + id + ")"
	}
	return &Session{Server: server, ID: id, Name: name, W: w, H: h, video: &capture.H264Stream{}}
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

	stop := make(chan struct{})
	defer close(stop)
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

func (s *Session) heartbeat(conn *transport.Conn, stop <-chan struct{}) {
	t := time.NewTicker(5 * time.Second)
	defer t.Stop()
	for {
		select {
		case <-stop:
			return
		case <-t.C:
			_ = conn.WriteJSON(map[string]any{"type": "heartbeat", "battery": device.Battery(), "fgApp": ""})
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
