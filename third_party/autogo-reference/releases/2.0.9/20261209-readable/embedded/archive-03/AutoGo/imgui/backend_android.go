//go:build android

package imgui

/*
#include <jni.h>
#include "includes/cimgui_android.h"
extern void goRenderCallback(void* user_data);
extern JavaVM *jvm;
*/
import "C"

import (
	"fmt"
	"unsafe"
)

func platformInit() error {
	result := C.cimgui_android_init(C.jvm)
	if result != 0 {
		lastError := C.cimgui_android_get_last_error()
		if lastError != nil {
			return fmt.Errorf("ImGui初始化失败: %s", C.GoString(lastError))
		}
		return fmt.Errorf("ImGui初始化失败: 错误码 %d", result)
	}
	return nil
}

func platformFontPaths() []string {
	return []string{
		"/system/fonts/NotoSansCJK-Regular.ttc",
		"/system/fonts/NotoSerifCJK-Regular.ttc",
		"/system/fonts/NotoSansSC-Regular.otf",
		"/system/fonts/DroidSansFallback.ttf",
	}
}

func platformSetupStyle() {
	style := CurrentStyle()
	style.SetFontScaleDpi(2.0)
	style.ScaleAllSizes(2.0)
}

func platformRun() {
	C.cimgui_android_run_with_callback(C.cimgui_android_render_callback(C.goRenderCallback), nil)
}

func platformCreateTexture(pixels unsafe.Pointer, width, height int) TextureID {
	return TextureID(C.cimgui_android_create_texture(pixels, C.int(width), C.int(height), C.int(C.CIMGUI_ANDROID_TEXTURE_RGBA)))
}

func platformDeleteTexture(id TextureID) {
	C.cimgui_android_delete_texture(C.uint(id))
}
