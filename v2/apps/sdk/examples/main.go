// testdemoSDK —— 用户视角的 SDK 能力测试台。
//
// 每个 SDK 能力一个子包 demo/testXxx(各有 Run()),本文件按参数分发,
// 一个一个跑、看哪些 API 能用哪些不能。用法(在设备上由 agov 运行):
//
//	./testdemoSDK            跑全部
//	./testdemoSDK device     只跑 device
//	./testdemoSDK app        只跑 app
//	./testdemoSDK utils files storages ... 同理
//
// 一个测试 panic 不会中断其余(runOne 里 recover)。
package main

import (
	"gomaton.dev/sdk/motion"
	"gomaton.dev/sdk/utils"
	"os"
	"testdemoSDK/demo/testapp"
	"testdemoSDK/demo/testdevice"
	"testdemoSDK/demo/testfiles"
	"testdemoSDK/demo/testhttps"
	"testdemoSDK/demo/testimages"
	"testdemoSDK/demo/testime"
	"testdemoSDK/demo/testmedia"
	"testdemoSDK/demo/testmotion"
	"testdemoSDK/demo/testocr"
	"testdemoSDK/demo/teststorages"
	"testdemoSDK/demo/testsystem"
	"testdemoSDK/demo/testuiacc"
	"testdemoSDK/demo/testutils"
	"testdemoSDK/demo/testyolo"
)

type Hit struct {
	Text string
	Y    int
}

func main() {
	// 先拉起桥(motion/uiacc/ime/device 音量震动都要它);不调也会首次操作时自动拉起。
	utils.Log("### bridge injector=%v ###", motion.Init())

	tests := map[string]func(){
		"utils":    testutils.Run,
		"system":   testsystem.Run,
		"files":    testfiles.Run,
		"storages": teststorages.Run,
		"device":   testdevice.Run,
		"app":      testapp.Run,
		"images":   testimages.Run,
		"uiacc":    testuiacc.Run,
		"ocr":      testocr.Run,
		"ime":      testime.Run,
		"motion":   testmotion.Run,
		"media":    testmedia.Run,
		"https":    testhttps.Run,
		"yolo":     testyolo.Run,
	}
	// 全量顺序:先纯 Go/只读,再动作类,减少相互干扰。
	order := []string{
		"utils", "system", "files", "storages",
		"device", "app", "images", "uiacc",
		"ocr", "ime", "media", "https",
		"motion", "yolo",
	}

	//args := "ocr"
	args := os.Args[1:]
	if len(args) == 0 {
		utils.Log("### RUN ALL (%d 项) ###", len(order))
		for _, k := range order {
			runOne(k, tests[k])
		}
	} else {
		for _, k := range args {
			fn, ok := tests[k]
			if !ok {
				utils.Log("!!! 未知测试 %q(可选:%v)", k, order)
				continue
			}
			runOne(k, fn)
		}
	}
	utils.Log("### DONE ###")
}

// runOne 跑一个测试,recover 掉 panic,保证一个崩不影响其余。
func runOne(name string, fn func()) {
	defer func() {
		if r := recover(); r != nil {
			utils.Log("!!! [%s] PANIC: %v", name, r)
		}
	}()
	fn()
}
