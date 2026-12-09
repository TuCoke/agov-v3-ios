//go:build ios

package media

/*
#cgo CFLAGS: -fobjc-arc
#include "media_ios.h"
#include <stdlib.h>
#cgo ios LDFLAGS: -framework Foundation -framework AVFoundation -framework Photos -framework MobileCoreServices
*/
import "C"
import (
	"errors"
	"gomaton.dev/sdk/core"
	"strings"
	"unsafe"
)

func mediaNativeError(message *C.char) error {
	if message == nil {
		return errors.New("iOS 媒体操作失败")
	}
	defer C.free(unsafe.Pointer(message))
	return errors.New(C.GoString(message))
}

func mediaScanFile(path string) {
	if strings.IndexByte(path, 0) >= 0 {
		core.LogE("AutoGoMedia", "media.ScanFile: 路径不能包含 NUL")
		return
	}
	value := C.CString(path)
	defer C.free(unsafe.Pointer(value))
	var message *C.char
	identifier := C.BridgeMediaScanFile(value, &message)
	if identifier == nil {
		core.LogE("AutoGoMedia", "media.ScanFile: "+mediaNativeError(message).Error())
		return
	}
	C.free(unsafe.Pointer(identifier))
}

func mediaPlayMP3(path string) error {
	if strings.IndexByte(path, 0) >= 0 {
		return errors.New("media.PlayMP3: 路径不能包含 NUL")
	}
	value := C.CString(path)
	defer C.free(unsafe.Pointer(value))
	var message *C.char
	if C.BridgeMediaPlayMP3(value, &message) == 0 {
		return mediaNativeError(message)
	}
	return nil
}

func mediaSendSMS(number, text string) {
	if strings.IndexByte(number, 0) >= 0 || strings.IndexByte(text, 0) >= 0 {
		core.LogE("AutoGoMedia", "media.SendSMS: 参数不能包含 NUL")
		return
	}
	recipient, body := C.CString(number), C.CString(text)
	defer C.free(unsafe.Pointer(recipient))
	defer C.free(unsafe.Pointer(body))
	var message *C.char
	if C.BridgeMediaSendSMS(recipient, body, &message) == 0 {
		core.LogE("AutoGoMedia", "media.SendSMS: "+mediaNativeError(message).Error())
	}
}
