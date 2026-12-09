package main

import (
	"bytes"
	"crypto/rand"
	"crypto/subtle"
	_ "embed"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"image/png"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

//go:embed ios_accept.html
var iosAcceptanceHTML string

// The decoder receiving packets is insufficient: a blank TVOut buffer is a
// valid H264 stream too. Require visible pixels beyond a codec edge artefact.
func visibleAcceptanceFrame(data []byte) bool {
	cfg, err := png.DecodeConfig(bytes.NewReader(data))
	if err != nil || cfg.Width <= 0 || cfg.Height <= 0 || cfg.Width > 4096 || cfg.Height > 4096 {
		return false
	}
	im, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		return false
	}
	var samples, visible int
	for y := im.Bounds().Min.Y + 2; y < im.Bounds().Max.Y-2; y += 4 {
		for x := im.Bounds().Min.X + 2; x < im.Bounds().Max.X-2; x += 4 {
			r, g, b, _ := im.At(x, y).RGBA()
			samples++
			if r > 24*257 || g > 24*257 || b > 24*257 {
				visible++
			}
		}
	}
	return visible > 4 && visible*100 > samples
}

type iosDecoderStats struct {
	Frames int
	Error  string
	PNG    []byte
}
type iosAcceptanceViewer struct {
	mu                 sync.Mutex
	url, token, active string
	results            []iosAcceptanceResult
	packets            [][]byte
	stats              iosDecoderStats
	controls           func([]byte) error
	clients            map[chan []byte]bool
}

func newIOSAcceptanceViewer(dir string) (*iosAcceptanceViewer, func(), error) {
	l, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return nil, nil, err
	}
	key := make([]byte, 24)
	if _, err = rand.Read(key); err != nil {
		l.Close()
		return nil, nil, err
	}
	v := &iosAcceptanceViewer{url: "http://" + l.Addr().String(), token: hex.EncodeToString(key), clients: map[chan []byte]bool{}}
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		fmt.Fprint(w, strings.ReplaceAll(iosAcceptanceHTML, "__AUTH_TOKEN__", v.token))
	})
	mux.HandleFunc("/state", func(w http.ResponseWriter, r *http.Request) {
		v.mu.Lock()
		defer v.mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{"active": v.active, "results": v.results, "packets": len(v.packets), "decodedFrames": v.stats.Frames, "decoderError": v.stats.Error})
	})
	auth := func(r *http.Request) bool {
		return subtle.ConstantTimeCompare([]byte(r.Header.Get("X-Acceptance-Token")), []byte(v.token)) == 1
	}
	mux.HandleFunc("/decoded", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" || !auth(r) {
			http.NotFound(w, r)
			return
		}
		var info struct {
			Case       string
			Frames     int
			Error, PNG string
		}
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 8<<20)).Decode(&info) != nil {
			w.WriteHeader(400)
			return
		}
		var image []byte
		if raw, ok := strings.CutPrefix(info.PNG, "data:image/png;base64,"); ok {
			image, _ = base64.StdEncoding.DecodeString(raw)
			cfg, e := png.DecodeConfig(bytes.NewReader(image))
			if e != nil || cfg.Width > 4096 || cfg.Height > 4096 {
				image = nil
			}
		}
		v.mu.Lock()
		if info.Case == v.active {
			v.stats = iosDecoderStats{info.Frames, info.Error, image}
		}
		v.mu.Unlock()
		w.WriteHeader(204)
	})
	mux.HandleFunc("/control", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" || !auth(r) {
			http.NotFound(w, r)
			return
		}
		var event struct {
			Phase         string
			X, Y          float64
			Width, Height int
		}
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 2048)).Decode(&event) != nil {
			w.WriteHeader(400)
			return
		}
		if event.X < 0 || event.X > 1 || event.Y < 0 || event.Y > 1 {
			w.WriteHeader(400)
			return
		}
		switch event.Phase {
		case "down", "move", "up", "ping", "stop":
		default:
			w.WriteHeader(400)
			return
		}
		v.mu.Lock()
		send := v.controls
		v.mu.Unlock()
		if send == nil {
			http.Error(w, "no live video session", 409)
			return
		}
		raw, _ := json.Marshal(event)
		if err := send(raw); err != nil {
			http.Error(w, err.Error(), 502)
			return
		}
		w.WriteHeader(204)
	})
	mux.HandleFunc("/stream", func(w http.ResponseWriter, r *http.Request) {
		flusher, ok := w.(http.Flusher)
		if !ok {
			w.WriteHeader(500)
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Cache-Control", "no-cache")
		ch := make(chan []byte, 96)
		v.mu.Lock()
		v.clients[ch] = true
		active := v.active
		history := append([][]byte(nil), v.packets...)
		v.mu.Unlock()
		defer func() { v.mu.Lock(); delete(v.clients, ch); v.mu.Unlock() }()
		reset, _ := json.Marshal(map[string]string{"case": active})
		fmt.Fprintf(w, "event: reset\ndata: %s\n\n", reset)
		for _, p := range history {
			fmt.Fprintf(w, "data: %s\n\n", base64.StdEncoding.EncodeToString(p))
		}
		flusher.Flush()
		tick := time.NewTicker(5 * time.Second)
		defer tick.Stop()
		for {
			select {
			case data := <-ch:
				if len(data) > 0 && data[0] == '{' {
					event := "reset"
					if bytes.HasPrefix(data, []byte(`{"flush":`)) {
						event = "flush"
					}
					fmt.Fprintf(w, "event: %s\ndata: %s\n\n", event, data)
				} else {
					fmt.Fprintf(w, "data: %s\n\n", base64.StdEncoding.EncodeToString(data))
				}
				flusher.Flush()
			case <-tick.C:
				fmt.Fprint(w, ": ping\n\n")
				flusher.Flush()
			case <-r.Context().Done():
				return
			}
		}
	})
	s := &http.Server{Handler: mux, ReadHeaderTimeout: 4 * time.Second}
	go s.Serve(l)
	return v, func() { s.Close() }, nil
}
func (v *iosAcceptanceViewer) setCase(name string) {
	v.mu.Lock()
	defer v.mu.Unlock()
	v.active = name
	v.packets = nil
	v.stats = iosDecoderStats{}
	raw, _ := json.Marshal(map[string]string{"case": name})
	for c := range v.clients {
		select {
		case c <- raw:
		default:
		}
	}
}
func (v *iosAcceptanceViewer) setResults(rows []iosAcceptanceResult) {
	v.mu.Lock()
	defer v.mu.Unlock()
	v.results = append([]iosAcceptanceResult(nil), rows...)
}
func (v *iosAcceptanceViewer) setControl(send func([]byte) error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	v.controls = send
}
func (v *iosAcceptanceViewer) caseName() string { v.mu.Lock(); defer v.mu.Unlock(); return v.active }
func (v *iosAcceptanceViewer) decoderStats() iosDecoderStats {
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.stats
}
func (v *iosAcceptanceViewer) packet(p []byte) {
	v.mu.Lock()
	defer v.mu.Unlock()
	copy := append([]byte(nil), p...)
	v.packets = append(v.packets, copy)
	for ch := range v.clients {
		select {
		case ch <- copy:
		default:
		}
	}
}

// Finite evidence replays must drain delayed decoder output at end of stream.
// Live video does not flush between packets.
func (v *iosAcceptanceViewer) flushDecoder() {
	v.mu.Lock()
	defer v.mu.Unlock()
	raw, _ := json.Marshal(map[string]string{"flush": v.active})
	for ch := range v.clients {
		select {
		case ch <- raw:
		default:
		}
	}
}
