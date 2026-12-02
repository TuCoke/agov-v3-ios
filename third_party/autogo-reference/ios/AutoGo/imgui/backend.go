package imgui

/*
#include "includes/cimgui_ios.h"
#include <stdlib.h>
extern void goRenderCallback(void* user_data);
extern void cimgui_ios_setup_text_input(void);
*/
import "C"

import (
	"runtime"
	"sync"
	"unsafe"

	"github.com/Dasongzi1366/AutoGo/core"
)

var isInit bool
var globalCallback func()
var mu sync.Mutex

func init() {
	C.cimgui_ios_init()
	C.cimgui_ios_setup_text_input()
}

func Init() error {
	mu.Lock()
	defer mu.Unlock()
	if !isInit {
		io := CurrentIO()
		io.SetConfigFlags(io.ConfigFlags() | ConfigFlagsIsTouchScreen)
		io.SetConfigNavCursorVisibleAuto(false)
		io.SetConfigNavCursorVisibleAlways(false)

		fonts := io.Fonts()
		fontPaths := []string{
			"/System/Library/Fonts/LanguageSupport/PingFang.ttc",
			"/System/Library/Fonts/Core/Helvetica.ttc",
		}
		for _, p := range fontPaths {
			if fonts.AddFontFromFileTTF(p) != nil {
				break
			}
		}

		go func() {
			runtime.LockOSThread()
			defer runtime.UnlockOSThread()
			C.cimgui_ios_run_with_callback(
				C.cimgui_ios_render_callback(C.goRenderCallback),
				nil,
			)
			mu.Lock()
			globalCallback = nil
			isInit = false
			mu.Unlock()
		}()
		isInit = true
	}
	return nil
}

func Run(loop func()) {
	mu.Lock()
	defer mu.Unlock()
	globalCallback = loop
}

func Close() {
	mu.Lock()
	defer mu.Unlock()
	globalCallback = nil
}

//export goRenderCallback
func goRenderCallback(userData unsafe.Pointer) {
	if globalCallback != nil {
		globalCallback()
	}
}

//export goTextInputCallback
func goTextInputCallback(currentText *C.char) *C.char {
	existing := ""
	if currentText != nil {
		existing = C.GoString(currentText)
	}
	text, ok := core.InputAlert("输入", "", "", existing, "确定", "取消")
	if !ok {
		return nil
	}
	return C.CString(text)
}
