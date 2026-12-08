//go:build ios && cgo

package idehost

/*
#include <stdlib.h>
extern char *AXDescribeSnapshotJSON(void);
*/
import "C"
import "unsafe"

func nodeDiagnostics() string {
	p := C.AXDescribeSnapshotJSON()
	if p == nil {
		return `{}`
	}
	defer C.free(unsafe.Pointer(p))
	return C.GoString(p)
}
