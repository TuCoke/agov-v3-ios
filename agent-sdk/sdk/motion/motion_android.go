//go:build android

package motion

/*
#cgo CFLAGS: -I${SRCDIR}
#cgo LDFLAGS: -L${SRCDIR}/../libs/arm64-v8a -lagov
#include "agov.h"
*/
import "C"

// Init 初始化(读分辨率 + 探测注入器)。脚本开头调一次。
func Init() { C.agov_init() }

// Tap 归一化点击。
func Tap(x, y float64) { C.agov_tap(C.double(x), C.double(y)) }

// Swipe 归一化滑动;durMs<=0 由框架按速度自算。
func Swipe(x1, y1, x2, y2 float64, durMs int) {
	C.agov_swipe(C.double(x1), C.double(y1), C.double(x2), C.double(y2), C.int(durMs))
}

// Key 按键(见 KeyBack/KeyHome…)。
func Key(code int) { C.agov_key(C.int(code)) }

// Back / Home 便捷封装。
func Back() { Key(KeyBack) }
func Home() { Key(KeyHome) }
