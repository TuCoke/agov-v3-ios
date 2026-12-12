package main

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"image"
	"image/jpeg"
	"io"
	"log"
	"math"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"gomaton.dev/sdk/core"
	"gomaton.dev/sdk/device"
	"gomaton.dev/sdk/images"
	"gomaton.dev/sdk/ime"
	"gomaton.dev/sdk/motion"
	"gomaton.dev/sdk/vdisplay"
)

// embeddedWebUI holds the mobile cloud-control configuration page for both APK WebView and browser access.
// embeddedWebUI 内嵌移动端云控配置页面，同时供 APK 内置 WebView 与浏览器直接访问。
//
//go:embed webui/ui.html
var embeddedWebUI []byte

type DisplayInfo struct {
	DisplayID int    `json:"displayId"`
	Name      string `json:"name"`
	Width     int    `json:"width"`
	Height    int    `json:"height"`
	Virtual   bool   `json:"virtual"`
	AppBundle string `json:"appBundle,omitempty"`
}

type InputReq struct {
	Action     string  `json:"action"` // tap, swipe, key, text
	DisplayID  int     `json:"displayId"`
	X          float64 `json:"x"`
	Y          float64 `json:"y"`
	X2         float64 `json:"x2"`
	Y2         float64 `json:"y2"`
	DurationMs int     `json:"durationMs"`
	Key        string  `json:"key"`
	Text       string  `json:"text"`
}

var (
	vdMu      sync.RWMutex
	vdHandles = map[int]*vdisplay.Vdisplay{}
	vdMeta    = map[int]DisplayInfo{}

	h264Mu    sync.RWMutex
	h264EncMu sync.Mutex
	h264State = map[int]*h264Display{}

	audioMu   sync.RWMutex
	audioSubs = map[chan audioPacket]struct{}{}
	audioCfg  []byte
)

type h264Display struct {
	subs       map[chan []byte]struct{}
	configPkt  []byte // SPS / PPS packet
	lastIDR    []byte // latest IDR keyframe packet
	lastIDRAt  time.Time
	lastCtrlAt time.Time
	size       int
	bitrate    int
	fps        int
	running    bool
	gen        uint64
}

func inspectH264Packet(data []byte) (hasConfig bool, hasIDR bool) {
	for i := 0; i+4 < len(data); i++ {
		if data[i] == 0 && data[i+1] == 0 {
			off := -1
			if data[i+2] == 1 {
				off = i + 3
			} else if data[i+2] == 0 && data[i+3] == 1 {
				off = i + 4
			}
			if off > 0 && off < len(data) {
				nalType := data[off] & 0x1F
				if nalType == 7 || nalType == 8 {
					hasConfig = true
				} else if nalType == 5 {
					hasIDR = true
				}
				i = off
			}
		}
	}
	return hasConfig, hasIDR
}

type audioPacket struct {
	pts      int64
	isConfig bool
	data     []byte
}

func main() {
	// 启动前先清理旧底座实例（APK 升级后旧进程可能仍在运行，导致新代码不生效）
	killStaleInstances()
	addr := os.Getenv("AGOV_AGENT_ADDR")
	if addr == "" {
		// Primary listener stays on IPv4 0.0.0.0:18821 for 100% Android WebView & FRP loopback compatibility.
		// 主监听保持 IPv4 0.0.0.0:18821，确保所有安卓内核下 127.0.0.1:18821 与 FRP 回环 100% 稳定。
		addr = "0.0.0.0:18821"
	}

	// Register v4 SDK native hardware H.264 callback once; cache SPS/PPS & latest IDR and fan out by displayId.
	core.H264StreamSetCallback(func(displayId int, data []byte) {
		if len(data) == 0 {
			return
		}
		cp := make([]byte, len(data))
		copy(cp, data)
		hasCfg, hasIDR := inspectH264Packet(cp)

		h264Mu.Lock()
		st := h264State[displayId]
		if st == nil {
			st = &h264Display{subs: make(map[chan []byte]struct{})}
			h264State[displayId] = st
		}
		if hasCfg {
			st.configPkt = cp
		}
		if hasIDR {
			st.lastIDR = cp
			st.lastIDRAt = time.Now()
		}
		for ch := range st.subs {
			select {
			case ch <- cp:
			default:
				// Backpressure: preserve config / IDR packets over stale P-frames
				if hasCfg || hasIDR {
					select {
					case <-ch:
					default:
					}
					select {
					case ch <- cp:
					default:
					}
				}
			}
		}
		h264Mu.Unlock()
	})

	// Register v4 SDK native AAC audio callback (Android 11+ / SdkInt > 29).
	core.AudioStreamSetCallback(func(data []byte, pts int64, isConfig bool) {
		if len(data) == 0 {
			return
		}
		cp := make([]byte, len(data))
		copy(cp, data)
		pkt := audioPacket{pts: pts, isConfig: isConfig, data: cp}
		audioMu.Lock()
		if isConfig {
			audioCfg = cp
		}
		for ch := range audioSubs {
			select {
			case ch <- pkt:
			default:
			}
		}
		audioMu.Unlock()
	})

	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(embeddedWebUI)
	})
	mux.HandleFunc("GET /v1/status", handleStatus)
	mux.HandleFunc("GET /v1/apps", handleApps)
	mux.HandleFunc("POST /v1/app/action", handleAppAction)
	mux.HandleFunc("POST /v1/shell", handleShell)
	mux.HandleFunc("GET /v1/files/list", handleFilesList)
	mux.HandleFunc("POST /v1/files/upload", handleFilesUpload)
	mux.HandleFunc("GET /v1/files/download", handleFilesDownload)
	mux.HandleFunc("GET /v1/screenshot", handleScreenshot)
	mux.HandleFunc("GET /v1/stream", handleStream)
	mux.HandleFunc("GET /v1/h264", handleH264Stream)
	mux.HandleFunc("POST /v1/h264/control", handleH264Control)
	mux.HandleFunc("GET /v1/audio", handleAudioStream)
	mux.HandleFunc("POST /v1/input", handleInput)
	mux.HandleFunc("GET /v1/input/ws", handleInputWS)
	// /v1/input/cancel：桌面端重连/切换通道后调用，释放所有按下的触点与按键，
	// 防止上一次连接停在 DOWN 导致手机端触点卡死（"能看不能控"）。
	mux.HandleFunc("POST /v1/input/cancel", func(w http.ResponseWriter, r *http.Request) {
		cancelAllInputs()
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	})
	mux.HandleFunc("POST /v1/vdisplay/create", handleCreateVDisplay)
	mux.HandleFunc("DELETE /v1/vdisplay/{id}", handleDestroyVDisplay)

	// Prefer APK-writable AGOV_RES directory when launched inside the host APK.
	// 在 APK 宿主内启动时优先使用可写的 AGOV_RES 目录保存云控配置，避免无 Root 时 /data/local/tmp 权限不足。
	defaultCloudCfg := "/data/local/tmp/agov-agent-cloud.json"
	if resDir := strings.TrimSpace(os.Getenv("AGOV_RES")); resDir != "" {
		defaultCloudCfg = filepath.Join(resDir, "agov-agent-cloud.json")
	}
	cloudRelay := newPhoneCloudRelay("android", addr, defaultCloudCfg)
	cloudRelay.registerRoutes(mux)
	cloudRelay.Start()

	// 保活：设置屏幕常亮 + 充电时不休眠，避免用户切到其他 App / 息屏后投屏断开。
	// SDK 内部执行 `settings put system screen_off_timeout 2147483647; svc power stayon true`，
	// 需要 Root/shell 权限，失败时静默（不影响 agent 正常工作）；每分钟复核一次，防止被系统/厂商策略重置。
	go func() {
		device.KeepScreenOn()
		tk := time.NewTicker(60 * time.Second)
		defer tk.Stop()
		for range tk.C {
			device.KeepScreenOn()
		}
	}()

	// Allow file:// WebView origin inside the APK to call local 127.0.0.1:18821 APIs.
	// 允许 APK 内置 file:// WebView 跨域调用本机 127.0.0.1:18821 接口。
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		mux.ServeHTTP(w, r)
	})

	// Prefer single dual-stack listener on ":18821" (serves both IPv4 127.0.0.1/LAN and public IPv6 P2P);
	// fall back to explicit tcp4 if IPv6 is disabled in the kernel. Never bind tcp6+tcp4 twice on the same port.
	// 优先使用单 listener 双栈监听（同时响应 IPv4 127.0.0.1/局域网 与公网 IPv6 P2P），若内核禁用 IPv6 则自动回退 tcp4，绝不重复绑定导致端口冲突退出。
	var ln net.Listener
	var err error
	if _, portStr, splitErr := net.SplitHostPort(addr); splitErr == nil && portStr != "" {
		ln, err = net.Listen("tcp", ":"+portStr)
	}
	if ln == nil {
		ln, err = net.Listen("tcp4", addr)
	}
	if err != nil {
		log.Fatalf("agov-agent listen %s failed: %v", addr, err)
	}
	log.Printf("agov-agent listening on %s", ln.Addr().String())
	if err := http.Serve(ln, handler); err != nil {
		log.Fatalf("agov-agent exit: %v", err)
	}
}

func currentDisplays() []DisplayInfo {
	w, h, _, _ := device.GetDisplayInfo()
	if w <= 0 || h <= 0 {
		w, h = 1080, 2400
	}
	list := []DisplayInfo{
		{DisplayID: 0, Name: "物理主屏", Width: w, Height: h, Virtual: false},
	}
	vdMu.RLock()
	defer vdMu.RUnlock()
	for _, info := range vdMeta {
		list = append(list, info)
	}
	return list
}

func displayBounds(displayID int) (int, int) {
	if displayID > 0 {
		vdMu.RLock()
		info, ok := vdMeta[displayID]
		vdMu.RUnlock()
		if ok && info.Width > 0 && info.Height > 0 {
			return info.Width, info.Height
		}
	}
	w, h, _, _ := device.GetDisplayInfo()
	if w <= 0 || h <= 0 {
		return 1080, 2400
	}
	return w, h
}

func handleShell(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Command   string `json:"command"`
		TimeoutMs int    `json:"timeoutMs"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}
	cmdStr := strings.TrimSpace(req.Command)
	if cmdStr == "" {
		writeJSON(w, 400, map[string]string{"error": "empty command"})
		return
	}
	// Built-in v4 SDK native hardware controls (real physical screen-off without breaking streaming/touch)
	switch cmdStr {
	case "@screen_off":
		core.DeviceSetDisplayPower(false)
		writeJSON(w, 200, map[string]any{"ok": true, "output": "✓ 已开启物理息屏挂机（不断投屏、不断触控）"})
		return
	case "@screen_on":
		core.DeviceSetDisplayPower(true)
		writeJSON(w, 200, map[string]any{"ok": true, "output": "✓ 已恢复点亮屏幕"})
		return
	}
	dur := 20 * time.Second
	if req.TimeoutMs > 0 {
		dur = time.Duration(req.TimeoutMs) * time.Millisecond
	}
	ctx, cancel := context.WithTimeout(r.Context(), dur)
	defer cancel()
	cmd := exec.CommandContext(ctx, "sh", "-c", cmdStr)
	out, err := cmd.CombinedOutput()
	resp := map[string]any{
		"ok":     err == nil,
		"output": strings.TrimSpace(string(out)),
	}
	if err != nil {
		resp["error"] = err.Error()
	}
	writeJSON(w, 200, resp)
}

func handleAppAction(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Action      string `json:"action"` // launch | stop | clear | uninstall
		PackageName string `json:"packageName"`
		DisplayID   int    `json:"displayId"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}
	pkg := strings.TrimSpace(req.PackageName)
	if pkg == "" {
		writeJSON(w, 400, map[string]string{"error": "packageName required"})
		return
	}
	switch req.Action {
	case "launch":
		ok := core.AppLaunch(pkg, req.DisplayID)
		writeJSON(w, 200, map[string]any{"ok": ok, "output": "launched"})
	case "stop":
		out, err := exec.Command("sh", "-c", "am force-stop "+pkg).CombinedOutput()
		writeJSON(w, 200, map[string]any{"ok": err == nil, "output": strings.TrimSpace(string(out))})
	case "clear":
		out, err := exec.Command("sh", "-c", "pm clear "+pkg).CombinedOutput()
		writeJSON(w, 200, map[string]any{"ok": err == nil, "output": strings.TrimSpace(string(out))})
	case "uninstall":
		out, err := exec.Command("sh", "-c", "pm uninstall "+pkg).CombinedOutput()
		writeJSON(w, 200, map[string]any{"ok": err == nil, "output": strings.TrimSpace(string(out))})
	default:
		writeJSON(w, 400, map[string]string{"error": "unsupported action: " + req.Action})
	}
}

func handleFilesList(w http.ResponseWriter, r *http.Request) {
	dir := r.URL.Query().Get("dir")
	if dir == "" {
		dir = "/sdcard/Download"
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		writeJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}
	type fileEntry struct {
		Name  string `json:"name"`
		Path  string `json:"path"`
		IsDir bool   `json:"isDir"`
		Size  int64  `json:"size"`
	}
	out := make([]fileEntry, 0, len(entries))
	for _, e := range entries {
		info, _ := e.Info()
		var sz int64
		if info != nil {
			sz = info.Size()
		}
		out = append(out, fileEntry{
			Name:  e.Name(),
			Path:  filepath.ToSlash(filepath.Join(dir, e.Name())),
			IsDir: e.IsDir(),
			Size:  sz,
		})
	}
	writeJSON(w, 200, out)
}

func handleFilesUpload(w http.ResponseWriter, r *http.Request) {
	dst := r.URL.Query().Get("path")
	if dst == "" {
		writeJSON(w, 400, map[string]string{"error": "path required"})
		return
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		writeJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	f, err := os.Create(dst)
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	defer f.Close()
	n, err := io.Copy(f, r.Body)
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true, "bytes": n, "path": dst})
}

func handleFilesDownload(w http.ResponseWriter, r *http.Request) {
	src := r.URL.Query().Get("path")
	if src == "" {
		writeJSON(w, 400, map[string]string{"error": "path required"})
		return
	}
	f, err := os.Open(src)
	if err != nil {
		writeJSON(w, 404, map[string]string{"error": err.Error()})
		return
	}
	defer f.Close()
	w.Header().Set("Content-Type", "application/octet-stream")
	_, _ = io.Copy(w, f)
}

func handleApps(w http.ResponseWriter, r *http.Request) {
	incSys := r.URL.Query().Get("system") == "1"
	rawList := core.AppGetList(incSys)
	type appItem struct {
		PackageName string `json:"packageName"`
		Label       string `json:"label"`
		System      bool   `json:"system"`
	}
	out := make([]appItem, 0, len(rawList))
	for _, a := range rawList {
		if !a.Enabled {
			continue
		}
		label := strings.TrimSpace(a.AppName)
		if label == "" {
			parts := strings.Split(a.PackageName, ".")
			label = parts[len(parts)-1]
		}
		out = append(out, appItem{
			PackageName: a.PackageName,
			Label:       label,
			System:      a.IsSystemApp,
		})
	}
	writeJSON(w, 200, out)
}

var (
	statusCacheMu sync.Mutex
	cachedSerial  string
	cachedBattery int = -1
	cachedWifiIP  string
	// cachedScreenOn 缓存屏幕是否点亮（供桌面端判断"断线是否由手机息屏/休眠引起"）。
	cachedScreenOn bool
	statusCachedAt time.Time
	// agentStartedAt 用于 /v1/status 上报 agent 运行时长，判断进程是否被系统重启过。
	agentStartedAt = time.Now()
)

func handleStatus(w http.ResponseWriter, r *http.Request) {
	dw, dh, _, _ := device.GetDisplayInfo()
	now := time.Now()
	statusCacheMu.Lock()
	if cachedSerial == "" {
		cachedSerial = detectHardwareSerial("android")
	}
	// Cache battery & Wi-Fi IP for 5s so /v1/status responds in <1ms instead of forking dumpsys/getprop on every poll.
	// 缓存电量与 Wi-Fi IP 5 秒（硬件序列号开机缓存一次），避免每次探活 fork 子进程导致 300ms+ 延迟。
	if statusCachedAt.IsZero() || now.Sub(statusCachedAt) >= 5*time.Second {
		cachedBattery = device.GetBattery()
		cachedWifiIP = device.GetIp()
		cachedScreenOn = device.IsScreenOn()
		statusCachedAt = now
	}
	serial, bat, wifi := cachedSerial, cachedBattery, cachedWifiIP
	screenOn := cachedScreenOn
	statusCacheMu.Unlock()

	writeJSON(w, 200, map[string]any{
		"ok":        true,
		"agent":     "agov-agent-v4",
		"serial":    serial,
		"wifiIp":    wifi,
		"width":     dw,
		"height":    dh,
		"battery":   bat,
		"displays":  currentDisplays(),
		"screenOn":  screenOn,
		"uptimeSec": int64(time.Since(agentStartedAt).Seconds()),
	})
}

func handleScreenshot(w http.ResponseWriter, r *http.Request) {
	displayID, _ := strconv.Atoi(r.URL.Query().Get("displayId"))
	quality, _ := strconv.Atoi(r.URL.Query().Get("quality"))
	if quality <= 0 || quality > 100 {
		quality = 72
	}
	maxWidth, _ := strconv.Atoi(r.URL.Query().Get("maxWidth"))

	img := images.CaptureScreen(0, 0, 0, 0, displayID)
	if img == nil {
		writeJSON(w, 503, map[string]string{"error": "capture screen returned nil"})
		return
	}
	if maxWidth > 0 && img.Bounds().Dx() > maxWidth {
		ratio := float64(maxWidth) / float64(img.Bounds().Dx())
		newH := int(math.Round(float64(img.Bounds().Dy()) * ratio))
		if resized := images.Resize(img, maxWidth, newH); resized != nil {
			img = resized
		}
	}
	raw := images.EncodeToBytes(img, "jpg", quality)
	if len(raw) == 0 {
		writeJSON(w, 500, map[string]string{"error": "encode jpg failed"})
		return
	}
	w.Header().Set("Content-Type", "image/jpeg")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(raw)
}

// handleStream pushes zero-copy downscaled JPEG frames over a single persistent TCP stream:
// [4-byte big-endian length][JPEG bytes]... achieving 20-30 FPS over Wi-Fi with zero per-frame allocations.
func handleStream(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		writeJSON(w, 500, map[string]string{"error": "streaming unsupported"})
		return
	}
	displayID, _ := strconv.Atoi(r.URL.Query().Get("displayId"))
	maxWidth, _ := strconv.Atoi(r.URL.Query().Get("maxWidth"))
	if maxWidth <= 0 {
		maxWidth = 540
	}
	quality, _ := strconv.Atoi(r.URL.Query().Get("quality"))
	if quality <= 0 || quality > 95 {
		quality = 58
	}
	fps, _ := strconv.Atoi(r.URL.Query().Get("fps"))
	if fps <= 0 || fps > 30 {
		fps = 24
	}
	minInterval := time.Second / time.Duration(fps)

	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)
	flusher.Flush()

	var scaled *image.RGBA
	var jpgBuf bytes.Buffer
	var lenHdr [4]byte
	var lastHash uint64
	var unchangedTicks int
	ctx := r.Context()

	for {
		if ctx.Err() != nil {
			return
		}
		start := time.Now()
		var gotFrame bool
		var frameHash uint64

		core.WithScreenFrame(displayID, func(src *image.NRGBA) {
			if src == nil {
				return
			}
			sw, sh := src.Rect.Dx(), src.Rect.Dy()
			if sw <= 0 || sh <= 0 {
				return
			}
			// Fast 64-point pixel sample hash to skip re-encoding static frames
			var h uint64 = 1469598103934665603
			stepX := max(1, sw/8)
			stepY := max(1, sh/8)
			for y := 0; y < sh; y += stepY {
				rowOff := y * src.Stride
				for x := 0; x < sw; x += stepX {
					off := rowOff + x*4
					if off+2 < len(src.Pix) {
						h ^= uint64(src.Pix[off]) | (uint64(src.Pix[off+1]) << 8) | (uint64(src.Pix[off+2]) << 16)
						h *= 1099511628211
					}
				}
			}
			frameHash = h
			if frameHash == lastHash && unchangedTicks < 20 {
				unchangedTicks++
				return
			}
			unchangedTicks = 0

			dw, dh := sw, sh
			if sw > maxWidth {
				dw = maxWidth
				dh = int(math.Round(float64(sh) * float64(dw) / float64(sw)))
			}
			if scaled == nil || scaled.Rect.Dx() != dw || scaled.Rect.Dy() != dh {
				scaled = image.NewRGBA(image.Rect(0, 0, dw, dh))
			}
			// Fast nearest-neighbor subsample directly into reusable RGBA buffer
			xRatio := (sw << 16) / dw
			yRatio := (sh << 16) / dh
			for y := 0; y < dh; y++ {
				sy := (y * yRatio) >> 16
				srcRow := sy * src.Stride
				dstRow := y * scaled.Stride
				for x := 0; x < dw; x++ {
					sx := (x * xRatio) >> 16
					so := srcRow + sx*4
					do := dstRow + x*4
					scaled.Pix[do] = src.Pix[so]
					scaled.Pix[do+1] = src.Pix[so+1]
					scaled.Pix[do+2] = src.Pix[so+2]
					scaled.Pix[do+3] = 255
				}
			}
			gotFrame = true
		})

		if gotFrame && scaled != nil {
			lastHash = frameHash
			jpgBuf.Reset()
			if err := jpeg.Encode(&jpgBuf, scaled, &jpeg.Options{Quality: quality}); err == nil && jpgBuf.Len() > 0 {
				binary.BigEndian.PutUint32(lenHdr[:], uint32(jpgBuf.Len()))
				if _, err := w.Write(lenHdr[:]); err != nil {
					return
				}
				if _, err := w.Write(jpgBuf.Bytes()); err != nil {
					return
				}
				flusher.Flush()
			}
		}

		elapsed := time.Since(start)
		if elapsed < minInterval {
			select {
			case <-ctx.Done():
				return
			case <-time.After(minInterval - elapsed):
			}
		}
	}
}

// handleH264Stream streams true hardware-encoded Annex-B H.264 video directly from v4 SDK
// (core.SetEncoderParams + core.StartEncoding + core.H264StreamSetCallback) for both physical screen (0) and virtual displays (1..N).
// When framed=1, each MediaCodec callback packet is prefixed with a 4-byte big-endian length for zero-latency framing.
func handleH264Stream(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		writeJSON(w, 500, map[string]string{"error": "streaming unsupported"})
		return
	}
	displayID, _ := strconv.Atoi(r.URL.Query().Get("displayId"))
	size, _ := strconv.Atoi(r.URL.Query().Get("size"))
	if size <= 0 {
		size = 1280
	}
	bitrate, _ := strconv.Atoi(r.URL.Query().Get("bitrate"))
	if bitrate <= 0 {
		bitrate = 2500000
	}
	fps, _ := strconv.Atoi(r.URL.Query().Get("fps"))
	if fps <= 0 {
		fps = 30
	}
	framed := r.URL.Query().Get("framed") == "1"

	ch := make(chan []byte, 48)
	h264Mu.Lock()
	st := h264State[displayID]
	if st == nil {
		st = &h264Display{subs: make(map[chan []byte]struct{})}
		h264State[displayID] = st
	}
	needStart := !st.running
	st.subs[ch] = struct{}{}
	st.gen++
	myGen := st.gen
	cachedCfg := st.configPkt
	cachedIDR := st.lastIDR
	if needStart {
		st.running = true
		st.size = size
		st.bitrate = bitrate
		st.fps = fps
		st.configPkt = nil
		st.lastIDR = nil
		cachedCfg = nil
		cachedIDR = nil
	}
	h264Mu.Unlock()

	if needStart {
		go func(gen uint64) {
			h264EncMu.Lock()
			core.StopEncoding(displayID)
			core.SetEncoderParams(size, bitrate, fps)
			h264EncMu.Unlock()
			// core.StartEncoding calls Java runBlocking(); runs until StopEncoding is called.
			core.StartEncoding(displayID)
			h264Mu.Lock()
			if cur := h264State[displayID]; cur != nil && cur.gen == gen {
				cur.running = false
			}
			h264Mu.Unlock()
		}(myGen)
	}

	defer func() {
		h264Mu.Lock()
		st := h264State[displayID]
		var stopGen uint64
		var shouldScheduleStop bool
		if st != nil {
			delete(st.subs, ch)
			if len(st.subs) == 0 {
				stopGen = st.gen
				shouldScheduleStop = true
			}
		}
		h264Mu.Unlock()
		if shouldScheduleStop {
			// Grace period (1.5s) prevents rapid reconnect/resize from thrashing MediaCodec
			go func(gen uint64) {
				time.Sleep(1500 * time.Millisecond)
				h264Mu.Lock()
				cur := h264State[displayID]
				doStop := cur != nil && len(cur.subs) == 0 && cur.gen == gen && cur.running
				if doStop {
					cur.running = false
					cur.configPkt = nil
					cur.lastIDR = nil
				}
				h264Mu.Unlock()
				if doStop {
					h264EncMu.Lock()
					core.StopEncoding(displayID)
					h264EncMu.Unlock()
				}
			}(stopGen)
		}
	}()

	if framed {
		w.Header().Set("Content-Type", "application/octet-stream")
	} else {
		w.Header().Set("Content-Type", "video/h264")
	}
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)
	flusher.Flush()

	var lenHdr [4]byte
	writePkt := func(pkt []byte) error {
		if framed {
			binary.BigEndian.PutUint32(lenHdr[:], uint32(len(pkt)))
			if _, err := w.Write(lenHdr[:]); err != nil {
				return err
			}
		}
		if _, err := w.Write(pkt); err != nil {
			return err
		}
		flusher.Flush()
		return nil
	}

	// Instant picture for late-joining subscribers while encoder is already running
	if len(cachedCfg) > 0 {
		if err := writePkt(cachedCfg); err != nil {
			return
		}
	}
	if len(cachedIDR) > 0 && !bytes.Equal(cachedIDR, cachedCfg) {
		if err := writePkt(cachedIDR); err != nil {
			return
		}
	}

	ctx := r.Context()
	for {
		select {
		case <-ctx.Done():
			return
		case pkt := <-ch:
			if err := writePkt(pkt); err != nil {
				return
			}
		}
	}
}

// handleH264Control handles runtime H.264 encoder feedback from the desktop client:
// - action="idr": immediately rebroadcasts cached SPS/PPS+IDR or triggers a fresh keyframe if stale (>800ms).
// - action="bitrate": applies adaptive bitrate (ABR) scaling with debounce to avoid MediaCodec thrashing.
// handleH264Control 接收桌面端回传的 H.264 实时反馈控制：
// - action="idr"：立即补发最新 SPS/PPS+IDR 关键帧，或当缓存陈旧时触发编码器输出新 IDR 帧实现百毫秒级抗抖动秒恢复；
// - action="bitrate"：带防抖窗口的动态码率（ABR）调节，弱网自动降码率保流畅、恢复后自动回升画质。
func handleH264Control(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Action    string `json:"action"` // idr | bitrate
		DisplayID int    `json:"displayId"`
		Bitrate   int    `json:"bitrate"`
		Size      int    `json:"size"`
		FPS       int    `json:"fps"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}

	now := time.Now()
	h264Mu.Lock()
	st := h264State[req.DisplayID]
	if st == nil || !st.running || len(st.subs) == 0 {
		h264Mu.Unlock()
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "applied": false, "reason": "encoder_idle"})
		return
	}

	switch strings.ToLower(strings.TrimSpace(req.Action)) {
	case "idr":
		// Instant rebroadcast of cached SPS/PPS + IDR to unblock decoders immediately.
		// NEVER stop/restart MediaCodec on PLI (recreating Surface causes 1~2s freeze loops under jitter).
		// 零延迟向订阅者补发缓存的 SPS/PPS + IDR 关键帧；绝不在 PLI 时销毁重启 MediaCodec（重建 Surface 会造成 1~2 秒恶性卡顿循环）。
		sent := false
		if len(st.configPkt) > 0 {
			for ch := range st.subs {
				select {
				case ch <- st.configPkt:
					sent = true
				default:
				}
			}
		}
		if len(st.lastIDR) > 0 {
			for ch := range st.subs {
				select {
				case ch <- st.lastIDR:
					sent = true
				default:
				}
			}
		}
		h264Mu.Unlock()
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "applied": sent, "mode": "cached_idr"})
		return

	case "bitrate":
		targetBR := req.Bitrate
		if targetBR < 350000 {
			targetBR = 350000
		}
		if targetBR > 8000000 {
			targetBR = 8000000
		}
		curBR := st.bitrate
		if curBR <= 0 {
			curBR = 1500000
		}
		diffRatio := math.Abs(float64(targetBR-curBR)) / float64(curBR)
		if diffRatio < 0.15 || now.Sub(st.lastCtrlAt) < 4*time.Second {
			h264Mu.Unlock()
			writeJSON(w, http.StatusOK, map[string]any{"ok": true, "applied": false, "bitrate": curBR})
			return
		}
		st.lastCtrlAt = now
		st.bitrate = targetBR
		if req.Size > 0 {
			st.size = req.Size
		}
		if req.FPS > 0 {
			st.fps = req.FPS
		}
		st.gen++
		myGen := st.gen
		size, fps := st.size, st.fps
		h264Mu.Unlock()
		go restartH264Encoder(req.DisplayID, myGen, size, targetBR, fps)
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "applied": true, "bitrate": targetBR})
		return
	default:
		h264Mu.Unlock()
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "unsupported h264 control action"})
	}
}

func restartH264Encoder(displayID int, gen uint64, size, bitrate, fps int) {
	if size <= 0 {
		size = 960
	}
	if bitrate <= 0 {
		bitrate = 1500000
	}
	if fps <= 0 {
		fps = 24
	}
	h264EncMu.Lock()
	core.StopEncoding(displayID)
	core.SetEncoderParams(size, bitrate, fps)
	h264EncMu.Unlock()
	core.StartEncoding(displayID)
	h264Mu.Lock()
	if cur := h264State[displayID]; cur != nil && cur.gen == gen {
		cur.running = false
	}
	h264Mu.Unlock()
}

// handleAudioStream streams framed AAC audio from v4 SDK (Android 11+):
// [1B flags (bit0=isConfig)][8B pts int64 BE][4B len uint32 BE][AAC bytes]
func handleAudioStream(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		writeJSON(w, 500, map[string]string{"error": "streaming unsupported"})
		return
	}
	ch := make(chan audioPacket, 64)
	audioMu.Lock()
	firstSub := len(audioSubs) == 0
	audioSubs[ch] = struct{}{}
	cfg := audioCfg
	audioMu.Unlock()

	if firstSub {
		go core.StartAudioEncoding()
	}
	defer func() {
		audioMu.Lock()
		delete(audioSubs, ch)
		lastSub := len(audioSubs) == 0
		audioMu.Unlock()
		if lastSub {
			go core.StopAudioEncoding()
		}
	}()

	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)
	flusher.Flush()

	writePkt := func(p audioPacket) error {
		var hdr [13]byte
		if p.isConfig {
			hdr[0] = 1
		}
		binary.BigEndian.PutUint64(hdr[1:9], uint64(p.pts))
		binary.BigEndian.PutUint32(hdr[9:13], uint32(len(p.data)))
		if _, err := w.Write(hdr[:]); err != nil {
			return err
		}
		if _, err := w.Write(p.data); err != nil {
			return err
		}
		flusher.Flush()
		return nil
	}
	if len(cfg) > 0 {
		if err := writePkt(audioPacket{isConfig: true, data: cfg}); err != nil {
			return
		}
	}

	ctx := r.Context()
	for {
		select {
		case <-ctx.Done():
			return
		case pkt := <-ch:
			if err := writePkt(pkt); err != nil {
				return
			}
		}
	}
}

func handleInput(w http.ResponseWriter, r *http.Request) {
	var in InputReq
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}
	dw, dh := displayBounds(in.DisplayID)
	clamp := func(v float64) float64 {
		if v < 0 {
			return 0
		}
		if v > 1 {
			return 1
		}
		return v
	}
	px := int(math.Round(clamp(in.X) * float64(dw)))
	py := int(math.Round(clamp(in.Y) * float64(dh)))

	switch in.Action {
	case "tap":
		motion.Click(px, py, 0, in.DisplayID)
	case "swipe":
		px2 := int(math.Round(clamp(in.X2) * float64(dw)))
		py2 := int(math.Round(clamp(in.Y2) * float64(dh)))
		dur := in.DurationMs
		if dur <= 0 {
			dur = 260
		}
		motion.Swipe(px, py, px2, py2, dur, 0, in.DisplayID)
	case "text":
		ime.InputText(in.Text, in.DisplayID)
	case "key":
		switch strings.ToLower(in.Key) {
		case "home":
			motion.Home()
		case "back":
			motion.Back(in.DisplayID)
		case "recent", "app_switch":
			motion.Recents()
		case "vol_up":
			motion.VolumeUp()
		case "vol_down":
			motion.VolumeDown()
		case "power":
			motion.PowerDialog()
		case "enter":
			motion.KeyAction(66, in.DisplayID)
		case "del", "backspace":
			motion.KeyAction(67, in.DisplayID)
		default:
			if code, err := strconv.Atoi(in.Key); err == nil {
				motion.KeyAction(code, in.DisplayID)
			}
		}
	default:
		writeJSON(w, 400, map[string]string{"error": "unsupported action: " + in.Action})
		return
	}
	writeJSON(w, 200, map[string]bool{"ok": true})
}

func handleCreateVDisplay(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Width     int    `json:"width"`
		Height    int    `json:"height"`
		DPI       int    `json:"dpi"`
		AppBundle string `json:"appBundle"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)
	if req.Width <= 0 {
		req.Width = 720
	}
	if req.Height <= 0 {
		req.Height = 1280
	}
	if req.DPI <= 0 {
		req.DPI = 320
	}
	vd := vdisplay.Create(req.Width, req.Height, req.DPI)
	if vd == nil {
		writeJSON(w, 500, map[string]string{"error": "vdisplay.Create failed"})
		return
	}
	id := vd.GetDisplayId()
	if req.AppBundle != "" {
		vd.LaunchApp(req.AppBundle)
	}
	info := DisplayInfo{
		DisplayID: id,
		Name:      fmt.Sprintf("虚拟屏 #%d", id),
		Width:     req.Width,
		Height:    req.Height,
		Virtual:   true,
		AppBundle: req.AppBundle,
	}
	vdMu.Lock()
	vdHandles[id] = vd
	vdMeta[id] = info
	vdMu.Unlock()
	writeJSON(w, 200, info)
}

func handleDestroyVDisplay(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id <= 0 {
		writeJSON(w, 400, map[string]string{"error": "invalid displayId"})
		return
	}
	vdMu.Lock()
	vd, ok := vdHandles[id]
	delete(vdHandles, id)
	delete(vdMeta, id)
	vdMu.Unlock()
	if ok && vd != nil {
		go core.StopEncoding(id)
		vd.Destroy()
	} else {
		go core.StopEncoding(id)
		core.VdisplayDestroy(id)
	}
	writeJSON(w, 200, map[string]bool{"ok": true})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// killStaleInstances 在底座启动时杀掉所有旧的底座/agent 进程。
// 背景：AGOV 云控底座是以 root 启动的独立 app_process 进程，安装新 APK 不会替换
// 已在运行的旧进程，导致"装了新版本但跑的还是旧代码"（旧进程还占着 18821）。
// 这里在绑定端口前清理旧实例，保证每次升级/重新烧录后新代码一定生效。
func killStaleInstances() {
	self := os.Getpid()
	// 收集自身及祖先 PID，避免误杀自己的父进程链
	skip := map[int]struct{}{self: {}}
	pid := self
	for i := 0; i < 8; i++ {
		raw, err := os.ReadFile(fmt.Sprintf("/proc/%d/status", pid))
		if err != nil {
			break
		}
		for _, line := range strings.Split(string(raw), "\n") {
			if strings.HasPrefix(line, "PPid:") {
				var ppid int
				if _, err := fmt.Sscanf(line, "PPid:%d", &ppid); err == nil && ppid > 1 {
					skip[ppid] = struct{}{}
					pid = ppid
				}
			}
		}
	}
	entries, err := os.ReadDir("/proc")
	if err != nil {
		return
	}
	for _, e := range entries {
		pid, err := strconv.Atoi(e.Name())
		if err != nil || pid <= 1 {
			continue
		}
		if _, ok := skip[pid]; ok {
			continue
		}
		raw, err := os.ReadFile(fmt.Sprintf("/proc/%d/cmdline", pid))
		if err != nil || len(raw) == 0 {
			continue
		}
		cmd := strings.ReplaceAll(string(raw), "\x00", " ")
		// 只匹配底座/agent 相关进程，避免误杀普通 App
		if !strings.Contains(cmd, "dev.agov.server.Main") &&
			!strings.Contains(cmd, "libagov_script.so") &&
			!strings.Contains(cmd, "/data/local/tmp/agov-") {
			continue
		}
		if kerr := syscall.Kill(pid, syscall.SIGKILL); kerr == nil {
			log.Printf("[agent] killed stale instance pid=%d cmd=%s", pid, strings.TrimSpace(cmd))
		}
	}
}
