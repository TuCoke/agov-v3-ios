package images

/*
#cgo CFLAGS: -I${SRCDIR}
#cgo LDFLAGS: -L${SRCDIR}/../libs/arm64-v8a -lagov
#include <stdlib.h>
#include "agov.h"
*/
import "C"
import "unsafe"

func Screencap(targetW, quality int) []byte {
	var n C.int
	p := C.agov_screencap(C.int(targetW), C.int(quality), &n)
	if p == nil || n == 0 { return nil }
	defer C.free(unsafe.Pointer(p))
	return C.GoBytes(unsafe.Pointer(p), n)
}
