//go:build android

package opencv

// #include <stdlib.h>
// #include "exception.h"
import "C"
import (
	"errors"
	"unsafe"
)

func ClearLastException()   { C.agovClearError() }
func GetLastException() int { return int(C.agovLastError(nil, 0)) }
func GetLastExceptionMessage() string {
	var msg [1024]C.char
	C.agovLastError(&msg[0], 1024)
	return C.GoString(&msg[0])
}
func LastExceptionError() error {
	var msg [1024]C.char
	if C.agovLastError(&msg[0], 1024) == 0 {
		return nil
	}
	return errors.New(C.GoString(&msg[0]))
}

// nativeResult has the same C layout and ownership contract as GoCV's wrapper.
type nativeResult = C.OpenCVResult

// OpenCVResult converts an owned native error result and frees its message.
func OpenCVResult(result nativeResult) error {
	if result.Code == 0 {
		return nil
	}
	if result.Message == nil {
		return errors.New("opencv: unknown native error")
	}
	defer C.free(unsafe.Pointer(result.Message))
	return errors.New(C.GoStringN(result.Message, result.Length))
}
