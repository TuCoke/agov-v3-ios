package opencv

// #include <stdlib.h>
// #include "exception.h"

func ClearLastException()             {}
func GetLastException() int           { var r0 int; return r0 }
func GetLastExceptionMessage() string { var r0 string; return r0 }

func LastExceptionError() error { var r0 error; return r0 }

// nativeResult has the same C layout and ownership contract as GoCV's wrapper.
type nativeResult = struct {
}

// OpenCVResult converts an owned native error result and frees its message.
func OpenCVResult(result nativeResult) error { var r0 error; return r0 }
