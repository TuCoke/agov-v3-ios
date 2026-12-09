//go:build ios

package imgui

/*
#include "includes/cimgui_ios.h"
#include <stdlib.h>
extern void goRenderCallback(void* user_data);
extern void cimgui_ios_setup_text_input(void);
*/
import "C"

import (
	"unsafe"

	"github.com/Dasongzi1366/AutoGo/core"
)

// 保留 iOS 原有的包初始化时机和系统输入框回调。
func init() {
	C.cimgui_ios_init()
	C.cimgui_ios_setup_text_input()
}

func platformInit() error { return nil }

func platformFontPaths() []string {
	return []string{
		"/System/Library/Fonts/LanguageSupport/PingFang.ttc",
		"/System/Library/Fonts/Core/Helvetica.ttc",
	}
}

// iOS 沿用原生后端的缩放，不叠加 Android 的 2 倍缩放。
func platformSetupStyle() {}

func platformRun() {
	C.cimgui_ios_run_with_callback(C.cimgui_ios_render_callback(C.goRenderCallback), nil)
}

func platformCreateTexture(pixels unsafe.Pointer, width, height int) TextureID {
	return TextureID(C.cimgui_ios_create_texture(pixels, C.int(width), C.int(height), C.int(C.CIMGUI_IOS_TEXTURE_RGBA)))
}

func platformDeleteTexture(id TextureID) {
	C.cimgui_ios_delete_texture(C.uint64_t(id))
}

//export goTextInputCallback
func goTextInputCallback(currentText *C.char) *C.char {
	existing := ""
	if currentText != nil {
		existing = C.GoString(currentText)
	}
	text, ok := core.InputAlert("输入", "", "", existing, "取消", "确定")
	if !ok {
		return nil
	}
	return C.CString(text)
}
