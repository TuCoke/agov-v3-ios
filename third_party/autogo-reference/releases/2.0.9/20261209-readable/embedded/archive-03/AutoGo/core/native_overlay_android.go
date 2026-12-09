//go:build android

package core

import (
	"encoding/json"
	"strings"
	"unicode/utf8"
)

type nativeOverlayState struct{}

func (w *NativeOverlayWindow) platformOverlayCommand(op int, args any) int {
	if op == NativeOverlayAppend {
		values, ok := args.([]string)
		if !ok || len(values) != 1 {
			return 0
		}
		args = []string{nativeOverlayBounded(values[0], 8192)}
	}
	data, err := json.Marshal(args)
	if err != nil {
		return 0
	}
	return NativeOverlayCommand(w.kind, w.id, op, string(data))
}

func (w *NativeOverlayWindow) platformOverlayIsVisible() bool { return w.visible }

func (w *NativeOverlayWindow) platformOverlayHUDText(count int, read func(int) (string, string)) {
	capacity := count
	if capacity > 1024 {
		capacity = 1024
	}
	parts := make([][]string, 0, capacity)
	remaining := 65536
	for i := 0; i < count; i++ {
		if remaining <= 0 || len(parts) >= 1024 {
			break
		}
		text, color := read(i)
		if text == "" {
			continue
		}
		text = nativeOverlayBounded(text, remaining)
		remaining -= len(text)
		parts = append(parts, []string{text, color})
	}
	w.platformOverlayCommand(NativeOverlayHUDText, parts)
}

// 保留 Android 原有的 UTF-8 安全截断及传输限额。
func nativeOverlayBounded(text string, limit int) string {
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
