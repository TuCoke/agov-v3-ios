// Package testmotion 测试 motion 包(触控 / 按键)。
// 动作类真实效果要看画面;这里打印返回值 + 在屏幕中央做安全手势。
package testmotion

import (
	"gomaton.dev/sdk/device"
	"gomaton.dev/sdk/motion"
	"gomaton.dev/sdk/utils"
	"testdemoSDK/demo/tk"
)

func Run() {
	tk.Sec("motion —— 触控 / 按键")

	tk.V("Init(桥就绪)", motion.Init())
	tk.V("HasInjector(低延迟注入)", motion.HasInjector())

	w, h := device.Size()
	cx, cy := w/2, h/2

	motion.Tap(cx, cy)
	tk.A("Tap(中心)", true)
	utils.Sleep(300)

	motion.Swipe(cx, cy+h/4, cx, cy-h/4, 400, 0, 0)
	tk.A("Swipe(上滑)", true)
	utils.Sleep(500)

	motion.LongPress(cx, cy, 600)
	tk.A("LongPress(中心600ms)", true)
	utils.Sleep(300)

	// 分解触摸(需要桥)
	motion.TouchDown(cx, cy, 0, 0)
	motion.TouchMove(cx+50, cy+50, 0, 0)
	motion.TouchUp(cx+50, cy+50, 0, 0)
	tk.A("TouchDown/Move/Up", true)
	utils.Sleep(300)

	// 双指缩放(需要桥)
	tk.A("Pinch(放大)", motion.Pinch(cx, cy, 100, 400, 400))
	utils.Sleep(500)

	// 导航键
	motion.Home(0)
	tk.A("Home", true)
	utils.Sleep(500)
	motion.Recents(0)
	tk.A("Recents", true)
	utils.Sleep(500)
	motion.Back(0)
	tk.A("Back", true)
	utils.Sleep(300)
	motion.Menu()
	tk.A("Menu", true)
	utils.Sleep(300)

	// 音量键(可逆:加一下再减一下)
	motion.VolumeUp(0)
	utils.Sleep(200)
	motion.VolumeDown(0)
	tk.A("VolumeUp/VolumeDown", true)

	tk.N("Power/Notifications/Text/Enter/Paste/Key 见备注:")
	tk.N("Power 会灭屏、Notifications 会拉通知栏,跳过以免影响后续;Text/Enter/Paste 需焦点输入框(见 testime)")
}
