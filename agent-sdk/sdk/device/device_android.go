//go:build android

package device

/*
#cgo CFLAGS: -I${SRCDIR}
#cgo LDFLAGS: -L${SRCDIR}/../libs/arm64-v8a -lagov
#include <stdlib.h>
#include "agov.h"
*/
import "C"
import "unsafe"

// Size 屏幕分辨率(宽,高)。
func Size() (int, int) {
	var w, h C.int
	C.agov_size(&w, &h)
	return int(w), int(h)
}

// Battery 电量 0..100。
func Battery() int { return int(C.agov_battery()) }

// Model 设备型号。
func Model() string {
	p := C.agov_model()
	defer C.free(unsafe.Pointer(p))
	return C.GoString(p)
}

// Serial 序列号。
func Serial() string {
	p := C.agov_serial()
	defer C.free(unsafe.Pointer(p))
	return C.GoString(p)
}
