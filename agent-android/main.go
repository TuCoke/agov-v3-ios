package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"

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

var (
	vdMu       sync.RWMutex
	vdHandles  = map[int]*vdisplay.Vdisplay{}
	vdMeta     = map[int]DisplayInfo{}
)

func main() {
	addr := os.Getenv("AGOV_AGENT_ADDR")
	if addr == "" {
		addr = "0.0.0.0:18821"
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /v1/status", handleStatus)
	mux.HandleFunc("GET /v1/screenshot", handleScreenshot)
	mux.HandleFunc("POST /v1/input", handleInput)
	mux.HandleFunc("POST /v1/vdisplay/create", handleCreateVDisplay)
	mux.HandleFunc("DELETE /v1/vdisplay/{id}", handleDestroyVDisplay)

	log.Printf("agov-agent listening on %s", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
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

func handleStatus(w http.ResponseWriter, r *http.Request) {
	dw, dh, _, _ := device.GetDisplayInfo()
	writeJSON(w, 200, map[string]any{
		"ok":       true,
		"agent":    "agov-agent-v4",
		"wifiIp":   device.GetIp(),
		"width":    dw,
		"height":   dh,
		"battery":  device.GetBattery(),
		"displays": currentDisplays(),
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
		vd.Destroy()
	}
	writeJSON(w, 200, map[string]bool{"ok": true})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
