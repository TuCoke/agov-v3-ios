// Package nativeoverlay transports diagnostic state without entering business-pause checkpoints.
package nativeoverlay

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"gomaton.dev/sdk/internal/bridge"
	"strings"
	"sync"
	"unicode/utf8"
)

const (
	Console    = 1
	HUD        = 2
	Create     = 1
	Destroy    = 2
	Visible    = 3
	Append     = 4
	Clear      = 5
	Size       = 6
	Position   = 7
	Background = 8
	TextColor  = 9
	TextSize   = 10
	HUDText    = 11
	HUDRect    = 12
)

type Window struct {
	mu              sync.Mutex
	generation      uint32
	kind, id        int
	visible, closed bool
}

func New(kind int) *Window {
	w := &Window{kind: kind}
	w.id = w.send(Create, "[]")
	w.visible = w.id > 0
	return w
}
func (w *Window) Command(op int, args any) {
	if w == nil {
		return
	}
	data, err := json.Marshal(args)
	if err != nil {
		return
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.closed || w.id <= 0 {
		return
	}
	w.send(op, string(data))
}
func (w *Window) SetVisible(visible bool) {
	if w == nil {
		return
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.closed || w.id <= 0 {
		return
	}
	data := "[0]"
	if visible {
		data = "[1]"
	}
	if w.send(Visible, data) > 0 {
		w.visible = visible
	}
}
func (w *Window) IsVisible() bool {
	if w == nil {
		return false
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.visible && !w.closed
}
func (w *Window) Destroy() {
	if w == nil {
		return
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.closed {
		return
	}
	w.closed = true
	w.visible = false
	if w.id > 0 {
		w.send(Destroy, "[]")
	}
}

// Limit transport/layout work without splitting a UTF-8 code point.
func Bounded(text string, limit int) string {
	text = strings.ToValidUTF8(text, "�")
	if len(text) <= limit {
		return text
	}
	n := limit - len("…")
	if n < 0 {
		return ""
	}
	for n > 0 && !utf8.RuneStart(text[n]) {
		n--
	}
	return text[:n] + "…"
}

func (w *Window) send(op int, data string) int {
	reply, gen, ok := bridge.ExecAt(fmt.Sprintf("overlay.command %d %d %d %s", w.kind, w.id, op, base64.StdEncoding.EncodeToString([]byte(data))), w.generation)
	var id int
	if !ok {
		return 0
	}
	if _, err := fmt.Sscanf(reply, "ok %d", &id); err != nil {
		return 0
	}
	w.generation = gen
	return id
}
