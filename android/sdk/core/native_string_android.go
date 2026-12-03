package core

/*
#include <stdlib.h>
*/
import "C"
import "unsafe"

// GoString consumes a malloc-allocated, NUL-terminated string.
func GoString(cStr *C.char) string {
	if cStr == nil {
		return ""
	}
	defer C.free(unsafe.Pointer(cStr))
	return C.GoString(cStr)
}
