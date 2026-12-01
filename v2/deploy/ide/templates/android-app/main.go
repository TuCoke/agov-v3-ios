package main

import (
	"fmt"

	"github.com/TuCoke/agov-sdk/app"
	"github.com/TuCoke/agov-sdk/images"
	"github.com/TuCoke/agov-sdk/motion"
	"github.com/TuCoke/agov-sdk/utils"
)

func main() {
	utils.Log("AutoAgent 启动")

	// 截图拿屏幕尺寸（空壳下返回 nil，真机下返回 NRGBA）
	w, h := 1080, 2400
	if img := images.Capture(0, 0, 0, 0); img != nil {
		w, h = img.Bounds().Dx(), img.Bounds().Dy()
	}
	fmt.Println("屏幕:", w, "x", h)

	// 示例流程：回桌面 → 打开计算器
	motion.Home(0)
	utils.Sleep(800)
	if app.Installed("com.android.calculator2") {
		app.Launch("com.android.calculator2", 0)
		utils.Sleep(1500)
	}
	utils.Log("结束")
}
