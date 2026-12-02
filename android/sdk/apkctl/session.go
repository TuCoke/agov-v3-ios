//go:build android

package apkctl

import (
	"bytes"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/jpeg"
	"io"
	"net"
	"os"
	"strings"
	"sync"
	"time"
)

const maxMessage = 64 << 10

// Event is a message exchanged between the APK host and its script.
type Event struct {
	Kind      string `json:"kind"`
	ContextID string `json:"contextId,omitempty"`
	Message   string `json:"message,omitempty"`
}

// Session belongs to one invocation of a packaged script.
type Session struct {
	conn    net.Conn
	writeMu sync.Mutex
	readMu  sync.Mutex
}

// Connect opens the private host channel. Call Ready after script initialization.
func Connect() (*Session, error) {
	name := os.Getenv("AGOV_HOST_SOCKET")
	if !strings.HasPrefix(name, "agov-host-") || len(name) > 90 {
		return nil, errors.New("apkctl: APK host unavailable")
	}
	conn, err := net.DialTimeout("unix", "@"+name, 3*time.Second)
	if err != nil {
		return nil, fmt.Errorf("apkctl: %w", err)
	}
	return &Session{conn: conn}, nil
}

func (s *Session) Ready() error { return s.send(Event{Kind: "ready"}) }

// Send publishes a message or a presentation update (message, web, web.html, hud, or imgui).
func (s *Session) Send(kind, contextID, message string) error {
	switch kind {
	case "message", "web", "web.html", "hud", "imgui":
		return s.send(Event{Kind: kind, ContextID: contextID, Message: message})
	default:
		return fmt.Errorf("apkctl: unsupported event %q", kind)
	}
}

// Point and Stroke are display-pixel coordinates and timing for a host gesture.
type Point struct {
	X int `json:"x"`
	Y int `json:"y"`
}

type Stroke struct {
	Points         []Point `json:"points"`
	StartMillis    int     `json:"startMillis"`
	DurationMillis int     `json:"durationMillis"`
}

// Gesture asks the host accessibility service to dispatch one or more strokes.
// Next returns a gesture.result event tagged with contextID.
func (s *Session) Gesture(contextID string, displayID int, strokes []Stroke) error {
	payload, err := json.Marshal(struct {
		DisplayID int      `json:"displayId"`
		Strokes   []Stroke `json:"strokes"`
	}{displayID, strokes})
	if err != nil {
		return err
	}
	return s.send(Event{Kind: "gesture", ContextID: contextID, Message: string(payload)})
}

// Preview sends one frame to the ImGui panel. Use a contextID per display.
// The host reports preview.tap events in source-image pixel coordinates.
func (s *Session) Preview(contextID string, frame image.Image) error {
	return s.sendFrame("preview", contextID, frame)
}

// ImGuiFrame publishes a script-rendered frame and enables pointer events.
func (s *Session) ImGuiFrame(contextID string, frame image.Image) error {
	return s.sendFrame("imgui.frame", contextID, frame)
}

type PreviewConfig struct {
	Visible bool   `json:"visible"`
	Title   string `json:"title"`
	X       int    `json:"x"`
	Y       int    `json:"y"`
	Width   int    `json:"width"`
	Height  int    `json:"height"`
}

func (s *Session) ConfigurePreview(id string, config PreviewConfig) error {
	body, err := json.Marshal(config)
	if err != nil {
		return err
	}
	return s.send(Event{Kind: "vdisplay.config", ContextID: id, Message: string(body)})
}

func (s *Session) DisplayPreviewFrame(id string, frame image.Image) error {
	return s.sendFrame("vdisplay.frame", id, frame)
}

func (s *Session) sendFrame(kind, contextID string, frame image.Image) error {
	if frame == nil || contextID == "" {
		return errors.New("apkctl: preview requires a frame and context ID")
	}
	bounds := frame.Bounds()
	if bounds.Dx() <= 0 || bounds.Dy() <= 0 || bounds.Dx() > 4096 || bounds.Dy() > 4096 ||
		int64(bounds.Dx())*int64(bounds.Dy()) > 8<<20 {
		return errors.New("apkctl: invalid preview dimensions")
	}
	var encoded bytes.Buffer
	if err := jpeg.Encode(&encoded, frame, &jpeg.Options{Quality: 75}); err != nil {
		return err
	}
	return s.send(Event{Kind: kind, ContextID: contextID, Message: base64.StdEncoding.EncodeToString(encoded.Bytes())})
}

func (s *Session) send(event Event) error {
	body, err := json.Marshal(event)
	if err != nil {
		return err
	}
	limit := maxMessage
	if event.Kind == "preview" || event.Kind == "imgui.frame" || event.Kind == "vdisplay.frame" {
		limit = 2 << 20
	}
	if len(body) > limit {
		return errors.New("apkctl: event exceeds size limit")
	}
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	if err = s.conn.SetWriteDeadline(time.Now().Add(3 * time.Second)); err != nil {
		return err
	}
	packet := binary.BigEndian.AppendUint32(nil, uint32(len(body)))
	packet = append(packet, body...)
	n, err := s.conn.Write(packet)
	if err == nil && n != len(packet) {
		return io.ErrShortWrite
	}
	return err
}

// Next blocks until the host sends a lifecycle event or the session closes.
func (s *Session) Next() (Event, error) {
	s.readMu.Lock()
	defer s.readMu.Unlock()
	var event Event
	var header [4]byte
	if _, err := io.ReadFull(s.conn, header[:]); err != nil {
		return event, err
	}
	size := binary.BigEndian.Uint32(header[:])
	if size == 0 || size > maxMessage {
		return event, errors.New("apkctl: invalid frame size")
	}
	body := make([]byte, size)
	if _, err := io.ReadFull(s.conn, body); err != nil {
		return event, err
	}
	err := json.Unmarshal(body, &event)
	return event, err
}

func (s *Session) Close() error { return s.conn.Close() }
