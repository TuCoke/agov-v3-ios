//go:build sdkprobe

package main

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"gomaton.dev/sdk/device"
	"gomaton.dev/sdk/motion"
)

var evidenceKey = regexp.MustCompile("^[a-f0-9]{32}$")

// Only the diagnostic build serves its own test artifacts. The bearer is
// generated on the workstation per run and is never included in the URL.
func evidenceHandler(dir string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		key, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		if r.Method == "POST" && r.URL.Path == "/preview-control" && ok && evidenceKey.MatchString(key) && key == os.Getenv("AGOV_DEVICE_RUN") {
			previewControl(w, r)
			return
		}
		if r.Method != "GET" || !ok || !evidenceKey.MatchString(key) {
			http.NotFound(w, r)
			return
		}
		var file string
		switch r.URL.Path {
		case "/result":
			file = "sdk-" + key + ".json"
		case "/trace":
			file = "sdk-trace-" + key + ".log"
		case "/clip":
			file = "sdk-" + key + ".h264"
		case "/coverage":
			folder := filepath.Join(dir, "sdk-coverage-"+key)
			entries, err := os.ReadDir(folder)
			if err != nil {
				http.NotFound(w, r)
				return
			}
			var buf bytes.Buffer
			z := zip.NewWriter(&buf)
			for _, e := range entries {
				if !e.Type().IsRegular() || !(strings.HasPrefix(e.Name(), "covmeta.") || strings.HasPrefix(e.Name(), "covcounters.")) {
					continue
				}
				b, err := os.ReadFile(filepath.Join(folder, e.Name()))
				if err != nil {
					http.Error(w, "coverage read failed", 500)
					return
				}
				dst, err := z.Create(e.Name())
				if err == nil {
					_, err = dst.Write(b)
				}
				if err != nil {
					http.Error(w, "coverage archive failed", 500)
					return
				}
			}
			if err := z.Close(); err != nil {
				http.Error(w, "coverage archive failed", 500)
				return
			}
			w.Write(buf.Bytes())
			return
		default:
			http.NotFound(w, r)
			return
		}
		f, err := os.Open(filepath.Join(dir, file))
		if err != nil {
			http.NotFound(w, r)
			return
		}
		defer f.Close()
		if r.URL.Path == "/trace" {
			if st, err := f.Stat(); err == nil && st.Size() > 8192 {
				f.Seek(-8192, io.SeekEnd)
			}
		}
		io.Copy(w, f)
	}
}

// Acceptance-only control of the preview created by this run. It is not a
// public SDK endpoint and cannot select arbitrary apps or other displays.
func previewControl(w http.ResponseWriter, r *http.Request) {
	var cmd struct {
		Operation string `json:"operation"`
		X         int    `json:"x"`
		Y         int    `json:"y"`
		X2        int    `json:"x2"`
		Y2        int    `json:"y2"`
		Value     int    `json:"value"`
	}
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 2048))
	d.DisallowUnknownFields()
	if err := d.Decode(&cmd); err != nil {
		http.Error(w, "Invalid command", 400)
		return
	}
	localPreviewLock.Lock()
	defer localPreviewLock.Unlock()
	v := localPreview
	if v == nil {
		http.Error(w, "No preview for this run", 409)
		return
	}
	id := v.GetDisplayId()
	switch cmd.Operation {
	case "tap", "swipe":
		for _, p := range [][2]int{{cmd.X, cmd.Y}, {cmd.X2, cmd.Y2}} {
			if p[0] < 0 || p[0] >= 1080 || p[1] < 0 || p[1] >= 1920 {
				http.Error(w, "Coordinates outside display", 400)
				return
			}
		}
		if cmd.Operation == "tap" {
			motion.Click(cmd.X, cmd.Y, 0, id)
		} else {
			motion.Swipe(cmd.X, cmd.Y, cmd.X2, cmd.Y2, 500, 0, id)
		}
	case "size":
		if cmd.Value < 5 || cmd.Value > 100 {
			http.Error(w, "Invalid size", 400)
			return
		}
		v.SetPreviewWindowSize(cmd.Value)
	case "status":
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{"screenOn": device.IsScreenOn(), "displayId": id})
		return
	case "home":
		motion.Home()
	case "screen-tap":
		width, height, _, _ := device.GetDisplayInfo()
		if cmd.X < 0 || cmd.X >= width || cmd.Y < 0 || cmd.Y >= height {
			http.Error(w, "Coordinates outside main screen", 400)
			return
		}
		motion.Click(cmd.X, cmd.Y, 0)
	case "position":
		v.SetPreviewWindowPos(cmd.X, cmd.Y)
	case "hide":
		v.HidePreviewWindow()
	case "show":
		v.ShowPreviewWindow()
	default:
		http.Error(w, "Unknown operation", 400)
		return
	}
	fmt.Printf("[preview-control] submitted operation=%s displayId=%d x=%d y=%d\n", cmd.Operation, id, cmd.X, cmd.Y)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{"status": "submitted", "displayId": id})
}

func startEvidence(dir string) error {
	l, err := net.Listen("tcp4", "127.0.0.1:48658")
	if err != nil {
		return err
	}
	s := &http.Server{Handler: evidenceHandler(dir), ReadHeaderTimeout: 4 * time.Second, WriteTimeout: 30 * time.Second, IdleTimeout: 4 * time.Second, MaxHeaderBytes: 4096}
	go func() {
		if err := s.Serve(l); err != nil {
			fmt.Println("USB evidence:", err)
		}
	}()
	return nil
}
