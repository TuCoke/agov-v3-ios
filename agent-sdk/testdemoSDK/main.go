package main

import (
	"autogov.dev/sdk/app"
	"autogov.dev/sdk/device"
	"autogov.dev/sdk/motion"
	"autogov.dev/sdk/utils"

	"testdemoSDK/mylogic" // ← 用户自己的包(自由文件夹/包结构)
)

func main() {
	utils.Log("injector=%v %s %dx%d", motion.Init(), device.Model(), func() int { w, _ := device.Size(); return w }())
	app.Launch("com.android.settings")
	utils.Sleep(1500)

	// 调用户自建包(内部混用我们的 OCR/uiacc + 标准库 sort)
	for i, h := range mylogic.ScanTexts(4) {
		if i >= 5 {
			break
		}
		utils.Log("hit %s", h)
	}
	utils.Log("click 蓝牙 = %v", mylogic.ClickText("蓝牙"))
	motion.Home()
	utils.Log("done")
}
