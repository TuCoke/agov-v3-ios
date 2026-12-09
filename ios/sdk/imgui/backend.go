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
var consoleCallbacks = make(map[int]func())
var hudCallbacks = make(map[int]func())
var vdisplayCallbacks = make(map[int]func())
var consoleDraws, hudDraws, vdisplayDraws []func()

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

// 保留已有注册接口；当前 SDK 的原生 console、HUD 和预览窗口不依赖这些接口。
func ConsoleRegister(id int, callback func()) {
	callbackMu.Lock()
	defer callbackMu.Unlock()
	consoleCallbacks[id] = callback
	consoleDraws = snapshotRenderCallbacks(consoleCallbacks)
}
func ConsoleUnregister(id int) {
	callbackMu.Lock()
	defer callbackMu.Unlock()
	delete(consoleCallbacks, id)
	consoleDraws = snapshotRenderCallbacks(consoleCallbacks)
}
func HudRegister(id int, callback func()) {
	callbackMu.Lock()
	defer callbackMu.Unlock()
	hudCallbacks[id] = callback
	hudDraws = snapshotRenderCallbacks(hudCallbacks)
}
func HudUnregister(id int) {
	callbackMu.Lock()
	defer callbackMu.Unlock()
	delete(hudCallbacks, id)
	hudDraws = snapshotRenderCallbacks(hudCallbacks)
}
func VdisplayRegister(id int, callback func()) {
	callbackMu.Lock()
	defer callbackMu.Unlock()
	vdisplayCallbacks[id] = callback
	vdisplayDraws = snapshotRenderCallbacks(vdisplayCallbacks)
}
func VdisplayUnregister(id int) {
	callbackMu.Lock()
	defer callbackMu.Unlock()
	delete(vdisplayCallbacks, id)
	vdisplayDraws = snapshotRenderCallbacks(vdisplayCallbacks)
}

// 调用方持有 mu；空集合不分配，回调执行时不持锁，允许回调内注销或更换回调。
func snapshotRenderCallbacks(callbacks map[int]func()) []func() {
	if len(callbacks) == 0 {
		return nil
	}
	result := make([]func(), 0, len(callbacks))
	for _, callback := range callbacks {
		if callback != nil {
			result = append(result, callback)
		}
	}
	return result
}

//export goRenderCallback
func goRenderCallback(userData unsafe.Pointer) {
	callbackMu.Lock()
	callback := globalCallback
	callbackMu.Unlock()
	if callback != nil {
		callback()
	}
	callbackMu.Lock()
	previews := vdisplayDraws
	consoles := consoleDraws
	huds := hudDraws
	callbackMu.Unlock()
	for _, callbacks := range [][]func(){previews, consoles, huds} {
		for _, draw := range callbacks {
			draw()
		}
	}
}
