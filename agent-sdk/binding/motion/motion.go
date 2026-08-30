// Package motion —— cgo 绑定(我们这边;agov build 时替换 sdk 壳子)。签名必须与 sdk/motion 一致。
package motion

/*
#cgo CFLAGS: -I${SRCDIR}
#cgo LDFLAGS: -L${SRCDIR}/../libs/arm64-v8a -lagov
#include "agov.h"
*/
import "C"

const (
	KeyBack  = 4
	KeyHome  = 3
	KeyMenu  = 82
	KeyEnter = 66
)

func Init()                                   { C.agov_init() }
func Tap(x, y float64)                         { C.agov_tap(C.double(x), C.double(y)) }
func Swipe(x1, y1, x2, y2 float64, durMs int)  { C.agov_swipe(C.double(x1), C.double(y1), C.double(x2), C.double(y2), C.int(durMs)) }
func Key(code int)                             { C.agov_key(C.int(code)) }
func Back()                                    { Key(KeyBack) }
func Home()                                    { Key(KeyHome) }
