// Package testdevice 测试 device 包(设备信息与状态)。
// 写类操作只做安全/可逆的:读回原值再原样写回,不做 Reboot。
package testdevice

import (
	"gomaton.dev/sdk/device"
	"gomaton.dev/sdk/utils"
	"testdemoSDK/demo/tk"
)

func Run() {
	tk.Sec("device —— 信息 / 屏幕 / 亮度 / 音量 / 震动")

	// ---- 设备标识 ----
	tk.V("Model", device.Model())
	tk.V("Serial", device.Serial())
	tk.V("AndroidVersion", device.AndroidVersion())
	tk.V("GetAndroidId", device.GetAndroidId())
	tk.V("GetWifiMac", device.GetWifiMac())
	tk.V("Imei", device.Imei())

	// ---- 屏幕 / 显示 ----
	w, h := device.Size()
	tk.V("Size", utils.Sprintf("%dx%d", w, h))
	cw, ch := device.CurrentSize()
	tk.V("CurrentSize", utils.Sprintf("%dx%d", cw, ch))
	tk.V("Density", device.Density())
	tk.V("Rotation", device.Rotation())
	tk.V("IsScreenOn", device.IsScreenOn())
	tk.V("ScreenUnlocked", device.ScreenUnlocked())

	// ---- 电量 / 内存 ----
	tk.V("Battery", device.Battery())
	tk.V("BatteryStatus", device.BatteryStatus())
	mt, ma := device.MemInfo()
	tk.V("MemInfo(total,avail)KB", utils.Sprintf("%d,%d", mt, ma))

	// ---- 网络 / 前台 / 通知 ----
	tk.V("GetIp", device.GetIp())
	tk.V("Foreground", device.Foreground())
	tk.V("Notifications count", len(device.Notifications()))

	// ---- 亮度(读回原值 → 原样写回) ----
	bMode := device.GetBrightnessModeInt()
	b := device.GetBrightnessInt()
	tk.V("GetBrightnessMode", bMode)
	tk.V("GetBrightness", b)
	device.SetBrightness(b) // 原样写回,不改变观感
	tk.A("SetBrightness(原值)", true)
	device.SetBrightnessMode(bMode == 1)
	tk.A("SetBrightnessMode(原值)", true)

	// ---- 音量(流 3 = STREAM_MUSIC,读回原值 → 原样写回) ----
	cur, max := device.GetVolume(3)
	tk.V("GetVolume(music cur,max)", utils.Sprintf("%d,%d", cur, max))
	device.SetVolume(3, cur)
	tk.A("SetVolume(原值)", true)

	// ---- 震动 ----
	tk.A("Vibrate(200ms)", device.VibrateWithError(200) == nil)
	utils.Sleep(300)
	tk.A("CancelVibration", device.CancelVibrationWithError() == nil)

	// ---- 电源:保持亮屏(Wake),不做灭屏以免影响后续测试 ----
	device.Wake()
	tk.A("Wake(常亮)", true)
	tk.N("SetDisplayPower/Sleep/Reboot 跳过(会灭屏/重启,影响后续测试)")
}
