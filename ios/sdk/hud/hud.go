//go:build ios

package hud

import (
	"strconv"
	"strings"
	"sync"

	"gomaton.dev/sdk/core"
)

type TextItem struct {
	TextColor string
	Text      string
}

type HUD struct {
	mu        sync.Mutex
	id        int
	isVisible bool
}

var (
	nextID = 1
	mu     sync.Mutex
)

func New() *HUD {
	mu.Lock()
	id := nextID
	nextID++
	mu.Unlock()

	width, height, _, _ := core.DeviceGetDisplayInfo(0)

	core.HudCreate(id)
	core.HudSetPosition(id, 0, float32(height-50), float32(width), float32(height))
	core.HudShow(id)

	return &HUD{id: id, isVisible: true}
}

func (h *HUD) Destroy() {
	core.HudDestroy(h.id)
}

func (h *HUD) SetText(items []TextItem) *HUD {
	var parts []string
	for _, item := range items {
		if item.Text == "" {
			continue
		}
		color := item.TextColor
		if color == "" {
			color = "#FFFFFF"
		}
		parts = append(parts, color+"\x1F"+item.Text)
	}
	core.HudSetText(h.id, strings.Join(parts, "\x1E"))
	return h
}

func (h *HUD) SetPosition(x1, y1, x2, y2 int) *HUD {
	core.HudSetPosition(h.id, float32(x1), float32(y1), float32(x2), float32(y2))
	return h
}

func (h *HUD) SetBackgroundColor(color string) *HUD {
	rgba := hexToRGBA(color)
	core.HudSetBgColor(h.id, rgba[0], rgba[1], rgba[2], rgba[3])
	return h
}

func (h *HUD) SetTextSize(size int) *HUD {
	core.HudSetFontSize(h.id, float32(size))
	return h
}

func (h *HUD) Show() {
	h.mu.Lock()
	h.isVisible = true
	h.mu.Unlock()
	core.HudShow(h.id)
}

func (h *HUD) Hide() {
	h.mu.Lock()
	h.isVisible = false
	h.mu.Unlock()
	core.HudHide(h.id)
}

func (h *HUD) IsVisible() bool {
	return core.HudIsVisible(h.id)
}

func hexToRGBA(hexColor string) [4]float32 {
	hexColor = strings.TrimPrefix(hexColor, "#")
	if len(hexColor) < 6 {
		return [4]float32{1, 1, 1, 0.9}
	}
	r, _ := strconv.ParseInt(hexColor[0:2], 16, 64)
	g, _ := strconv.ParseInt(hexColor[2:4], 16, 64)
	b, _ := strconv.ParseInt(hexColor[4:6], 16, 64)
	a := int64(230)
	if len(hexColor) >= 8 {
		a, _ = strconv.ParseInt(hexColor[6:8], 16, 64)
	}
	return [4]float32{float32(r) / 255, float32(g) / 255, float32(b) / 255, float32(a) / 255}
}
