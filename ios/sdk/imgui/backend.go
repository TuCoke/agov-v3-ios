//go:build ios

package imgui

/*
#include "includes/cimgui_ios.h"
*/
import "C"
import (
	"errors"
	"sync"
	"unsafe"
)

var callbackMu sync.RWMutex
var globalCallback func()

func Init() error {
	if C.cimgui_ios_init() == 0 {
		return errors.New("imgui: a foreground UIKit window and a Metal device are required")
	}
	return nil
}

func Run(loop func()) {
	callbackMu.Lock()
	globalCallback = loop
	callbackMu.Unlock()
}

func Close() {
	Run(nil)
	C.cimgui_ios_shutdown()
}

//export goRenderCallback
func goRenderCallback(userData unsafe.Pointer) {
	callbackMu.RLock()
	cb := globalCallback
	callbackMu.RUnlock()
	if cb != nil {
		cb()
	}
}
