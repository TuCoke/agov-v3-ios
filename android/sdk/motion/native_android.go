//go:build android

package motion

// #cgo LDFLAGS: -lm
// #include "touch.h"
import "C"
import (
	"os"
	"runtime"
	"strings"
	"sync"

	"gomaton.dev/sdk/internal/bridge"
	"gomaton.dev/sdk/internal/dev"
)

var useNativeTouch = sync.OnceValue(func() bool {
	// The Android toolchain targets API 28+, above uinput's API 26 threshold.
	if runtime.GOARCH != "arm64" {
		return false
	}
	if _, err := os.Stat("/dev/uinput"); err != nil {
		if _, err = os.Stat("/dev/misc/uinput"); err != nil {
			return false
		}
	}
	prop, err := dev.Shell("getprop ro.groupcontrol.version")
	if err != nil || strings.TrimSpace(prop) != "" {
		return false
	}
	w, h, _, _ := bridge.DisplayInfo(0)
	return w > 0 && h > 0 && C.touch_init(C.int(w), C.int(h)) == 0
})

func nativeTouch(action string, x, y, finger int) bool {
	switch action {
	case "d":
		_, _, _, r := bridge.DisplayInfo(0)
		return C.touch_down(C.int(x), C.int(y), C.int(finger), C.int(r)) == 0
	case "m":
		return C.touch_move(C.int(x), C.int(y), C.int(finger), 0) == 0
	case "u":
		return C.touch_up(C.int(finger)) == 0
	}
	return false
}

func nativeSwipe(x1, y1, x2, y2, duration, finger int, eased bool) bool {
	_, _, _, r := bridge.DisplayInfo(0)
	if eased {
		return C.touch_swipe_bezier(C.int(x1), C.int(y1), C.int(x2), C.int(y2), C.int(duration), C.int(finger), C.int(r)) == 0
	}
	return C.touch_swipe(C.int(x1), C.int(y1), C.int(x2), C.int(y2), C.int(duration), C.int(finger), C.int(r)) == 0
}
