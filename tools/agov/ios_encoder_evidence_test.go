package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Optional hardware evidence replay; ordinary unit tests do not start a browser.
// This decodes packets emitted by the actual SDK encoder, not synthetic H264.
func TestIOSEncoderEvidenceDecode(t *testing.T) {
	path := os.Getenv("AGOV_ENCODER_LOG")
	if path == "" {
		t.Skip("set AGOV_ENCODER_LOG to a device encoder-performance log")
	}
	chrome := os.Getenv("AGOV_TEST_CHROME")
	if chrome == "" {
		chrome = `C:\Program Files\Google\Chrome\Application\chrome.exe`
	}
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	type recording struct {
		Phase         string
		Width, Height int
		Packets       [][]byte
		Pipeline      bool
		Pattern       bool
	}
	var recordings []recording
	scan := bufio.NewScanner(f)
	scan.Buffer(make([]byte, 65536), 16<<20)
	for scan.Scan() {
		raw, ok := strings.CutPrefix(scan.Text(), "[ENCODER-STREAM] ")
		pipeline := false
		if !ok {
			raw, ok = strings.CutPrefix(scan.Text(), "[PIPELINE-STREAM] ")
			pipeline = ok
		}
		if ok {
			var r recording
			if err := json.Unmarshal([]byte(raw), &r); err != nil {
				t.Fatal(err)
			}
			r.Pipeline = pipeline
			recordings = append(recordings, r)
		}
	}
	if err := scan.Err(); err != nil {
		t.Fatal(err)
	}
	if len(recordings) != 3 {
		t.Fatalf("got %d streams, want 3", len(recordings))
	}
	out := os.Getenv("AGOV_ENCODER_DECODE_OUT")
	if out == "" {
		out = t.TempDir()
	}
	if err := os.MkdirAll(out, 0755); err != nil {
		t.Fatal(err)
	}
	v, closeViewer, err := newIOSAcceptanceViewer(out)
	if err != nil {
		t.Fatal(err)
	}
	defer closeViewer()
	cmd := backgroundCommand(chrome, "--headless=new", "--no-first-run", "--no-default-browser-check", "--autoplay-policy=no-user-gesture-required", "--user-data-dir="+t.TempDir(), v.url)
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = cmd.Process.Kill(); _ = cmd.Wait() }()
	ready := false
	for end := time.Now().Add(15 * time.Second); time.Now().Before(end); time.Sleep(100 * time.Millisecond) {
		v.mu.Lock()
		ready = len(v.clients) > 0
		v.mu.Unlock()
		if ready {
			break
		}
	}
	if !ready {
		t.Fatal("headless decoder did not connect")
	}
	var results []map[string]any
	for _, r := range recordings {
		expected := len(r.Packets)
		if r.Phase != filepath.Base(r.Phase) || r.Width <= 0 || r.Height <= 0 ||
			(!r.Pipeline && expected != 90) || (r.Pipeline && (expected < 60 || expected > 120)) {
			t.Fatal("invalid stream metadata")
		}
		v.setCase(r.Phase)
		time.Sleep(200 * time.Millisecond)
		var h264 bytes.Buffer
		for _, p := range r.Packets {
			h264.Write(p)
			v.packet(p)
			time.Sleep(time.Second / 30)
		}
		v.flushDecoder()
		var stats iosDecoderStats
		for end := time.Now().Add(8 * time.Second); time.Now().Before(end); time.Sleep(100 * time.Millisecond) {
			stats = v.decoderStats()
			if stats.Error != "" {
				t.Fatal(stats.Error)
			}
			if stats.Frames == len(r.Packets) && len(stats.PNG) > 0 {
				break
			}
		}
		if stats.Frames != expected {
			t.Fatalf("%s decoded %d/%d: %s", r.Phase, stats.Frames, expected, stats.Error)
		}
		im, err := png.Decode(bytes.NewReader(stats.PNG))
		if err != nil {
			t.Fatal(err)
		}
		if im.Bounds().Dx() != r.Width || im.Bounds().Dy() != r.Height {
			t.Fatalf("wrong decoded dimensions: %v", im.Bounds())
		}
		if r.Pipeline {
			if !visibleAcceptanceFrame(stats.PNG) {
				t.Fatalf("%s decoded a blank screen", r.Phase)
			}
			if r.Pattern {
				for _, edge := range []struct {
					y     int
					white bool
				}{{2, true}, {r.Height - 3, false}} {
					rr, gg, bb, _ := im.At(r.Width/2, edge.y).RGBA()
					for _, c := range []uint32{rr, gg, bb} {
						if (edge.white && c < 220*257) || (!edge.white && c > 35*257) {
							t.Fatalf("%s wrong top/bottom orientation at y=%d", r.Phase, edge.y)
						}
					}
				}
				for band := 0; band < 3; band++ {
					rr, gg, bb, _ := im.At(r.Width*(2*band+1)/6, r.Height/2).RGBA()
					channels := []uint32{rr, gg, bb}
					for other := 0; other < 3; other++ {
						if other != band && channels[band] <= channels[other]+100*257 {
							t.Fatalf("%s incorrect RGB band %d: %v", r.Phase, band, channels)
						}
					}
				}
			}
		} else {
			x := (89*16)%(r.Width-32) + 16
			red, green, blue, _ := im.At(x, r.Height/2).RGBA()
			if red <= green+70*257 || red <= blue+70*257 {
				t.Fatalf("%s missing final moving bar: RGB=%d,%d,%d", r.Phase, red/257, green/257, blue/257)
			}
		}
		var staticMAE *float64
		if reference := os.Getenv("AGOV_PIPELINE_REFERENCE"); r.Pipeline && reference != "" {
			data, err := os.ReadFile(filepath.Join(reference, r.Phase+".png"))
			if err != nil {
				t.Fatal(err)
			}
			previous, err := png.Decode(bytes.NewReader(data))
			if err != nil {
				t.Fatal(err)
			}
			if previous.Bounds() != im.Bounds() {
				t.Fatal("reference dimensions differ")
			}
			// Explicitly opt in only on a static home-screen test. Exclude the
			// status clock and lower animated clock icon; tolerate codec loss.
			var sum, samples float64
			for y := r.Height * 8 / 100; y < r.Height*40/100; y++ {
				for x := r.Width / 20; x < r.Width*19/20; x++ {
					a, b, c, _ := im.At(x, y).RGBA()
					p, q, s, _ := previous.At(x, y).RGBA()
					sum += math.Abs(float64(a)-float64(p)) + math.Abs(float64(b)-float64(q)) + math.Abs(float64(c)-float64(s))
					samples += 3
				}
			}
			mae := sum / samples / 257
			staticMAE = &mae
			if mae > 5 {
				t.Fatalf("%s static region RGB MAE %.3f exceeds 5/255", r.Phase, mae)
			}
			t.Logf("%s static region RGB MAE %.4f/255", r.Phase, mae)
		}
		if err := os.WriteFile(filepath.Join(out, r.Phase+".h264"), h264.Bytes(), 0644); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(out, r.Phase+".png"), stats.PNG, 0644); err != nil {
			t.Fatal(err)
		}
		results = append(results, map[string]any{"phase": r.Phase, "frames": stats.Frames, "width": r.Width, "height": r.Height, "finalBarVerified": !r.Pipeline, "visibleFrameVerified": r.Pipeline, "staticRegionRGBMAE": staticMAE, "error": stats.Error})
		t.Logf("%s decoded %d/%d; dimensions and frame content verified", r.Phase, stats.Frames, expected)
	}
	b, err := json.MarshalIndent(results, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(out, "decoder-results.json"), b, 0644); err != nil {
		t.Fatal(err)
	}
}
