//go:build android

package app

/*
#cgo CFLAGS: -I${SRCDIR}
#cgo LDFLAGS: -L${SRCDIR}/../libs/arm64-v8a -lagov
#include <stdlib.h>
#include "agov.h"
*/
import "C"
import "unsafe"

// Launch 按包名拉起应用。
func Launch(pkg string) {
	c := C.CString(pkg)
	defer C.free(unsafe.Pointer(c))
	C.agov_launch(c)
}
