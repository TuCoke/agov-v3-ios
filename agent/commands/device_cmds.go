package commands

import (
	"fmt"
	"strconv"

	"autogov1/agent/core"
	"autogov1/agent/device"
)

func init() {
	core.Register("wake", func(ctx *core.Ctx, c core.Cmd) { device.Wake() })
	core.Register("sleep", func(ctx *core.Ctx, c core.Cmd) { device.Sleep() })

	// 设备控制批量命令(对标 AutoGo device 包;settings/media/cmd,agent 为 shell uid 可直接执行)
	core.Register("set_brightness", func(ctx *core.Ctx, c core.Cmd) { go setBrightness(ctx, c) })
	core.Register("set_volume", func(ctx *core.Ctx, c core.Cmd) { go setVolume(ctx, c) })
	core.Register("set_screen", func(ctx *core.Ctx, c core.Cmd) { go setScreen(ctx, c) })
	core.Register("reboot", func(ctx *core.Ctx, c core.Cmd) { go reboot(ctx, c) })
	core.Register("vibrate", func(ctx *core.Ctx, c core.Cmd) { go vibrate(ctx, c) })
	core.Register("device_info", func(ctx *core.Ctx, c core.Cmd) { go deviceInfo(ctx, c) })
	core.Register("set_battery", func(ctx *core.Ctx, c core.Cmd) { go setBattery(ctx, c) })
	core.Register("notifications", func(ctx *core.Ctx, c core.Cmd) { go notifications(ctx, c) })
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
func deviceInfo(ctx *core.Ctx, c core.Cmd) {
	w, h := device.Size()
	mediaCur, mediaMax := device.GetVolume(3)
	memTotal, memAvail := device.MemInfo()
	info := map[string]any{
		"model":       device.Model(),
		"androidVer":  device.AndroidVersion(),
		"serial":      device.Serial(),
		"width":       w,
		"height":      h,
		"dpi":         device.Density(),
		"rotation":    device.Rotation(),
		"battery":     device.Battery(),
		"brightness":  device.GetBrightness(),
		"brightAuto":  device.GetBrightnessMode() == 1,
		"volumeMedia": mediaCur,
		"volumeMax":   mediaMax,
		"screenOn":    device.IsScreenOn(),
		"unlocked":    device.ScreenUnlocked(),
		"memTotalKB":  memTotal,
		"memAvailKB":  memAvail,
		"ip":          device.GetIp(),
		"wifiMac":     device.GetWifiMac(),
		"androidId":   device.GetAndroidId(),
		"imei":        device.Imei(),
		"foreground":  device.Foreground(),
	}
	opResult(ctx, c.ID, true, device.Model()+" / Android "+device.AndroidVersion(), info)
}

func itoa(n int) string { return strconv.Itoa(n) }
