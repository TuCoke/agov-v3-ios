package commands

import (
	"fmt"
	"strconv"
	"sync"

	"autogov1/v2/agent/core"
	"autogov1/v2/device/android/app"
	"autogov1/v2/device/android/info"
)

func init() {
	core.Register("wake", func(ctx *core.Ctx, c core.Cmd) { device.Wake(); actionReturned(ctx, c) })
	core.Register("sleep", func(ctx *core.Ctx, c core.Cmd) { device.Sleep(); actionReturned(ctx, c) })

	// 设备控制批量命令(对标 AutoGo device 包;settings/media/cmd,agent 为 shell uid 可直接执行)
	core.Register("set_brightness", func(ctx *core.Ctx, c core.Cmd) { core.Go(ctx, func() { setBrightness(ctx, c) }) })
	core.Register("set_volume", func(ctx *core.Ctx, c core.Cmd) { core.Go(ctx, func() { setVolume(ctx, c) }) })
	core.Register("set_screen", func(ctx *core.Ctx, c core.Cmd) { core.Go(ctx, func() { setScreen(ctx, c) }) })
	core.Register("reboot", func(ctx *core.Ctx, c core.Cmd) { core.Go(ctx, func() { reboot(ctx, c) }) })
	core.Register("vibrate", func(ctx *core.Ctx, c core.Cmd) { core.Go(ctx, func() { vibrate(ctx, c) }) })
	core.Register("device_info", func(ctx *core.Ctx, c core.Cmd) { core.Go(ctx, func() { deviceInfo(ctx, c) }) })
	core.Register("set_battery", func(ctx *core.Ctx, c core.Cmd) { core.Go(ctx, func() { setBattery(ctx, c) }) })
	core.Register("notifications", func(ctx *core.Ctx, c core.Cmd) { core.Go(ctx, func() { notifications(ctx, c) }) })
}

// setBattery 模拟电量/状态(value=电量0-100,status=1没充2充3没插4不充5满;两者都<=0 视作 reset)。
func setBattery(ctx *core.Ctx, c core.Cmd) {
	if c.Value < 0 && c.Status <= 0 {
		device.ResetBattery()
		opResult(ctx, c.ID, true, "已恢复真实电池", nil)
		return
	}
	device.SetBattery(c.Value, c.Status)
	opResult(ctx, c.ID, true, "已模拟电池 电量="+itoa(c.Value)+" 状态="+itoa(c.Status), nil)
}

// notifications 读当前通知(查询类,回 data;best-effort dumpsys 解析)。
func notifications(ctx *core.Ctx, c core.Cmd) {
	ns := device.Notifications()
	opResult(ctx, c.ID, true, fmt.Sprintf("通知 %d 条", len(ns)), ns)
}

// setBrightness 设置手动亮度(value 0~255)。
func setBrightness(ctx *core.Ctx, c core.Cmd) {
	device.SetBrightness(c.Value)
	opResult(ctx, c.ID, true, "已设亮度 "+itoa(c.Value), nil)
}

// setVolume 设置音量(stream 3=媒体 5=通知 4=闹钟 2=铃声,默认媒体;value=目标值)。
func setVolume(ctx *core.Ctx, c core.Cmd) {
	stream := c.Stream
	if stream == 0 {
		stream = 3 // 默认媒体音量
	}
	device.SetVolume(stream, c.Value)
	opResult(ctx, c.ID, true, "已设音量 流"+itoa(stream)+"="+itoa(c.Value), nil)
}

// setScreen 点亮/熄灭屏幕(on)。
func setScreen(ctx *core.Ctx, c core.Cmd) {
	device.SetDisplayPower(c.On)
	if c.On {
		opResult(ctx, c.ID, true, "已点亮屏幕", nil)
	} else {
		opResult(ctx, c.ID, true, "已熄屏", nil)
	}
}

// reboot 重启设备(需 root/权限;失败原样回错误)。
func reboot(ctx *core.Ctx, c core.Cmd) {
	if err := device.Reboot(); err != nil {
		opResult(ctx, c.ID, false, "重启失败(需 root/REBOOT 权限): "+err.Error(), nil)
		return
	}
	opResult(ctx, c.ID, true, "已下发重启", nil)
}

// vibrate 震动 value 毫秒(默认 300)。
func vibrate(ctx *core.Ctx, c core.Cmd) {
	ms := c.Value
	if ms <= 0 {
		ms = 300
	}
	if err := device.Vibrate(ms); err != nil {
		opResult(ctx, c.ID, false, "震动失败: "+err.Error(), nil)
		return
	}
	opResult(ctx, c.ID, true, "已震动 "+itoa(ms)+"ms", nil)
}

// deviceInfo 汇总设备状态(型号/系统/分辨率/电量/亮度/音量/IP/屏幕等)。查询类,回 data。
// 关键:~20 个字段各要一次 shell/桥调用,串行会累加到超过服务端查询超时(实测个别 dumpsys/
// service call 达数百 ms,叠加破 8s)。故【并行】采集——总延迟≈最慢一项,而非累加。
// (对标 AutoGo:它 device.* 是各自按需单独调、不聚合,所以没这问题;我们既要一次快照,就得并行。)
func deviceInfo(ctx *core.Ctx, c core.Cmd) {
	info := make(map[string]any, 24)
	var mu sync.Mutex
	var wg sync.WaitGroup
	set := func(kv map[string]any) {
		mu.Lock()
		for k, v := range kv {
			info[k] = v
		}
		mu.Unlock()
	}
	run := func(f func()) {
		wg.Add(1)
		go func() { defer wg.Done(); f() }()
	}

	run(func() { w, h := device.Size(); set(map[string]any{"width": w, "height": h}) })
	run(func() { cur, max := device.GetVolume(3); set(map[string]any{"volumeMedia": cur, "volumeMax": max}) })
	run(func() { t, a := device.MemInfo(); set(map[string]any{"memTotalKB": t, "memAvailKB": a}) })
	run(func() { set(map[string]any{"model": device.Model()}) })
	run(func() { set(map[string]any{"androidVer": device.AndroidVersion()}) })
	run(func() { set(map[string]any{"serial": device.Serial()}) })
	run(func() { set(map[string]any{"dpi": device.Density()}) })
	run(func() { set(map[string]any{"rotation": device.Rotation()}) })
	run(func() { set(map[string]any{"battery": device.Battery()}) })
	run(func() { set(map[string]any{"brightness": device.GetBrightness()}) })
	run(func() { set(map[string]any{"brightAuto": device.GetBrightnessMode() == 1}) })
	run(func() { set(map[string]any{"screenOn": device.IsScreenOn()}) })
	run(func() { set(map[string]any{"unlocked": device.ScreenUnlocked()}) })
	run(func() { set(map[string]any{"ip": device.GetIp()}) })
	run(func() { set(map[string]any{"wifiMac": device.GetWifiMac()}) })
	run(func() { set(map[string]any{"androidId": device.GetAndroidId()}) })
	run(func() { set(map[string]any{"imei": device.Imei()}) }) // 已带超时(见 device.Imei)
	run(func() { set(map[string]any{"foreground": device.Foreground()}) })
	run(func() {
		st := device.BatteryStatus()
		set(map[string]any{"batteryStatus": st, "batteryStatusText": batteryStatusText(st)})
	})
	run(func() { set(map[string]any{"currentActivity": app.CurrentActivity()}) })
	run(func() { set(map[string]any{"browserPackage": app.GetBrowserPackage()}) })
	wg.Wait()

	opResult(ctx, c.ID, true, fmt.Sprintf("%v / Android %v", info["model"], info["androidVer"]), info)
}

// batteryStatusText 把电池状态码译成可读文本(码义见 device.BatteryStatus)。
func batteryStatusText(code int) string {
	switch code {
	case 2:
		return "充电中"
	case 3:
		return "放电中"
	case 4:
		return "未充电"
	case 5:
		return "已充满"
	default:
		return "未知"
	}
}

func itoa(n int) string { return strconv.Itoa(n) }
