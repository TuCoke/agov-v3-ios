//go:build ios && cgo

package main

// 我们自己的 iOS 代码推送执行层（v2）：
//   宿主内嵌 yaegi；绑定的是【真实的 v3 SDK 类型和函数】，
//   因此用户 main.go 可以原样推送执行，不需要改写源码。
//   支持: vdisplay(类型+方法), app, utils, pushbridge(兼容旧样例)

/*
#include <stdlib.h>
*/
import "C"

import (
	"fmt"
	"os"
	"reflect"
	"sync"
	"time"

	"github.com/traefik/yaegi/interp"
	"github.com/traefik/yaegi/stdlib"

	"gomaton.dev/sdk/app"
	"gomaton.dev/sdk/utils"
	"gomaton.dev/sdk/vdisplay"
)

var (
	logMu  sync.Mutex
	logOut *os.File
	runMu  sync.Mutex
)

func logf(format string, args ...interface{}) {
	logMu.Lock()
	f := logOut
	logMu.Unlock()
	if f == nil {
		return
	}
	fmt.Fprintf(f, format+"\n", args...)
}

//export AGOVPushLogFd
func AGOVPushLogFd(fd C.int) {
	logMu.Lock()
	defer logMu.Unlock()
	if logOut != nil && logOut.Fd() == uintptr(fd) {
		return
	}
	logOut = os.NewFile(uintptr(fd), "agov-push-log")
}

// ---- pushbridge：handle 风格，保留兼容 ----

var (
	handlesM sync.Map
	nextID   int
)

func bridgeCreate(width, height int) int {
	d := vdisplay.Create(width, height, 240)
	if d == nil {
		return 0
	}
	nextID++
	handlesM.Store(nextID, d)
	return nextID
}

func bridgeLookup(handle int) *vdisplay.Vdisplay {
	if v, ok := handlesM.Load(handle); ok {
		return v.(*vdisplay.Vdisplay)
	}
	return nil
}

func bridgeGetDisplayID(handle int) int {
	if d := bridgeLookup(handle); d != nil {
		return d.GetDisplayId()
	}
	return -1
}

func bridgeSetTitle(handle int, title string) {
	if d := bridgeLookup(handle); d != nil {
		d.SetTitle(title)
	}
}

func bridgeSetPreviewWindowSize(handle, percent int) {
	if d := bridgeLookup(handle); d != nil {
		d.SetPreviewWindowSize(percent)
	}
}

func bridgeSetPreviewWindowPos(handle, x, y int) {
	if d := bridgeLookup(handle); d != nil {
		d.SetPreviewWindowPos(x, y)
	}
}

func bridgeSetTouchCallback(handle int, cb func(x, y, action, displayID int)) {
	if d := bridgeLookup(handle); d != nil {
		d.SetTouchCallback(cb)
	}
}

func bridgeShowPreviewWindow(handle int) {
	if d := bridgeLookup(handle); d != nil {
		d.ShowPreviewWindow()
	}
}

func bridgeHidePreviewWindow(handle int) {
	if d := bridgeLookup(handle); d != nil {
		d.HidePreviewWindow()
	}
}

func bridgeDestroy(handle int) {
	if d := bridgeLookup(handle); d != nil {
		d.Destroy()
		handlesM.Delete(handle)
	}
}

func bridgePrintln(args ...interface{})               { logf("%s", fmt.Sprintln(args...)) }
func bridgePrintf(format string, args ...interface{}) { logf("%s", fmt.Sprintf(format, args...)) }
func bridgeSleep(ms int)                              { time.Sleep(time.Duration(ms) * time.Millisecond) }

func sdkExports() interp.Exports {
	return interp.Exports{
		// 真实 SDK 包：vdisplay（类型 Vdisplay + 函数/方法）
		"gomaton.dev/sdk/vdisplay/vdisplay": {
			"Vdisplay": reflect.ValueOf((*vdisplay.Vdisplay)(nil)),
			"Create":   reflect.ValueOf(vdisplay.Create),
			"GetList":  reflect.ValueOf(vdisplay.GetList),
		},
		// 真实 SDK 包：app
		"gomaton.dev/sdk/app/app": {
			"SelfPackage": reflect.ValueOf(app.SelfPackage),
			"IsInstalled": reflect.ValueOf(app.IsInstalled),
		},
		// 真实 SDK 包：utils
		"gomaton.dev/sdk/utils/utils": {
			"Toast": reflect.ValueOf(utils.Toast),
			"Sleep": reflect.ValueOf(utils.Sleep),
		},
		// 兼容旧样例的 bridge
		"gomaton.dev/sdk/pushbridge/pushbridge": {
			"Create":               reflect.ValueOf(bridgeCreate),
			"GetDisplayId":         reflect.ValueOf(bridgeGetDisplayID),
			"SetTitle":             reflect.ValueOf(bridgeSetTitle),
			"SetPreviewWindowSize": reflect.ValueOf(bridgeSetPreviewWindowSize),
			"SetPreviewWindowPos":  reflect.ValueOf(bridgeSetPreviewWindowPos),
			"SetTouchCallback":     reflect.ValueOf(bridgeSetTouchCallback),
			"ShowPreviewWindow":    reflect.ValueOf(bridgeShowPreviewWindow),
			"HidePreviewWindow":    reflect.ValueOf(bridgeHidePreviewWindow),
			"Destroy":              reflect.ValueOf(bridgeDestroy),
			"Println":              reflect.ValueOf(bridgePrintln),
			"Printf":               reflect.ValueOf(bridgePrintf),
			"Sleep":                reflect.ValueOf(bridgeSleep),
		},
	}
}

//export AGOVPushRun
func AGOVPushRun(src *C.char) C.int {
	runMu.Lock()
	defer runMu.Unlock()

	code := C.GoString(src)
	logf("[push] 收到源码 %d 字节", len(code))

	i := interp.New(interp.Options{})
	if err := i.Use(stdlib.Symbols); err != nil {
		logf("[push] stdlib: %v", err)
		return 2
	}
	if err := i.Use(sdkExports()); err != nil {
		logf("[push] sdk bindings: %v", err)
		return 2
	}
	if _, err := i.Eval(code); err != nil {
		logf("[push] eval: %v", err)
		return 1
	}
	if _, err := i.Eval("main()"); err != nil {
		logf("[push] main: %v", err)
		return 1
	}
	logf("[push] 执行结束")
	return 0
}
