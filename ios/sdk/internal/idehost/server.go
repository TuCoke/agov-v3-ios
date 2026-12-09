//go:build android || ios

// Package idehost is the private, authenticated IDE device transport.
package idehost

import (
	"context"
	"crypto/subtle"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"gomaton.dev/sdk/app"
	"gomaton.dev/sdk/images"
	"gomaton.dev/sdk/internal/packetbudget"
	"gomaton.dev/sdk/internal/stream"
	"gomaton.dev/sdk/motion"
	"gomaton.dev/sdk/uiacc"
	"gomaton.dev/sdk/vdisplay"
	"image/png"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"time"
)

type config struct {
	Token string
	Port  int
}
type node struct {
	Depth     int    `json:"depth"`
	Text      string `json:"text"`
	Desc      string `json:"desc"`
	ID        string `json:"id"`
	Class     string `json:"cls"`
	Package   string `json:"pkg"`
	Clickable bool   `json:"clickable"`
	Bounds    string `json:"bounds"`
	X1        int    `json:"x1"`
	Y1        int    `json:"y1"`
	X2        int    `json:"x2"`
	Y2        int    `json:"y2"`
}
type server struct {
	hostOnly         bool
	input            sync.Mutex
	video            sync.Mutex
	pressed          bool
	display, x, y    int
	nativeW, nativeH int
	inputAt          time.Time
}

func init() {
	go func() {
		// Android restores app_process's environment at AGOVRun, after Go init.
		for i := 0; i < 40; i++ {
			raw, err := os.ReadFile(filepath.Join(resourceDirectory(), ".agov-inspector.json"))
			var c config
			if err != nil && len(os.Getenv("AGOV_DEV_TOKEN")) == 64 {
				c = config{Token: os.Getenv("AGOV_DEV_TOKEN"), Port: 8832}
				raw, err = json.Marshal(c)
			}
			if err == nil && json.Unmarshal(raw, &c) == nil && len(c.Token) == 64 && c.Port >= 1024 && c.Port <= 65535 {
				listener, err := net.Listen("tcp4", fmt.Sprintf("127.0.0.1:%d", c.Port))
				if err != nil {
					fmt.Fprintln(os.Stderr, "IDE inspector:", err)
					return
				}
				s := new(server)
				s.hostOnly = c.Port == 8832
				go func() {
					for range time.NewTicker(time.Second).C {
						s.input.Lock()
						if s.pressed && time.Since(s.inputAt) > 5*time.Second {
							s.release()
						}
						s.input.Unlock()
					}
				}()
				mux := http.NewServeMux()
				mux.HandleFunc("/", s.serve)
				h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					if subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")), []byte("Bearer "+c.Token)) != 1 {
						http.NotFound(w, r)
						return
					}
					w.Header().Set("Cache-Control", "no-store")
					mux.ServeHTTP(w, r)
				})
				srv := http.Server{ReadHeaderTimeout: 4 * time.Second, Handler: h}
				_ = srv.Serve(listener)
				return
			}
			time.Sleep(250 * time.Millisecond)
		}
	}()
}

func (s *server) serve(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.URL.Query().Get("displayId"))
	if r.URL.Query().Get("displayId") == "" {
		id = 0
		err = nil
	}
	if err != nil || id < 0 {
		http.Error(w, "Invalid displayId", 400)
		return
	}
	if id > 0 {
		if s.hostOnly {
			http.Error(w, "Run the owning script to inspect its secondary display", 409)
			return
		}
		found := false
		for _, d := range vdisplay.GetList() {
			if d.DisplayId == id {
				found = true
				break
			}
		}
		if !found {
			http.Error(w, "Display no longer exists", 404)
			return
		}
	}
	switch {
	case r.Method == "GET" && r.URL.Path == "/diagnostics":
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, nodeDiagnostics())
	case r.Method == "GET" && r.URL.Path == "/status":
		json.NewEncoder(w).Encode(map[string]any{"protocol": 1, "sdk": "agov-v3", "displayId": id})
	case r.Method == "GET" && r.URL.Path == "/displays":
		rows := []vdisplay.VdisplayInfo{{DisplayId: 0, TopPackage: app.CurrentPackage()}}
		if !s.hostOnly {
			rows = append(rows, vdisplay.GetList()...)
		}
		json.NewEncoder(w).Encode(rows)
	case r.Method == "GET" && r.URL.Path == "/screenshot":
		image := images.CaptureScreen(0, 0, 0, 0, id)
		if image == nil {
			http.Error(w, "No pixels from requested display", 503)
			return
		}
		w.Header().Set("Content-Type", "image/png")
		_ = png.Encode(w, image)
	case r.Method == "GET" && r.URL.Path == "/inspect":
		u := uiacc.New(id)
		if u == nil {
			http.Error(w, "Accessibility unavailable", 503)
			return
		}
		defer u.Release()
		rows := []node{}
		for _, n := range u.Find() {
			b := n.GetBounds()
			rows = append(rows, node{Text: n.GetText(), Desc: n.GetDesc(), ID: n.GetId(), Class: n.GetClassName(), Package: n.GetPackageName(), Clickable: n.GetClickable(), Bounds: fmt.Sprintf("[%d,%d][%d,%d]", b.Left, b.Top, b.Right, b.Bottom), X1: b.Left, Y1: b.Top, X2: b.Right, Y2: b.Bottom})
		}
		json.NewEncoder(w).Encode(rows)
	case r.Method == "POST" && r.URL.Path == "/touch":
		var p struct {
			Action        string
			X, Y          int
			Width, Height int
		}
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 2048)).Decode(&p) != nil || p.X < 0 || p.Y < 0 {
			http.Error(w, "Invalid touch", 400)
			return
		}
		s.input.Lock()
		defer s.input.Unlock()
		if p.Width < 0 || p.Height < 0 || p.Width > 8192 || p.Height > 8192 || (p.Width == 0) != (p.Height == 0) || (p.Width > 0 && (p.X >= p.Width || p.Y >= p.Height)) {
			http.Error(w, "Invalid source dimensions", 400)
			return
		}
		s.inputAt = time.Now()
		switch p.Action {
		case "down", "click":
			frame := images.CaptureScreen(0, 0, 0, 0, id)
			if frame != nil {
				s.nativeW, s.nativeH = frame.Bounds().Dx(), frame.Bounds().Dy()
			}
			if p.Width > 0 && p.Height > 0 && frame != nil {
				p.X = p.X * s.nativeW / p.Width
				p.Y = p.Y * s.nativeH / p.Height
			}
			if frame == nil || p.X >= frame.Bounds().Dx() || p.Y >= frame.Bounds().Dy() {
				http.Error(w, "Touch outside requested display", 409)
				return
			}
			s.release()
			s.display, s.x, s.y = id, p.X, p.Y
			motion.TouchDown(p.X, p.Y, 0, id)
			s.pressed = true
			if p.Action == "click" {
				s.release()
			}
		case "move", "up", "cancel":
			if !s.pressed || s.display != id {
				http.Error(w, "Touch belongs to another gesture/display", 409)
				return
			}
			if p.Width > 0 && p.Height > 0 {
				p.X = p.X * s.nativeW / p.Width
				p.Y = p.Y * s.nativeH / p.Height
			}
			p.X = max(0, min(p.X, s.nativeW-1))
			p.Y = max(0, min(p.Y, s.nativeH-1))
			s.x, s.y = p.X, p.Y
			if p.Action == "move" {
				motion.TouchMove(p.X, p.Y, 0, id)
			} else {
				s.release()
			}
		default:
			http.Error(w, "Invalid action", 400)
			return
		}
		json.NewEncoder(w).Encode(map[string]bool{"submitted": true})
	case r.Method == "GET" && r.URL.Path == "/h264":
		s.encode(w, r, id)
	default:
		http.NotFound(w, r)
	}
}

func (s *server) release() {
	if s.pressed {
		motion.TouchUp(s.x, s.y, 0, s.display)
		s.pressed = false
	}
}
func (s *server) encode(w http.ResponseWriter, r *http.Request, id int) {
	if !s.video.TryLock() {
		http.Error(w, "Encoder is busy", 409)
		return
	}
	defer s.video.Unlock()
	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()
	packets := make(chan []byte, 4)
	budget := packetbudget.New(8 << 20)
	done := make(chan error, 1)
	go func() {
		done <- stream.CapturePackets(ctx, stream.Config{DisplayID: id, Width: 720, Height: 1280, Bitrate: 1500000, FPS: 15}, func(b []byte) error {
			if !budget.Acquire(len(b)) {
				return errors.New("Video byte budget exceeded")
			}
			select {
			case packets <- b:
				return nil
			case <-ctx.Done():
				budget.Release(len(b))
				return ctx.Err()
			default:
				budget.Release(len(b))
				return errors.New("Video consumer cannot keep up")
			}
		})
	}()
	defer func() {
		cancel()
		<-done
		for {
			select {
			case b := <-packets:
				budget.Release(len(b))
			default:
				s.input.Lock()
				s.release()
				s.input.Unlock()
				return
			}
		}
	}()
	// Validate the encoder before committing response headers.
	var first []byte
	select {
	case first = <-packets:
	case err := <-done:
		done <- err
		http.Error(w, fmt.Sprint(err), 503)
		return
	case <-ctx.Done():
		return
	case <-time.After(10 * time.Second):
		http.Error(w, "No encoder packets", 504)
		return
	}
	w.Header().Set("Content-Type", "application/octet-stream")
	w.WriteHeader(200)
	send := func(b []byte) error {
		_ = http.NewResponseController(w).SetWriteDeadline(time.Now().Add(3 * time.Second))
		if len(b) == 0 || len(b) > 16<<20 {
			return errors.New("Invalid packet")
		}
		var n [4]byte
		binary.BigEndian.PutUint32(n[:], uint32(len(b)))
		if _, err := w.Write(n[:]); err != nil {
			return err
		}
		if _, err := w.Write(b); err != nil {
			return err
		}
		if f, ok := w.(http.Flusher); ok {
			f.Flush()
		}
		return nil
	}
	firstErr := send(first)
	budget.Release(len(first))
	if firstErr != nil {
		return
	}
	for {
		select {
		case b := <-packets:
			err := send(b)
			budget.Release(len(b))
			if err != nil {
				return
			}
		case err := <-done:
			done <- err
			return
		case <-ctx.Done():
			return
		}
	}
}
