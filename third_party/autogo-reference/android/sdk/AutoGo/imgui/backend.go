package imgui

/*
#include <jni.h>
#include <stdlib.h>
#include "includes/cimgui_android.h"
// Go 回调函数的桥接
extern void goRenderCallback(void* user_data);
extern JavaVM *jvm;
*/
import "C"

import (
	"fmt"
	"runtime"
	"sync"
	"unsafe"
)

// ==================== Android 后端 API ====================

// 全局回调函数
var isInit = false
var globalCallback func()
var consoleCallbacks = make(map[int]func()) // Console回调映射
var hudCallbacks = make(map[int]func())     // HUD回调映射
var vdisplayCallbacks = make(map[int]func())
var mu sync.Mutex

func Init() error {
	mu.Lock()
	defer mu.Unlock()
	if !isInit {
		result := C.cimgui_android_init(C.jvm)
		if result != 0 {
			lastError := C.cimgui_android_get_last_error()
			if lastError != nil {
				return fmt.Errorf("ImGui初始化失败: %s", C.GoString(lastError))
			}
			return fmt.Errorf("ImGui初始化失败: 错误码 %d", result)
		}

		io := CurrentIO()
		// 设置触摸屏标志
		io.SetConfigFlags(io.ConfigFlags() | ConfigFlagsIsTouchScreen)

		// 禁用导航光标自动显示
		io.SetConfigNavCursorVisibleAuto(false)

		// 不显示导航光标
		io.SetConfigNavCursorVisibleAlways(false)

		fonts := io.Fonts()

		// 加载主字体
		mainFontPaths := []string{
			"/system/fonts/NotoSansCJK-Regular.ttc",
			"/system/fonts/NotoSerifCJK-Regular.ttc",
			"/system/fonts/NotoSansSC-Regular.otf",
			"/system/fonts/DroidSansFallback.ttf",
		}
		for _, fontPath := range mainFontPaths {
			if fonts.AddFontFromFileTTF(fontPath) != nil {
				break
			}
		}

		//设置全局缩放
		style := CurrentStyle()
		style.SetFontScaleDpi(2.0)
		style.ScaleAllSizes(2.0)

		go func() {
			runtime.LockOSThread()
			defer runtime.UnlockOSThread()
			C.cimgui_android_run_with_callback(
				C.cimgui_android_render_callback(C.goRenderCallback),
				nil,
			)
			mu.Lock()
			globalCallback = nil
			consoleCallbacks = make(map[int]func())
			hudCallbacks = make(map[int]func())
			isInit = false
			mu.Unlock()
		}()
		isInit = true
	}

	return nil
}

// Run 启动主循环
//
// 特性：
// - C++ 接管主循环（性能最优）
// - 每帧只有 1 次 CGO 调用
// - 自动处理 NewFrame、Render、SwapBuffers
//
// 说明：
// - 在回调中编写 ImGui 界面代码
func Run(loop func()) {
	mu.Lock()
	defer mu.Unlock()
	globalCallback = loop
}

// Close 清理资源
func Close() {
	mu.Lock()
	defer mu.Unlock()
	globalCallback = nil
}

// ConsoleRegister 注册Console渲染回调
func ConsoleRegister(id int, callback func()) {
	mu.Lock()
	defer mu.Unlock()
	consoleCallbacks[id] = callback
}

// ConsoleUnregister 注销Console渲染回调
func ConsoleUnregister(id int) {
	mu.Lock()
	defer mu.Unlock()
	delete(consoleCallbacks, id)
}

// HudRegister 注册HUD渲染回调
func HudRegister(id int, callback func()) {
	mu.Lock()
	defer mu.Unlock()
	hudCallbacks[id] = callback
}

// HudUnregister 注销HUD渲染回调
func HudUnregister(id int) {
	mu.Lock()
	defer mu.Unlock()
	delete(hudCallbacks, id)
}

// VdisplayRegister 注册HUD渲染回调
func VdisplayRegister(id int, callback func()) {
	mu.Lock()
	defer mu.Unlock()
	vdisplayCallbacks[id] = callback
}

// VdisplayUnregister 注销HUD渲染回调
func VdisplayUnregister(id int) {
	mu.Lock()
	defer mu.Unlock()
	delete(vdisplayCallbacks, id)
}

// ==================== 内部实现 ====================

//export goRenderCallback
func goRenderCallback(userData unsafe.Pointer) {
	if globalCallback != nil {
		globalCallback()
	}
	// 渲染所有Console
	for _, callback := range vdisplayCallbacks {
		if callback != nil {
			callback()
		}
	}
	// 渲染所有Console
	for _, callback := range consoleCallbacks {
		if callback != nil {
			callback()
		}
	}
	// 渲染所有HUD
	for _, callback := range hudCallbacks {
		if callback != nil {
			callback()
		}
	}
}
