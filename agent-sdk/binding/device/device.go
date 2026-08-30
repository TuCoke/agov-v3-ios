package device

/*
#cgo CFLAGS: -I${SRCDIR}
#cgo LDFLAGS: -L${SRCDIR}/../libs/arm64-v8a -lagov
#include <stdlib.h>
#include "agov.h"
*/
import "C"
import "unsafe"

func Size() (int, int) { var w, h C.int; C.agov_size(&w, &h); return int(w), int(h) }
func Battery() int     { return int(C.agov_battery()) }
func Model() string    { p := C.agov_model(); defer C.free(unsafe.Pointer(p)); return C.GoString(p) }
func Serial() string   { p := C.agov_serial(); defer C.free(unsafe.Pointer(p)); return C.GoString(p) }
