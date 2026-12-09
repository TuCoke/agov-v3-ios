// Package hud 提供原生、触摸穿透的状态窗口。
package hud

import "github.com/Dasongzi1366/AutoGo/core"

type TextItem struct {
	TextColor string
	Text      string
}
type HUD struct{ window *core.NativeOverlayWindow }

// New 创建并显示状态窗口，默认布局和样式由平台原生实现提供。
func New() *HUD         { return &HUD{window: core.NewNativeOverlay(core.NativeOverlayHUD)} }
func (h *HUD) Destroy() { h.window.Destroy() }
func (h *HUD) SetText(items []TextItem) *HUD {
	h.window.SetHUDText(len(items), func(i int) (string, string) {
		return items[i].Text, items[i].TextColor
	})
	return h
}

// SetPosition 使用像素矩形，保留显式高度。
func (h *HUD) SetPosition(x1, y1, x2, y2 int) *HUD {
	h.window.Command(core.NativeOverlayHUDRect, []int{x1, y1, x2, y2})
	return h
}
func (h *HUD) SetBackgroundColor(color string) *HUD {
	h.window.Command(core.NativeOverlayBackground, []string{color})
	return h
}
func (h *HUD) SetTextSize(size int) *HUD {
	h.window.Command(core.NativeOverlayTextSize, []int{size})
	return h
}
func (h *HUD) Show()           { h.window.SetVisible(true) }
func (h *HUD) Hide()           { h.window.SetVisible(false) }
func (h *HUD) IsVisible() bool { return h.window.IsVisible() }
