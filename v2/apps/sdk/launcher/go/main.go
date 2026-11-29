// launcher 的 Go 入口（buildmode=c-shared，加载在 APK 进程内）。
//
// JNI 符号在 jni.c 里（Java_com_autogov_launcher_GoJni_goStart）→ 调用下面的 GoStart。
// GoStart 里通过 jni.c 暴露的 jniCall* 方法回调 Java（logFromGo/add/toast），
// 证明"桥 → JNI"这条路是通的：Go 与 Android 框架同进程、无 dex、无 socket。
package main

/*
#include <stdlib.h>
#include <jni.h>

// 由 jni.c 提供：用保存的 JNIEnv/jclass 回调 Java 静态方法
void jni_log(const char* msg);
int  jni_add(int a, int b);
void jni_toast(const char* msg);
char* jni_clip_get(void);
void  jni_clip_set(const char* s);
int   jni_launch_app(const char* pkg);
long  jni_screenshot(const char* path);
int   jni_tap(int x, int y);
char* jni_files_dir(void);
char* jni_rhino_eval(const char* js);
int   jni_wait_service(int ms);
*/
import "C"

import (
	"fmt"
	"time"
	"unsafe"
)

//export GoStart
func GoStart() {
	msg := C.CString("GoStart: libAutoGo.so 已加载，JNI 回调开始")
	C.jni_log(msg)
	C.free(unsafe.Pointer(msg))

	sum := int(C.jni_add(20, 22))
	r := C.CString(fmt.Sprintf("jni_add(20,22)=%d", sum))
	C.jni_log(r)
	C.free(unsafe.Pointer(r))

	t := C.CString("AutoAgent: Go 在 APK 进程内运行（JNI）")
	C.jni_toast(t)
	C.free(unsafe.Pointer(t))

	// 剪贴板：写 → 读（框架能力，全部在 JNI 内完成）
	cs := C.CString("autogov-jni-ok")
	C.jni_clip_set(cs)
	rb := C.jni_clip_get()
	if rb != nil {
		r := C.CString(fmt.Sprintf("clipboard=%s", C.GoString(rb)))
		C.jni_log(r)
		C.free(unsafe.Pointer(r))
		C.free(unsafe.Pointer(rb))
	}
	C.free(unsafe.Pointer(cs))

	// 等无障碍服务就绪（它比 GoStart 晚连上），再截图/注入
	if C.jni_wait_service(3000) != 0 {
		C.jni_log(C.CString("AutomationService ready"))
	} else {
		C.jni_log(C.CString("AutomationService NOT ready"))
	}

	// 截图（UiAutomation.takeScreenshot）→ 存到应用私有目录
	if dir := C.jni_files_dir(); dir != nil {
		path := C.CString(C.GoString(dir) + "/shot.png")
		n := C.jni_screenshot(path)
		r := C.CString(fmt.Sprintf("screenshot bytes=%d", int64(n)))
		C.jni_log(r)
		C.free(unsafe.Pointer(r))
		C.free(unsafe.Pointer(path))
		C.free(unsafe.Pointer(dir))
	}

	// 注入一次点击（屏幕中心，本 App 前台，无副作用）
	if C.jni_tap(540, 1200) != 0 {
		C.jni_log(C.CString("jni_tap(540,1200) ok"))
	} else {
		C.jni_log(C.CString("jni_tap(540,1200) failed"))
	}

	// Rhino（他的引擎）在 APK 进程里执行 JS
	if r := C.jni_rhino_eval(C.CString("1+2")); r != nil {
		msg := C.CString(fmt.Sprintf("rhino 1+2 = %s", C.GoString(r)))
		C.jni_log(msg)
		C.free(unsafe.Pointer(msg))
		C.free(unsafe.Pointer(r))
	}
	if r := C.jni_rhino_eval(C.CString("importClass(java.lang.System); System.getProperty('java.vm.name')")); r != nil {
		msg := C.CString(fmt.Sprintf("rhino importClass = %s", C.GoString(r)))
		C.jni_log(msg)
		C.free(unsafe.Pointer(msg))
		C.free(unsafe.Pointer(r))
	}

	// 保持进程存活一会儿，方便 logcat 观察
	time.Sleep(3 * time.Second)
}

func main() {}
