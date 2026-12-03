//go:build android

// Package hud displays native, touch-through Android status panels.
package hud

import (
	"errors"
	"gomaton.dev/sdk/apkctl"
	"gomaton.dev/sdk/internal/nativeoverlay"
	"strings"
	"sync"
)

// TextItem is one colored segment. Empty TextColor follows the system theme.
type TextItem struct {
	TextColor string
	Text      string
}
type HUD struct {
	window               *nativeoverlay.Window
	session              *apkctl.Session
	contextID            string
	mu                   sync.Mutex
	items                []TextItem
	destroyed, isVisible bool
}

// New anchors an fixed-height panel above the navigation area with system-scaled text.
func New() *HUD { return &HUD{window: nativeoverlay.New(nativeoverlay.HUD)} }
func (h *HUD) Destroy() {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.destroyed {
		return
	}
	h.destroyed = true
	h.isVisible = false
	if h.session != nil {
		_ = h.session.Send("hud", h.contextID, "")
		return
	}
	h.window.Destroy()
}
func (h *HUD) SetText(items []TextItem) *HUD {
	if h.window == nil {
		h.mu.Lock()
		h.items = append([]TextItem(nil), items...)
		h.mu.Unlock()
		return h
	}
	capacity := len(items)
	if capacity > 1024 {
		capacity = 1024
	}
	parts := make([][]string, 0, capacity)
	remaining := 65536
	for _, item := range items {
		if remaining <= 0 || len(parts) >= 1024 {
			break
		}
		if item.Text == "" {
			continue
		}
		text := nativeoverlay.Bounded(item.Text, remaining)
		remaining -= len(text)
		parts = append(parts, []string{text, item.TextColor})
	}
	h.window.Command(nativeoverlay.HUDText, parts)
	return h
}

// SetPosition keeps the original pixel rectangle semantics, including an explicit fixed height.
func (h *HUD) SetPosition(x1, y1, x2, y2 int) *HUD {
	h.window.Command(nativeoverlay.HUDRect, []int{x1, y1, x2, y2})
	return h
}
func (h *HUD) SetBackgroundColor(color string) *HUD {
	h.window.Command(nativeoverlay.Background, []string{color})
	return h
}

// SetTextSize uses pixels for an explicit value; non-positive restores the default 14sp style.
func (h *HUD) SetTextSize(size int) *HUD {
	h.window.Command(nativeoverlay.TextSize, []int{size})
	return h
}
func (h *HUD) Show() {
	_ = h.ShowWithError()
}

func (h *HUD) Hide() { _ = h.HideWithError() }

func NewForSession(s *apkctl.Session, id string) *HUD { return &HUD{session: s, contextID: id} }
func (h *HUD) ShowWithError() error                   { return h.setVisible(true) }
func (h *HUD) HideWithError() error                   { return h.setVisible(false) }
func (h *HUD) setVisible(visible bool) error {
	if h == nil {
		return errors.New("hud: missing HUD")
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.destroyed {
		return errors.New("hud: HUD destroyed")
	}
	if h.window != nil {
		h.window.SetVisible(visible)
		if h.window.IsVisible() != visible {
			return errors.New("hud: visibility change failed")
		}
	} else {
		if h.session == nil {
			return errors.New("hud: APK session required")
		}
		var lines []string
		if visible {
			for _, item := range h.items {
				if item.TextColor != "" {
					return errors.New("hud: per-item color unavailable in text session")
				}
				lines = append(lines, item.Text)
			}
		}
		if err := h.session.Send("hud", h.contextID, strings.Join(lines, "\n")); err != nil {
			return err
		}
	}
	h.isVisible = visible
	return nil
}

// IsVisible 检查HUD是否可见
func (h *HUD) IsVisible() bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.window != nil {
		return h.window.IsVisible()
	}
	return h.isVisible
}
