// Package main 编成 libagov.so(c-shared):把复用的 agent 能力包成扁平 C-ABI 导出。
// 覆盖各种编组形态:简单入参 / 字符串入 / 字符串出 / 整数出 / 多返回 / 字节出。
// 全部【只读复用】agent 现有能力,零改动 agent。
package main

/*
#include <stdlib.h>
#include <string.h>
*/
import "C"

import (
	"log"
	"os"
	"unsafe"

	"autogov1/agent/app"
	"autogov1/agent/capture"
	"autogov1/agent/device"
	"autogov1/agent/motion"
)

//export agov_init
func agov_init() {
	// c-shared 的 .so 运行时拿不到宿主环境;必须自己补 PATH,否则复用代码里 exec 全失败。
	if os.Getenv("PATH") == "" {
		os.Setenv("PATH", "/sbin:/system/sbin:/system/bin:/system/xbin:/vendor/bin:/vendor/xbin")
	}
	w, h := device.Size()
	log.Printf("[agov] init screen=%dx%d", w, h)
	motion.Init(w, h, 0)
}

// ---- motion:简单入参,无返回 ----

//export agov_tap
func agov_tap(x, y C.double) { motion.Tap(float64(x), float64(y)) }

//export agov_swipe
func agov_swipe(x1, y1, x2, y2 C.double, durMs C.int) {
	motion.Swipe(float64(x1), float64(y1), float64(x2), float64(y2), int(durMs))
}

//export agov_key
func agov_key(code C.int) { motion.Key(int(code)) }

// ---- device:整数出(多返回走出参)/ 字符串出 ----

//export agov_size
func agov_size(w, h *C.int) { sw, sh := device.Size(); *w = C.int(sw); *h = C.int(sh) }

//export agov_battery
func agov_battery() C.int { return C.int(device.Battery()) }

//export agov_model
func agov_model() *C.char { return C.CString(device.Model()) } // 调用方 free

//export agov_serial
func agov_serial() *C.char { return C.CString(device.Serial()) }

// ---- app:字符串入 ----

//export agov_launch
func agov_launch(pkg *C.char) { app.Open(C.GoString(pkg)) }

// ---- images:字节出(富类型过 C ABI 的关键验证)----

//export agov_screencap
func agov_screencap(targetW, quality C.int, outLen *C.int) *C.uchar {
	b := capture.Screenshot(int(targetW), int(quality)) // JPEG 字节
	*outLen = C.int(len(b))
	if len(b) == 0 {
		return nil
	}
	p := C.malloc(C.size_t(len(b)))
	C.memcpy(p, unsafe.Pointer(&b[0]), C.size_t(len(b)))
	return (*C.uchar)(p) // 调用方 free
}

func main() {}
