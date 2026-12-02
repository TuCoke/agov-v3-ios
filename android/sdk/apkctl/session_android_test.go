//go:build android

package apkctl

import (
	"bytes"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"image"
	"image/jpeg"
	"io"
	"net"
	"strings"
	"testing"
	"time"
)

func pipeSession(t *testing.T) (*Session, net.Conn) {
	a, b := net.Pipe()
	a.SetDeadline(time.Now().Add(3 * time.Second))
	b.SetDeadline(time.Now().Add(3 * time.Second))
	t.Cleanup(func() { a.Close(); b.Close() })
	return &Session{conn: a}, b
}
func packet(t *testing.T, send func() error, peer net.Conn) Event {
	t.Helper()
	sent := make(chan error, 1)
	go func() { sent <- send() }()
	var n uint32
	if err := binary.Read(peer, binary.BigEndian, &n); err != nil {
		t.Fatal(err)
	}
	if n == 0 || n > 2<<20 {
		t.Fatal(n)
	}
	body := make([]byte, n)
	if _, err := io.ReadFull(peer, body); err != nil {
		t.Fatal(err)
	}
	var ev Event
	if err := json.Unmarshal(body, &ev); err != nil {
		t.Fatal(err)
	}
	if err := <-sent; err != nil {
		t.Fatal(err)
	}
	return ev
}
func TestFrameChannels(t *testing.T) {
	s, c := pipeSession(t)
	img := image.NewNRGBA(image.Rect(0, 0, 27, 19))
	for kind, send := range map[string]func(string, image.Image) error{"preview": s.Preview, "imgui.frame": s.ImGuiFrame, "vdisplay.frame": s.DisplayPreviewFrame} {
		if send("", img) == nil || send("ctx", nil) == nil || send("ctx", image.NewNRGBA(image.Rectangle{})) == nil {
			t.Fatal("accepted invalid frame", kind)
		}
		got := packet(t, func() error { return send("ctx", img) }, c)
		raw, err := base64.StdEncoding.DecodeString(got.Message)
		if err != nil {
			t.Fatal(err)
		}
		im, err := jpeg.Decode(bytes.NewReader(raw))
		if err != nil || im.Bounds() != img.Bounds() || got.Kind != kind || got.ContextID != "ctx" {
			t.Fatal(kind, err)
		}
	}
}
func TestPreviewConfigAndGesture(t *testing.T) {
	s, c := pipeSession(t)
	cfg := PreviewConfig{Visible: true, Title: "Browser", X: 8, Y: 12, Width: 480, Height: 320}
	ev := packet(t, func() error { return s.ConfigurePreview("win", cfg) }, c)
	var got PreviewConfig
	if json.Unmarshal([]byte(ev.Message), &got) != nil || got != cfg || ev.Kind != "vdisplay.config" || ev.ContextID != "win" {
		t.Fatal(ev)
	}
	ev = packet(t, func() error {
		return s.Gesture("tap", 231, []Stroke{{Points: []Point{{9, 11}, {20, 50}}, DurationMillis: 90}})
	}, c)
	if ev.Kind != "gesture" || ev.ContextID != "tap" || ev.Message != `{"displayId":231,"strokes":[{"points":[{"x":9,"y":11},{"x":20,"y":50}],"startMillis":0,"durationMillis":90}]}` {
		t.Fatal(ev)
	}
	if s.Send("unknown", "ctx", "") == nil || s.Send("message", "ctx", strings.Repeat("x", maxMessage)) == nil {
		t.Fatal("invalid message accepted")
	}
}
func TestReadInvalidWire(t *testing.T) {
	for _, data := range [][]byte{{0, 0, 0, 0}, {0xff, 0xff, 0xff, 0xff}, {0, 0, 0, 8, 'x'}, {0, 0, 0, 2, '[', ']'}, {0, 0}} {
		s, c := pipeSession(t)
		go func() { c.Write(data); c.Close() }()
		if _, err := s.Next(); err == nil {
			t.Fatal("accepted invalid wire", data)
		}
	}
}
