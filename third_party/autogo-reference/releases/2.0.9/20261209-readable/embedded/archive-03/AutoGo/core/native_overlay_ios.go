//go:build ios

package core

import (
	"strconv"
	"strings"
	"sync"
)

type nativeOverlayState struct{ textColor [3]float32 }

var nativeOverlayIDs = struct {
	sync.Mutex
	console, hud int
}{console: 1, hud: 1}

func (w *NativeOverlayWindow) platformOverlayCommand(op int, args any) int {
	switch op {
	case NativeOverlayCreate:
		nativeOverlayIDs.Lock()
		var id int
		if w.kind == NativeOverlayConsole {
			id = nativeOverlayIDs.console
			nativeOverlayIDs.console++
		} else {
			id = nativeOverlayIDs.hud
			nativeOverlayIDs.hud++
		}
		nativeOverlayIDs.Unlock()
		if w.kind == NativeOverlayConsole {
			ConsoleCreate(id)
			ConsoleShow(id)
			w.state.textColor = [3]float32{0, 0.9, 0}
		} else {
			width, height, _, _ := DeviceGetDisplayInfo(0)
			HudCreate(id)
			HudSetPosition(id, 0, float32(height-50), float32(width), float32(height))
			HudShow(id)
		}
		return id
	case NativeOverlayDestroy:
		if w.kind == NativeOverlayConsole {
			ConsoleDestroy(w.id)
		} else {
			HudDestroy(w.id)
		}
	case NativeOverlayVisible:
		values, ok := args.([]int)
		if !ok || len(values) != 1 {
			return 0
		}
		if w.kind == NativeOverlayConsole {
			if values[0] != 0 {
				ConsoleShow(w.id)
			} else {
				ConsoleHide(w.id)
			}
		} else {
			if values[0] != 0 {
				HudShow(w.id)
			} else {
				HudHide(w.id)
			}
		}
	case NativeOverlayAppend:
		values, ok := args.([]string)
		if !ok || len(values) != 1 || w.kind != NativeOverlayConsole {
			return 0
		}
		c := w.state.textColor
		ConsoleLog(w.id, values[0], c[0], c[1], c[2])
	case NativeOverlayClear:
		if w.kind != NativeOverlayConsole {
			return 0
		}
		ConsoleClear(w.id)
	case NativeOverlaySize, NativeOverlayPosition:
		values, ok := args.([]int)
		if !ok || len(values) != 2 || w.kind != NativeOverlayConsole {
			return 0
		}
		if op == NativeOverlaySize {
			ConsoleSetSize(w.id, float32(values[0]), float32(values[1]))
		} else {
			ConsoleSetPosition(w.id, float32(values[0]), float32(values[1]))
		}
	case NativeOverlayBackground:
		values, ok := args.([]string)
		if !ok || len(values) != 1 {
			return 0
		}
		if w.kind == NativeOverlayConsole {
			c := nativeOverlayHexRGBA(values[0], 234, 0.92)
			ConsoleSetBgColor(w.id, c[0], c[1], c[2], c[3])
		} else {
			c := nativeOverlayHexRGBA(values[0], 230, 0.9)
			HudSetBgColor(w.id, c[0], c[1], c[2], c[3])
		}
	case NativeOverlayTextColor:
		values, ok := args.([]string)
		if !ok || len(values) != 1 || w.kind != NativeOverlayConsole {
			return 0
		}
		w.state.textColor = nativeOverlayHexRGB(values[0])
	case NativeOverlayTextSize:
		values, ok := args.([]int)
		if !ok || len(values) != 1 {
			return 0
		}
		if w.kind == NativeOverlayConsole {
			ConsoleSetFontSize(w.id, float32(values[0]))
		} else {
			HudSetFontSize(w.id, float32(values[0]))
		}
	case NativeOverlayHUDRect:
		values, ok := args.([]int)
		if !ok || len(values) != 4 || w.kind != NativeOverlayHUD {
			return 0
		}
		HudSetPosition(w.id, float32(values[0]), float32(values[1]), float32(values[2]), float32(values[3]))
	default:
		return 0
	}
	return w.id
}

func (w *NativeOverlayWindow) platformOverlayIsVisible() bool {
	if w.kind == NativeOverlayConsole {
		return ConsoleIsVisible(w.id)
	}
	return HudIsVisible(w.id)
}

func (w *NativeOverlayWindow) platformOverlayHUDText(count int, read func(int) (string, string)) {
	var parts []string
	for i := 0; i < count; i++ {
		text, color := read(i)
		if text == "" {
			continue
		}
		if color == "" {
			color = "#FFFFFF"
		}
		parts = append(parts, color+"\x1F"+text)
	}
	HudSetText(w.id, strings.Join(parts, "\x1E"))
}

// 保留 iOS 既有的颜色解析和默认透明度，不套用 Android 的主题重置语义。
func nativeOverlayHexRGB(hexColor string) [3]float32 {
	hexColor = strings.TrimPrefix(hexColor, "#")
	if len(hexColor) < 6 {
		return [3]float32{1, 1, 1}
	}
	r, _ := strconv.ParseInt(hexColor[0:2], 16, 64)
	g, _ := strconv.ParseInt(hexColor[2:4], 16, 64)
	b, _ := strconv.ParseInt(hexColor[4:6], 16, 64)
	return [3]float32{float32(r) / 255, float32(g) / 255, float32(b) / 255}
}

func nativeOverlayHexRGBA(hexColor string, defaultAlpha int64, fallbackAlpha float32) [4]float32 {
	hexColor = strings.TrimPrefix(hexColor, "#")
	if len(hexColor) < 6 {
		return [4]float32{1, 1, 1, fallbackAlpha}
	}
	r, _ := strconv.ParseInt(hexColor[0:2], 16, 64)
	g, _ := strconv.ParseInt(hexColor[2:4], 16, 64)
	b, _ := strconv.ParseInt(hexColor[4:6], 16, 64)
	a := defaultAlpha
	if len(hexColor) >= 8 {
		a, _ = strconv.ParseInt(hexColor[6:8], 16, 64)
	}
	return [4]float32{float32(r) / 255, float32(g) / 255, float32(b) / 255, float32(a) / 255}
}
