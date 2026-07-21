// adbagent —— PC 侧 adb 桥:把一台 adb 连接的安卓手机接入我们的 WS 服务端。
// 免无障碍、免 AutoGo:投屏用 screenrecord 出 H.264,执行用 input 注入。
// 作为一个"虚拟设备"连到服务端 /agent,复用现有 server + 网页(WebCodecs 解码)。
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
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

const (
	BinVideo     byte = 0x00
	BinThumbnail byte = 0x01
)

type Agent struct {
	adb    string
	serial string
	server string
	id     string
	name   string

	width, height int

	mu       sync.Mutex
	conn     *websocket.Conn
	writeMu  sync.Mutex
	encoding bool
	videoCmd *exec.Cmd

	// 触控:记录按下点用于区分 tap / swipe
	downX, downY int
	downT        time.Time
}

func main() {
	adbPath := flag.String("adb", `C:\Program Files (x86)\Android\android-sdk\platform-tools\adb.exe`, "adb 路径")
	serial := flag.String("s", "", "设备序列号(多设备时指定)")
	server := flag.String("server", "ws://127.0.0.1:9091/agent", "服务端 /agent 端点")
	id := flag.String("id", "", "设备ID(默认取序列号)")
	name := flag.String("name", "", "设备备注名")
	flag.Parse()

	a := &Agent{adb: *adbPath, serial: *serial, server: *server, id: *id, name: *name}

	// 等设备就绪并取信息
	a.waitForDevice()
	a.width, a.height = a.deviceSize()
	if a.id == "" {
		a.id = a.serialOr("adb-device")
	}
	if a.name == "" {
		a.name = a.deviceModel() + " (" + a.id + ")"
	}
	log.Printf("设备就绪: %s  %dx%d", a.name, a.width, a.height)

	// 保持屏幕常亮:否则灭屏后 screenrecord 报 INVALID_LAYER_STACK,投屏黑屏。
	_, _ = a.sh("shell", "svc", "power", "stayon", "true")

	for {
		// 每次连接前先确认手机在位;拔线后阻塞在此,不会以"假在线"注册到服务端。
		a.waitForDevice()
		if err := a.run(); err != nil {
			log.Printf("连接断开: %v, 3s 后重连", err)
		}
		a.stopVideo()
		time.Sleep(3 * time.Second)
	}
}

// deviceOnline 报告 adb 是否仍能看到该设备(拔线/断连返回 false)。
func (a *Agent) deviceOnline() bool {
	out, _ := exec.Command(a.adb, a.args("get-state")...).Output()
	return strings.TrimSpace(string(out)) == "device"
}

// ---------- adb 基础 ----------

func (a *Agent) args(extra ...string) []string {
	var out []string
	if a.serial != "" {
		out = append(out, "-s", a.serial)
	}
	return append(out, extra...)
}

func (a *Agent) sh(extra ...string) (string, error) {
	out, err := exec.Command(a.adb, a.args(extra...)...).Output()
	return string(out), err
}

func (a *Agent) waitForDevice() {
	for {
		out, _ := exec.Command(a.adb, a.args("get-state")...).Output()
		if strings.TrimSpace(string(out)) == "device" {
			return
		}
		log.Printf("等待设备连接(adb)…")
		time.Sleep(2 * time.Second)
	}
}

func (a *Agent) serialOr(def string) string {
	if a.serial != "" {
		return a.serial
	}
	// 未指定序列号时取第一台
	out, _ := exec.Command(a.adb, "devices").Output()
	for _, line := range strings.Split(string(out), "\n")[1:] {
		f := strings.Fields(line)
		if len(f) >= 2 && f[1] == "device" {
			a.serial = f[0]
			return f[0]
		}
	}
	return def
}

func (a *Agent) deviceSize() (int, int) {
	out, _ := a.sh("shell", "wm", "size")
	// 优先 Override size,否则 Physical size
	w, h := 1080, 1920
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimSpace(line)
		if i := strings.Index(line, "size:"); i >= 0 {
			wh := strings.TrimSpace(line[i+5:])
			if x := strings.Split(wh, "x"); len(x) == 2 {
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

func (a *Agent) deviceModel() string {
	out, _ := a.sh("shell", "getprop", "ro.product.model")
	m := strings.TrimSpace(out)
	if m == "" {
		return "Android"
	}
	return m
}

func (a *Agent) battery() int {
	out, _ := a.sh("shell", "dumpsys", "battery")
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "level:") {
			if v, err := strconv.Atoi(strings.TrimSpace(strings.TrimPrefix(line, "level:"))); err == nil {
				return v
			}
		}
	}
	return 0
}

// ---------- WS 连接 ----------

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
		"model": a.deviceModel(), "w": a.width, "h": a.height, "androidVer": "",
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
			Type   string  `json:"type"`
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
	_ = a.writeRaw(websocket.BinaryMessage, buf)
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

// ---------- 命令执行(input 注入,免无障碍)----------

func (a *Agent) handleCmd(cmd string, x, y, x2, y2 float64, dur, action int, text string, key int) {
	px, py := int(x*float64(a.width)), int(y*float64(a.height))
	switch cmd {
	case "video_start":
		a.startVideo()
	case "video_stop":
		a.stopVideo()
	case "touch":
		// 用鼠标按下/抬起还原成 tap 或 swipe(adb 无法低延迟连续 move)
		switch action {
		case 0:
			a.downX, a.downY, a.downT = px, py, time.Now()
		case 1:
			dx, dy := px-a.downX, py-a.downY
			if dx*dx+dy*dy < 25*25 { // 位移很小 => 点击
				a.input("tap", strconv.Itoa(a.downX), strconv.Itoa(a.downY))
			} else {
				ms := int(time.Since(a.downT) / time.Millisecond)
				if ms < 50 {
					ms = 200
				}
				a.input("swipe", strconv.Itoa(a.downX), strconv.Itoa(a.downY),
					strconv.Itoa(px), strconv.Itoa(py), strconv.Itoa(ms))
			}
		}
	case "tap":
		a.input("tap", strconv.Itoa(px), strconv.Itoa(py))
	case "swipe":
		d := dur
		if d <= 0 {
			d = 200
		}
		a.input("swipe", strconv.Itoa(px), strconv.Itoa(py),
			strconv.Itoa(int(x2*float64(a.width))), strconv.Itoa(int(y2*float64(a.height))), strconv.Itoa(d))
	case "key":
		a.input("keyevent", strconv.Itoa(key))
	case "text":
		a.input("text", strings.ReplaceAll(text, " ", "%s"))
	case "wake":
		// 无 root 远程唤醒:svc power 不需要 INJECT_EVENTS(不同于 input keyevent)。
		// 插着 USB 时 stayon 会点亮并保持常亮。注意 svc 在部分 ROM 返回非零码
		// 但实际生效(已实测 Asleep->Awake),故不按退出码判失败。
		_, _ = a.sh("shell", "svc", "power", "stayon", "true")
	case "sleep":
		_, _ = a.sh("shell", "svc", "power", "stayon", "false")
	default:
		log.Printf("未知命令: %s", cmd)
	}
}

func (a *Agent) input(args ...string) {
	full := append([]string{"shell", "input"}, args...)
	if _, err := a.sh(full...); err != nil {
		log.Printf("input %v 失败: %v", args, err)
	}
}

// ---------- 投屏:screenrecord 出 H.264 ----------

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
	// 缩放到短边 ~720,保持比例、偶数
	sw, sh := a.width, a.height
	if sw > 720 {
		sh = sh * 720 / sw
		sw = 720
	}
	sw -= sw % 2
	sh -= sh % 2
	size := fmt.Sprintf("%dx%d", sw, sh)

	for a.isEncoding() {
		cmd := exec.Command(a.adb, a.args("exec-out", "screenrecord",
			"--output-format=h264", "--size", size, "--bit-rate", "6000000",
			"--time-limit", "180", "-")...)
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

		a.pumpH264(stdout) // 阻塞直到进程结束(达到 time-limit 或被 kill)
		_ = cmd.Wait()
		// 若仍在编码(达到 180s 上限),循环重启,画面无缝续上
	}
}

// pumpH264 从 H.264 裸流按 NAL 边界切分,整 NAL 发出(避免跨 WS 消息切断 NAL)。
func (a *Agent) pumpH264(r io.Reader) {
	br := bufio.NewReaderSize(r, 1<<20)
	buf := make([]byte, 0, 1<<20)
	tmp := make([]byte, 64*1024)
	started := false
	for a.isEncoding() {
		n, err := br.Read(tmp)
		if n > 0 {
			buf = append(buf, tmp[:n]...)
			if !started {
				if i := firstStartCode(buf); i >= 0 {
					buf = buf[i:]
					started = true
				} else if len(buf) > 1<<20 {
					buf = buf[:0] // 异常:丢弃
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
		}
		if err != nil {
			return
		}
	}
}

// downscaleJPEG 把 screencap 的 PNG 解码、下采样到目标宽度、编码成低质量 JPEG。
// 网格缩略图用,单张从 ~1MB(PNG) 压到 ~5-15KB。失败返回 nil。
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
	// 最近邻下采样(无外部依赖,缩略图够用)
	for y := 0; y < th; y++ {
		syy := b.Min.Y + y*sh/th
		for x := 0; x < tw; x++ {
			sxx := b.Min.X + x*sw/tw
			dst.Set(x, y, src.At(sxx, syy))
		}
	}
	var buf bytes.Buffer
	if jpeg.Encode(&buf, dst, &jpeg.Options{Quality: quality}) != nil {
		return nil
	}
	return buf.Bytes()
}

// findSC 返回 >=from 处第一个 00 00 01 的下标,无则 -1。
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

// lastBoundary 返回最后一个起始码的起点(把它之前的整 NAL 一起发出)。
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
			// 手机拔线/断连:主动断开与服务端的连接,并停止发心跳。
			// 否则服务端会把这台已离线的手机一直当"在线"(桥接进程还活着)。
			if !a.deviceOnline() {
				log.Printf("检测到设备已断开(adb),断开与服务端连接")
				a.mu.Lock()
				c := a.conn
				a.mu.Unlock()
				if c != nil {
					_ = c.Close() // 唤醒 run() 的读循环 -> 返回 -> 主循环 waitForDevice 等手机回来
				}
				return
			}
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
				continue // 详情态在推视频,跳过缩略图
			}
			out, err := exec.Command(a.adb, a.args("exec-out", "screencap", "-p")...).Output()
			if err == nil && len(out) > 0 {
				if jpg := downscaleJPEG(out, 240, 45); jpg != nil {
					a.sendBinary(BinThumbnail, jpg) // 小 JPEG,省流量
				}
			}
		}
	}
}
