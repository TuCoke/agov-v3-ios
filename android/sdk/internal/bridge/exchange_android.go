package bridge

/*
#include <stdlib.h>
int jni_ready(void);
void *jni_exchange(const void *request, int size, int *reply_size);
*/
import "C"

import (
	"errors"
	"unsafe"
)

func init() {
	localReady = func() bool { return C.jni_ready() != 0 }
	localExchange = func(line string) ([]byte, error) {
		if len(line) == 0 || len(line) > maxFrame {
			return nil, errors.New("JNI bridge: invalid request size")
		}
		var size C.int
		reply := C.jni_exchange(unsafe.Pointer(unsafe.StringData(line)), C.int(len(line)), &size)
		if reply == nil {
			return nil, errors.New("JNI bridge: no reply")
		}
		defer C.free(reply)
		return C.GoBytes(reply, size), nil
	}
}
