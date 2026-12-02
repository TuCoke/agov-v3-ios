//go:build android && (android && cgo)

package imgui

// extern void agov_window_font_scale(float);
import "C"

// DrawRect draws an outline in screen coordinates above the current viewport.
func DrawRect(x1, y1, x2, y2 int, color uint32, thickness float32) {
	if active() && drawing {
		ForegroundDrawListViewportPtr().AddRectV(NewVec2(float32(x1), float32(y1)), NewVec2(float32(x2), float32(y2)), color, 0, 0, thickness)
	}
}
func SetWindowFontScale(scale float32) {
	if active() && drawing && scale > 0 {
		C.agov_window_font_scale(C.float(scale))
	}
}
