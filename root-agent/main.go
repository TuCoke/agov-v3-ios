// root-agent —— 纯 root 版设备端 agent(不依赖 AutoGo/插件)。
// 由 Magisk 模块开机以 root 拉起:视频用本地 screenrecord(H.264),
// 输入用 root 下的 input 注入(绕过小米 INJECT_EVENTS 限制),截图用 screencap。
// 连到 WS 服务端 /agent,复用现有 server + 网页。
package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"io"
	"log"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

const (
	BinVideo      byte = 0x00
	BinThumbnail  byte = 0x01
	BinScreenshot byte = 0x02 // 按需全屏截图(自动化识别用)
)

const defaultServer = "ws://127.0.0.1:9091/agent"

type Agent struct {
	server        string
	id            string
	name          string
	width, height int

	mu       sync.Mutex
	conn     *websocket.Conn
	writeMu  sync.Mutex
	encoding bool
	videoCmd *exec.Cmd

	inj *Injector // 低延迟 /dev/input 注入器(nil 则回退 input 命令)

	downX, downY int
	downT        time.Time
}

func main() {
	def := defaultServer
	if env := os.Getenv("AGENT_SERVER"); env != "" {
		def = env
	}
	server := flag.String("server", def, "服务端 /agent 端点")
	id := flag.String("id", "", "设备ID(默认取序列号)")
	name := flag.String("name", "", "设备备注名")
	flag.Parse()

	a := &Agent{server: *server, id: *id, name: *name}
	a.width, a.height = a.deviceSize()
	if a.id == "" {
		a.id = a.serial()
	}
	if a.name == "" {
		a.name = a.model() + " (" + a.id + ")"
	}

	// 保持屏幕常亮,避免灭屏 screenrecord 报 INVALID_LAYER_STACK
	// svc 是 shell 脚本,必须走 sh -c
	_ = exec.Command("sh", "-c", "svc power stayon true").Run()

	// 低延迟触控:直写 /dev/input(取代 683ms 的 input 命令)
	a.inj = openInjector()
	if a.inj != nil {
		log.Printf("触控注入器就绪: %s (%dx%d)", "/dev/input", a.inj.maxX, a.inj.maxY)
	} else {
		log.Printf("警告:未找到触摸屏设备,回退 input 命令(高延迟)")
	}

	log.Printf("root-agent 启动: %s %dx%d -> %s", a.name, a.width, a.height, a.server)

	for {
		if err := a.run(); err != nil {
			log.Printf("连接断开: %v, 3s 后重连", err)
		}
		a.stopVideo()
		time.Sleep(3 * time.Second)
	}
}

// ---------- 本地命令(进程以 root 运行,故 input/screenrecord 均有权限)----------

// out 统一用 sh -c 执行:/system/bin 下的 input/svc/wm/am/pm 其实是 shell 脚本,
// Go 直接 exec 会报 "exec format error";走 sh -c 脚本和二进制都能跑。
func out(name string, args ...string) (string, error) {
	cmd := name
	if len(args) > 0 {
		cmd = name + " " + strings.Join(args, " ")
	}
	b, err := exec.Command("sh", "-c", cmd).Output()
	return string(b), err
}

func (a *Agent) deviceSize() (int, int) {
	s, _ := out("wm", "size")
	w, h := 1080, 1920
	for _, line := range strings.Split(s, "\n") {
		if i := strings.Index(line, "size:"); i >= 0 {
			if x := strings.Split(strings.TrimSpace(line[i+5:]), "x"); len(x) == 2 {
				if pw, e1 := strconv.Atoi(strings.TrimSpace(x[0])); e1 == nil {
					if ph, e2 := strconv.Atoi(strings.TrimSpace(x[1])); e2 == nil {
						w, h = pw, ph
					}
				}
			}
		}
	}
	return w, h
}

func (a *Agent) serial() string {
	s, _ := out("getprop", "ro.serialno")
	if v := strings.TrimSpace(s); v != "" {
		return v
	}
	return "root-device"
}

func (a *Agent) model() string {
	s, _ := out("getprop", "ro.product.model")
	if v := strings.TrimSpace(s); v != "" {
		return v
	}
	return "Android"
}

func (a *Agent) battery() int {
	s, _ := out("dumpsys", "battery")
	for _, line := range strings.Split(s, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "level:") {
			if v, err := strconv.Atoi(strings.TrimSpace(strings.TrimPrefix(line, "level:"))); err == nil {
				return v
			}
		}
	}
	return 0
}

// ---------- WS ----------

func (a *Agent) run() error {
	conn, _, err := websocket.DefaultDialer.Dial(a.server, nil)
	if err != nil {
		return err
	}
	a.mu.Lock()
	a.conn = conn
	a.mu.Unlock()
	defer conn.Close()

	if err := a.writeJSON(map[string]any{
		"type": "register", "deviceId": a.id, "name": a.name,
		"model": a.model(), "w": a.width, "h": a.height,
	}); err != nil {
		return err
	}
	log.Printf("已连接并注册: %s", a.id)

	stop := make(chan struct{})
	defer close(stop)
	go a.heartbeatLoop(stop)
	go a.thumbnailLoop(stop)

	for {
		mt, data, err := conn.ReadMessage()
		if err != nil {
			return err
		}
		if mt != websocket.TextMessage {
			continue
		}
		var c struct {
			Cmd    string  `json:"cmd"`
			X      float64 `json:"x"`
			Y      float64 `json:"y"`
			X2     float64 `json:"x2"`
			Y2     float64 `json:"y2"`
			Dur    int     `json:"dur"`
			Action int     `json:"action"`
			Text   string  `json:"text"`
			Key    int     `json:"key"`
		}
		if json.Unmarshal(data, &c) != nil {
			continue
		}
		a.handleCmd(c.Cmd, c.X, c.Y, c.X2, c.Y2, c.Dur, c.Action, c.Text, c.Key)
	}
}

func (a *Agent) writeJSON(v any) error {
	data, _ := json.Marshal(v)
	return a.writeRaw(websocket.TextMessage, data)
}

func (a *Agent) sendBinary(typ byte, payload []byte) {
	buf := make([]byte, 1+len(payload))
	buf[0] = typ
	copy(buf[1:], payload)
	if err := a.writeRaw(websocket.BinaryMessage, buf); err != nil && typ == BinVideo {
		log.Printf("[diag] 视频写入失败: %v", err)
	}
}

func (a *Agent) writeRaw(mt int, data []byte) error {
	a.mu.Lock()
	conn := a.conn
	a.mu.Unlock()
	if conn == nil {
		return websocket.ErrCloseSent
	}
	a.writeMu.Lock()
	defer a.writeMu.Unlock()
	return conn.WriteMessage(mt, data)
}

// ---------- 命令执行(root 下 input 注入,无 INJECT_EVENTS 限制)----------

func (a *Agent) handleCmd(cmd string, x, y, x2, y2 float64, dur, action int, text string, key int) {
	switch cmd {
	case "video_start":
		a.startVideo()
	case "video_stop":
		a.stopVideo()

	case "touch":
		// 低延迟:直写 /dev/input,真实 down/move/up 连续跟手
		if a.inj != nil {
			switch action {
			case 0:
				a.inj.TouchDown(x, y)
			case 2:
				a.inj.TouchMove(x, y)
			case 1:
				a.inj.TouchUp()
			}
		} else {
			a.touchFallback(x, y, action)
		}
	case "tap":
		if a.inj != nil {
			a.inj.Tap(x, y)
		} else {
			a.input("tap", itoa(int(x*float64(a.width))), itoa(int(y*float64(a.height))))
		}
	case "swipe":
		if a.inj != nil {
			go a.inj.Swipe(x, y, x2, y2, dur) // 异步,避免阻塞读循环
		} else {
			d := dur
			if d <= 0 {
				d = 200
			}
			a.input("swipe", itoa(int(x*float64(a.width))), itoa(int(y*float64(a.height))),
				itoa(int(x2*float64(a.width))), itoa(int(y2*float64(a.height))), itoa(d))
		}

	case "key":
		a.input("keyevent", itoa(key)) // 按键不频繁,input 命令即可
	case "text":
		a.input("text", strings.ReplaceAll(text, " ", "%s"))
	case "wake":
		_, _ = out("svc", "power", "stayon", "true") // 唤醒并常亮(免 INJECT_EVENTS)
	case "sleep":
		_, _ = out("svc", "power", "stayon", "false")

	case "screenshot":
		go a.sendScreenshot() // 按需高清截图(自动化识别用)

	default:
		log.Printf("未知命令: %s", cmd)
	}
}

// sendScreenshot 抓一张较高清晰度的截图([0x02]),供服务端识别用。
func (a *Agent) sendScreenshot() {
	if png, err := exec.Command("sh", "-c", "screencap -p").Output(); err == nil && len(png) > 0 {
		if jpg := downscaleJPEG(png, 720, 75); jpg != nil {
			a.sendBinary(BinScreenshot, jpg)
		}
	}
}

// touchFallback 无注入器时用 input 命令还原 tap/swipe(高延迟兜底)。
func (a *Agent) touchFallback(x, y float64, action int) {
	px, py := int(x*float64(a.width)), int(y*float64(a.height))
	switch action {
	case 0:
		a.downX, a.downY, a.downT = px, py, time.Now()
	case 1:
		dx, dy := px-a.downX, py-a.downY
		if dx*dx+dy*dy < 25*25 {
			a.input("tap", itoa(a.downX), itoa(a.downY))
		} else {
			ms := int(time.Since(a.downT) / time.Millisecond)
			if ms < 50 {
				ms = 200
			}
			a.input("swipe", itoa(a.downX), itoa(a.downY), itoa(px), itoa(py), itoa(ms))
		}
	}
}

func itoa(v int) string { return strconv.Itoa(v) }

func (a *Agent) input(args ...string) {
	if _, err := out("input", args...); err != nil {
		log.Printf("input %v 失败: %v", args, err)
	}
}

// ---------- 投屏:本地 screenrecord H.264 ----------

func (a *Agent) startVideo() {
	a.mu.Lock()
	if a.encoding {
		a.mu.Unlock()
		return
	}
	a.encoding = true
	a.mu.Unlock()
	log.Printf("开始投屏(screenrecord H.264)")
	go a.videoLoop()
}

func (a *Agent) stopVideo() {
	a.mu.Lock()
	a.encoding = false
	cmd := a.videoCmd
	a.videoCmd = nil
	a.mu.Unlock()
	if cmd != nil && cmd.Process != nil {
		_ = cmd.Process.Kill()
	}
}

func (a *Agent) isEncoding() bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.encoding
}

func (a *Agent) videoLoop() {
	sw, sh := a.width, a.height
	if sw > 720 {
		sh = sh * 720 / sw
		sw = 720
	}
	sw -= sw % 2
	sh -= sh % 2
	size := fmt.Sprintf("%dx%d", sw, sh)

	for a.isEncoding() {
		cmd := exec.Command("/system/bin/screenrecord",
			"--output-format=h264", "--size", size, "--bit-rate", "6000000",
			"--time-limit", "180", "-")
		stdout, err := cmd.StdoutPipe()
		if err != nil {
			log.Printf("screenrecord 管道失败: %v", err)
			return
		}
		if err := cmd.Start(); err != nil {
			log.Printf("screenrecord 启动失败: %v", err)
			return
		}
		a.mu.Lock()
		a.videoCmd = cmd
		a.mu.Unlock()
		a.pumpH264(stdout)
		_ = cmd.Wait()
	}
}

func (a *Agent) pumpH264(r io.Reader) {
	// 读取放到独立 goroutine,主循环用 select 兼顾"有新数据就切边界发送"
	// 和"空闲就刷新扣留的最后一个 NAL"。后者解决静止画面 IDR 被永久扣住导致黑屏。
	dataCh := make(chan []byte, 64)
	done := make(chan struct{})
	go func() {
		br := bufio.NewReaderSize(r, 1<<20)
		tmp := make([]byte, 64*1024)
		for {
			n, err := br.Read(tmp)
			if n > 0 {
				c := make([]byte, n)
				copy(c, tmp[:n])
				select {
				case dataCh <- c:
				case <-done:
					return
				}
			}
			if err != nil {
				close(dataCh)
				return
			}
		}
	}()
	defer close(done)

	buf := make([]byte, 0, 1<<20)
	started := false
	lastData := time.Now()
	idle := time.NewTicker(50 * time.Millisecond)
	defer idle.Stop()

	for a.isEncoding() {
		select {
		case c, ok := <-dataCh:
			if !ok {
				return // screenrecord 结束(EOF)
			}
			lastData = time.Now()
			buf = append(buf, c...)
			if !started {
				if i := firstStartCode(buf); i >= 0 {
					buf = buf[i:]
					started = true
				} else if len(buf) > 1<<20 {
					buf = buf[:0]
				}
			}
			if started {
				if b := lastBoundary(buf); b > 0 {
					a.sendBinary(BinVideo, buf[:b])
					rem := make([]byte, len(buf)-b)
					copy(rem, buf[b:])
					buf = rem
				}
			}
		case <-idle.C:
			// 确实空闲(100ms 没有新数据):screenrecord 已停止吐数据,
			// 扣留的最后一个 NAL 已写完整,刷出去。否则静止画面的首个 IDR
			// 会一直卡在 buf 里发不出,网页永远黑屏。
			if started && len(buf) > 4 && time.Since(lastData) >= 100*time.Millisecond {
				a.sendBinary(BinVideo, buf)
				buf = buf[:0]
			}
		}
	}
}

func findSC(b []byte, from int) int {
	for i := from; i+2 < len(b); i++ {
		if b[i] == 0 && b[i+1] == 0 && b[i+2] == 1 {
			return i
		}
	}
	return -1
}
func firstStartCode(b []byte) int {
	i := findSC(b, 0)
	if i < 0 {
		return -1
	}
	if i > 0 && b[i-1] == 0 {
		return i - 1
	}
	return i
}
func lastBoundary(b []byte) int {
	last := -1
	for i := 0; ; {
		j := findSC(b, i)
		if j < 0 {
			break
		}
		last = j
		i = j + 3
	}
	if last <= 0 {
		return 0
	}
	if b[last-1] == 0 {
		return last - 1
	}
	return last
}

// ---------- 心跳 / 缩略图 ----------

func (a *Agent) heartbeatLoop(stop <-chan struct{}) {
	t := time.NewTicker(5 * time.Second)
	defer t.Stop()
	for {
		select {
		case <-stop:
			return
		case <-t.C:
			_ = a.writeJSON(map[string]any{"type": "heartbeat", "battery": a.battery(), "fgApp": ""})
		}
	}
}

func (a *Agent) thumbnailLoop(stop <-chan struct{}) {
	t := time.NewTicker(3 * time.Second)
	defer t.Stop()
	for {
		select {
		case <-stop:
			return
		case <-t.C:
			if a.isEncoding() {
				continue
			}
			if png, err := exec.Command("sh", "-c", "screencap -p").Output(); err == nil && len(png) > 0 {
				if jpg := downscaleJPEG(png, 240, 45); jpg != nil {
					a.sendBinary(BinThumbnail, jpg)
				}
			}
		}
	}
}

func downscaleJPEG(pngData []byte, targetW, quality int) []byte {
	src, err := png.Decode(bytes.NewReader(pngData))
	if err != nil {
		return nil
	}
	b := src.Bounds()
	sw, sh := b.Dx(), b.Dy()
	if sw <= 0 || sh <= 0 {
		return nil
	}
	tw, th := sw, sh
	if sw > targetW {
		tw = targetW
		th = sh * targetW / sw
	}
	dst := image.NewRGBA(image.Rect(0, 0, tw, th))
	for y := 0; y < th; y++ {
		syy := b.Min.Y + y*sh/th
		for x := 0; x < tw; x++ {
			dst.Set(x, y, src.At(b.Min.X+x*sw/tw, syy))
		}
	}
	var buf bytes.Buffer
	if jpeg.Encode(&buf, dst, &jpeg.Options{Quality: quality}) != nil {
		return nil
	}
	return buf.Bytes()
}
