//go:build android || ios

package core

/*
#include <stdlib.h>
*/
import "C"

import "unsafe"

// GoString 转换并释放由原生接口分配的字符串。
func GoString(cStr *C.char) string {
	if cStr == nil {
		return ""
	}
	goStr := C.GoString(cStr)
	C.free(unsafe.Pointer(cStr))
	return goStr
}
