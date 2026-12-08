//go:build ios && cgo

package main

import "C"

import (
	"fmt"
	_ "gomaton.dev/sdk"
	"gomaton.dev/sdk/apkctl"
	"gomaton.dev/sdk/images"
	"gomaton.dev/sdk/ppocr"
	"gomaton.dev/sdk/vdisplay"
	"time"
)

//export AGOVRun
func AGOVRun() {
	for _, version := range []string{"v2", "v5"} {
		model := ppocr.New(version)
		if model == nil {
			fmt.Println("OCR 模型加载失败", version)
			return
		}
		model.Close()
	}
	for _, event := range []apkctl.LifecycleEvent{apkctl.EventPause, apkctl.EventResume, apkctl.EventStop} {
		apkctl.RegEvent(event, func() { fmt.Println("脚本事件", event) })
	}
	display := vdisplay.Create(720, 1280, 320)
	if display == nil {
		fmt.Println("副屏创建失败")
		return
	}
	defer display.Destroy()
	if !display.LaunchApp("dev.gomaton.script") {
		fmt.Println("宿主日志页面打开失败")
		return
	}
	display.SetTitle("脚本日志")
	display.ShowPreviewWindow()
	defer display.HidePreviewWindow()
	closed := make(chan struct{}, 1)
	apkctl.SetCallback(func(context, message string) {
		fmt.Println(context, message)
		if context == "demo" && message == "button_clicked" {
			select {
			case closed <- struct{}{}:
			default:
			}
		}
	})
	fmt.Println(apkctl.Eval("demo", "var n=1; print('脚本已启动'); go.send('started'); n"))
	fmt.Println(apkctl.Eval("demo", "++n"))
	fmt.Println(apkctl.Eval("demo", `
        scriptUi.open();
        var root = scriptUi.getRoot();
        var label = objc.call(objc.call(objc.class("UILabel"), "alloc"), "initWithFrame:", objc.rect(20, 40, 240, 44));
        objc.call(label, "setText:", "v3 UIKit");
        objc.call(root, "addSubview:", label);
        var button = objc.call(objc.class("UIButton"), "buttonWithType:", 1);
        objc.call(button, "setFrame:", objc.rect(20, 90, 200, 44));
        objc.call(button, "setTitle:forState:", "返回", 0);
        var target = objc.target(function () { go.send("button_clicked"); scriptUi.close(); });
        objc.call(button, "addTarget:action:forControlEvents:", target, objc.sel("invoke:"), 64);
        objc.call(root, "addSubview:", button);
        "UIKit ready";
    `))
	frame := images.CaptureScreen(0, 0, 0, 0, display.GetDisplayId())
	if frame != nil {
		fmt.Println("副屏像素范围", frame.Bounds())
	}
	select {
	case <-closed:
	case <-time.After(2 * time.Minute):
	}
}

func main() {}
