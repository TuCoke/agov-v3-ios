package apkctl

import (
	"image"

	"net"

	"sync"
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
func Connect() (*Session, error) { var r0 *Session; var r1 error; return r0, r1 }

func (s *Session) Ready() error { var r0 error; return r0 }

// Send publishes a message or a presentation update (message, web, web.html, hud, or imgui).
func (s *Session) Send(kind, contextID, message string) error { var r0 error; return r0 }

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
	var r0 error
	return r0
}

// Preview sends one frame to the ImGui panel. Use a contextID per display.
// The host reports preview.tap events in source-image pixel coordinates.
func (s *Session) Preview(contextID string, frame image.Image) error { var r0 error; return r0 }

// ImGuiFrame publishes a script-rendered frame and enables pointer events.
func (s *Session) ImGuiFrame(contextID string, frame image.Image) error { var r0 error; return r0 }

type PreviewConfig struct {
	Visible bool   `json:"visible"`
	Title   string `json:"title"`
	X       int    `json:"x"`
	Y       int    `json:"y"`
	Width   int    `json:"width"`
	Height  int    `json:"height"`
}

func (s *Session) ConfigurePreview(id string, config PreviewConfig) error { var r0 error; return r0 }

func (s *Session) DisplayPreviewFrame(id string, frame image.Image) error { var r0 error; return r0 }

// Next blocks until the host sends a lifecycle event or the session closes.
func (s *Session) Next() (Event, error) { var r0 Event; var r1 error; return r0, r1 }

func (s *Session) Close() error { var r0 error; return r0 }
