//go:build ios

package main

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"image"
	"image/jpeg"
	"io"
	"log"
	"math"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"gomaton.dev/sdk/app"
	"gomaton.dev/sdk/core"
	"gomaton.dev/sdk/device"
	"gomaton.dev/sdk/images"
	"gomaton.dev/sdk/ime"
	"gomaton.dev/sdk/motion"
	"gomaton.dev/sdk/vdisplay"
)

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

type audioPacket struct {
	pts      int64
	isConfig bool
	data     []byte
}

var (
	vdMu      sync.RWMutex
	vdHandles = map[int]*vdisplay.Vdisplay{}
	vdMeta    = map[int]DisplayInfo{}

	h264Mu    sync.RWMutex
	h264EncMu sync.Mutex
	h264Subs  = map[chan []byte]struct{}{}
	h264Cfg   []byte
	h264IDR   []byte
	h264Run   bool
	h264Gen   uint64

	audioMu   sync.RWMutex
	audioSubs = map[chan audioPacket]struct{}{}
	audioCfg  []byte
)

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

func main() {
	addr := os.Getenv("AGOV_IOS_ADDR")
	if addr == "" {
		addr = "0.0.0.0:8820"
	}

	// Register v4 iOS SDK hardware H.264 callback once; cache SPS/PPS & latest IDR for instant playback.
	core.H264StreamSetCallback(func(data []byte) {
		if len(data) == 0 {
			return
		}
		cp := make([]byte, len(data))
		copy(cp, data)
		hasCfg, hasIDR := inspectH264Packet(cp)

		h264Mu.Lock()
		if hasCfg {
			h264Cfg = cp
		}
		if hasIDR {
			h264IDR = cp
		}
		for ch := range h264Subs {
			select {
			case ch <- cp:
			default:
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

	// Register v4 iOS SDK AAC audio callback.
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
	mux.HandleFunc("GET /v1/audio", handleAudioStream)
	mux.HandleFunc("POST /v1/input", handleInput)
	mux.HandleFunc("POST /v1/vdisplay/create", handleCreateVDisplay)
	mux.HandleFunc("DELETE /v1/vdisplay/{id}", handleDestroyVDisplay)

	cloudRelay := newPhoneCloudRelay("ios", addr, "agov-ios-cloud.json")
	cloudRelay.registerRoutes(mux)
	cloudRelay.Start()

	log.Printf("agov-agent-ios listening on %s", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatalf("agov-agent-ios exit: %v", err)
	}
}

func currentDisplays() []DisplayInfo {
	w, h, _, _ := device.GetDisplayInfo()
	if w <= 0 || h <= 0 {
		w, h = 1170, 2532
	}
	list := []DisplayInfo{
		{DisplayID: 0, Name: "物理主屏", Width: w, Height: h, Virtual: false},
	}
	vdMu.RLock()
	for _, info := range vdMeta {
		list = append(list, info)
	}
	vdMu.RUnlock()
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
		return 1170, 2532
	}
	return w, h
}

func handleStatus(w http.ResponseWriter, r *http.Request) {
	dw, dh, _, _ := device.GetDisplayInfo()
	writeJSON(w, 200, map[string]any{
		"ok":       true,
		"running":  true,
		"agent":    "agov-agent-ios-v4",
		"version":  "4.0.0",
		"model":    "iPhone (AGOV v4)",
		"wifiIp":   device.GetIp(),
		"width":    dw,
		"height":   dh,
		"battery":  device.GetBattery(),
		"displays": currentDisplays(),
	})
}

func handleApps(w http.ResponseWriter, r *http.Request) {
	incSys := r.URL.Query().Get("system") == "1"
	rawList := app.GetList(incSys)
	type appItem struct {
		PackageName string `json:"packageName"`
		Label       string `json:"label"`
		System      bool   `json:"system"`
	}
	out := make([]appItem, 0, len(rawList))
	for _, a := range rawList {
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

func handleAppAction(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Action      string `json:"action"`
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
		app.ForceStop(pkg)
		writeJSON(w, 200, map[string]any{"ok": true, "output": "stopped"})
	case "clear":
		app.Clear(pkg)
		writeJSON(w, 200, map[string]any{"ok": true, "output": "cleared"})
	case "uninstall":
		app.Uninstall(pkg)
		writeJSON(w, 200, map[string]any{"ok": true, "output": "uninstalled"})
	default:
		writeJSON(w, 400, map[string]string{"error": "unsupported action: " + req.Action})
	}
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
	dur := 20 * time.Second
	if req.TimeoutMs > 0 {
		dur = time.Duration(req.TimeoutMs) * time.Millisecond
	}
	ctx, cancel := context.WithTimeout(r.Context(), dur)
	defer cancel()
	cmd := exec.CommandContext(ctx, "/bin/sh", "-c", cmdStr)
	out, err := cmd.CombinedOutput()
	resp := map[string]any{"ok": err == nil, "output": strings.TrimSpace(string(out))}
	if err != nil {
		resp["error"] = err.Error()
	}
	writeJSON(w, 200, resp)
}

func handleFilesList(w http.ResponseWriter, r *http.Request) {
	dir := r.URL.Query().Get("dir")
	if dir == "" || dir == "/sdcard/Download" || dir == "/sdcard" {
		dir = "/var/mobile/Documents"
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
	if strings.HasPrefix(dst, "/sdcard/") {
		dst = "/var/mobile/Documents/" + filepath.Base(dst)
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

// handleStream pushes length-prefixed JPEG frames with static-frame hash skip for low-bandwidth screen wall & virtual displays.
func handleStream(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		writeJSON(w, 500, map[string]string{"error": "streaming unsupported"})
		return
	}
	displayID, _ := strconv.Atoi(r.URL.Query().Get("displayId"))
	maxWidth, _ := strconv.Atoi(r.URL.Query().Get("maxWidth"))
	if maxWidth <= 0 {
		maxWidth = 360
	}
	quality, _ := strconv.Atoi(r.URL.Query().Get("quality"))
	if quality <= 0 || quality > 95 {
		quality = 48
	}
	fps, _ := strconv.Atoi(r.URL.Query().Get("fps"))
	if fps <= 0 || fps > 30 {
		fps = 8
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
		src := images.CaptureScreen(0, 0, 0, 0, displayID)
		if src != nil {
			sw, sh := src.Rect.Dx(), src.Rect.Dy()
			if sw > 0 && sh > 0 {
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
				if h != lastHash || unchangedTicks >= 20 {
					lastHash = h
					unchangedTicks = 0
					dw, dh := sw, sh
					if sw > maxWidth {
						dw = maxWidth
						dh = int(math.Round(float64(sh) * float64(dw) / float64(sw)))
					}
					if scaled == nil || scaled.Rect.Dx() != dw || scaled.Rect.Dy() != dh {
						scaled = image.NewRGBA(image.Rect(0, 0, dw, dh))
					}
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
				} else {
					unchangedTicks++
				}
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

func handleH264Stream(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		writeJSON(w, 500, map[string]string{"error": "streaming unsupported"})
		return
	}
	size, _ := strconv.Atoi(r.URL.Query().Get("size"))
	if size <= 0 {
		size = 1280
	}
	bitrate, _ := strconv.Atoi(r.URL.Query().Get("bitrate"))
	if bitrate <= 0 {
		bitrate = 3000000
	}
	fps, _ := strconv.Atoi(r.URL.Query().Get("fps"))
	if fps <= 0 {
		fps = 30
	}
	framed := r.URL.Query().Get("framed") == "1"

	ch := make(chan []byte, 48)
	h264Mu.Lock()
	needStart := !h264Run
	h264Subs[ch] = struct{}{}
	h264Gen++
	myGen := h264Gen
	cachedCfg := h264Cfg
	cachedIDR := h264IDR
	if needStart {
		h264Run = true
		h264Cfg = nil
		h264IDR = nil
		cachedCfg = nil
		cachedIDR = nil
	}
	h264Mu.Unlock()

	if needStart {
		go func(gen uint64) {
			h264EncMu.Lock()
			core.StopEncoding()
			core.SetEncoderParams(size, bitrate, fps)
			core.StartEncoding()
			h264EncMu.Unlock()
		}(myGen)
	}

	defer func() {
		h264Mu.Lock()
		delete(h264Subs, ch)
		stopGen := h264Gen
		shouldStop := len(h264Subs) == 0
		h264Mu.Unlock()
		if shouldStop {
			go func(gen uint64) {
				time.Sleep(1500 * time.Millisecond)
				h264Mu.Lock()
				doStop := len(h264Subs) == 0 && h264Gen == gen && h264Run
				if doStop {
					h264Run = false
					h264Cfg = nil
					h264IDR = nil
				}
				h264Mu.Unlock()
				if doStop {
					h264EncMu.Lock()
					core.StopEncoding()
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
		vd.Destroy()
	} else {
		core.VdisplayDestroy(id)
	}
	writeJSON(w, 200, map[string]bool{"ok": true})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
