package imgui

/*
#include <stdlib.h>
*/
import "C"

import (
	"runtime"
	"sync"
	"unsafe"
)

var isInit bool
var globalCallback func()
var consoleCallbacks = make(map[int]func())
var hudCallbacks = make(map[int]func())
var vdisplayCallbacks = make(map[int]func())
var mu sync.Mutex

func Init() error {
	mu.Lock()
	defer mu.Unlock()
	if isInit {
		return nil
	}
	if err := platformInit(); err != nil {
		return err
	}
	io := CurrentIO()
	io.SetConfigFlags(io.ConfigFlags() | ConfigFlagsIsTouchScreen)
	io.SetConfigNavCursorVisibleAuto(false)
	io.SetConfigNavCursorVisibleAlways(false)
	fonts := io.Fonts()
	for _, path := range platformFontPaths() {
		if fonts.AddFontFromFileTTF(path) != nil {
			break
		}
	}
	platformSetupStyle()
	go func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		platformRun()
		mu.Lock()
		globalCallback = nil
		consoleCallbacks = make(map[int]func())
		hudCallbacks = make(map[int]func())
		vdisplayCallbacks = make(map[int]func())
		isInit = false
		mu.Unlock()
	}()
	isInit = true
	return nil
}

// Run 设置每帧绘制回调，原生后端负责渲染循环。
func Run(loop func()) {
	mu.Lock()
	defer mu.Unlock()
	globalCallback = loop
}

// Close 清除用户绘制回调，保留现有的原生窗口生命周期。
func Close() {
	mu.Lock()
	defer mu.Unlock()
	globalCallback = nil
}

// 保留已有注册接口；当前 SDK 的原生 console、HUD 和预览窗口不依赖这些接口。
func ConsoleRegister(id int, callback func()) {
	mu.Lock()
	defer mu.Unlock()
	consoleCallbacks[id] = callback
}
func ConsoleUnregister(id int) {
	mu.Lock()
	defer mu.Unlock()
	delete(consoleCallbacks, id)
}
func HudRegister(id int, callback func()) {
	mu.Lock()
	defer mu.Unlock()
	hudCallbacks[id] = callback
}
func HudUnregister(id int) {
	mu.Lock()
	defer mu.Unlock()
	delete(hudCallbacks, id)
}
func VdisplayRegister(id int, callback func()) {
	mu.Lock()
	defer mu.Unlock()
	vdisplayCallbacks[id] = callback
}
func VdisplayUnregister(id int) {
	mu.Lock()
	defer mu.Unlock()
	delete(vdisplayCallbacks, id)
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
	mu.Lock()
	callback := globalCallback
	mu.Unlock()
	if callback != nil {
		callback()
	}
	mu.Lock()
	previews := snapshotRenderCallbacks(vdisplayCallbacks)
	consoles := snapshotRenderCallbacks(consoleCallbacks)
	huds := snapshotRenderCallbacks(hudCallbacks)
	mu.Unlock()
	for _, callbacks := range [][]func(){previews, consoles, huds} {
		for _, draw := range callbacks {
			draw()
		}
	}
}
