package commands

import (
	"fmt"
	"time"

	"autogov1/v2/agent/core"
	"autogov1/v2/device/android/info"
	"autogov1/v2/device/android/input"
	"autogov1/v2/device/android/media"
	"autogov1/v2/device/android/system"
)

// P2 补齐命令(对标 AutoGo media/ime/system/device 真源码):字段复用 Path/Val/Value。
func init() {
	core.Register("scan_media", func(ctx *core.Ctx, c core.Cmd) { core.Go(ctx, func() { scanMedia(ctx, c) }) })       // Path
	core.Register("get_ime_list", func(ctx *core.Ctx, c core.Cmd) { core.Go(ctx, func() { getIMEList(ctx, c) }) })    //
	core.Register("set_ime", func(ctx *core.Ctx, c core.Cmd) { core.Go(ctx, func() { setIME(ctx, c) }) })             // Val=ime id
	core.Register("ime_on", func(ctx *core.Ctx, c core.Cmd) { core.Go(ctx, func() { imeOn(ctx, c) }) })               // 开 IME 会话(切 ADBKeyBoard)
	core.Register("ime_off", func(ctx *core.Ctx, c core.Cmd) { core.Go(ctx, func() { imeOff(ctx, c) }) })             // 结束 IME 会话(切回原输入法)
	core.Register("cancel_vibration", func(ctx *core.Ctx, c core.Cmd) { core.Go(ctx, func() { cancelVib(ctx, c) }) }) //
	core.Register("cpu_usage", func(ctx *core.Ctx, c core.Cmd) { core.Go(ctx, func() { cpuUsage(ctx, c) }) })         // Value=pid
	core.Register("restart_agent", func(ctx *core.Ctx, c core.Cmd) { core.Go(ctx, func() { restartAgent(ctx, c) }) }) //
}

// scanMedia 扫描媒体文件进媒体库(对标 AutoGo media.ScanFile)。
func scanMedia(ctx *core.Ctx, c core.Cmd) {
	out, err := media.ScanFile(c.Path)
	if err != nil {
		opResult(ctx, c.ID, false, "扫描失败: "+out, nil)
		return
	}
	opResult(ctx, c.ID, true, "已扫描 "+c.Path, map[string]any{"out": out})
}

// getIMEList 已安装输入法列表(对标 AutoGo ime.GetIMEList)。
func getIMEList(ctx *core.Ctx, c core.Cmd) {
	opResult(ctx, c.ID, true, "输入法列表", map[string]any{"imes": device.IMEList()})
}

// setIME 切换当前输入法(对标 AutoGo ime.SetCurrentIME)。Val=输入法 id。
func setIME(ctx *core.Ctx, c core.Cmd) {
	if err := device.SetIME(c.Val); err != nil {
		opResult(ctx, c.ID, false, "切换输入法失败: "+err.Error(), nil)
		return
	}
	opResult(ctx, c.ID, true, "已切换输入法: "+c.Val, nil)
}

// imeOn 开启 IME 输入会话:记住当前输入法 → 切到 ADBKeyBoard。整段自动化开头调一次。
// 之后 input_text 走 commitText(评论框/搜索框通吃、不砸底部弹层),任务结束调 ime_off 切回。
func imeOn(ctx *core.Ctx, c core.Cmd) {
	if err := motion.IMEBegin(); err != nil {
		opResult(ctx, c.ID, false, "开 IME 会话失败: "+err.Error(), nil)
		return
	}
	opResult(ctx, c.ID, true, "IME 会话已开启(ADBKeyBoard)", nil)
}

// imeOff 结束 IME 输入会话:切回会话开始前记住的原输入法。任务结束/异常都要调,
// 不然人对着无键盘的 ADBKeyBoard 打不了字。
func imeOff(ctx *core.Ctx, c core.Cmd) {
	if err := motion.IMEEndChecked(); err != nil {
		opResult(ctx, c.ID, false, "输入法收尾失败: "+err.Error(), nil)
		return
	}
	opResult(ctx, c.ID, true, "IME 会话已结束(切回原输入法)", nil)
}

// cancelVib 取消震动(对标 AutoGo device.CancelVibration)。
func cancelVib(ctx *core.Ctx, c core.Cmd) {
	if err := device.CancelVibration(); err != nil {
		opResult(ctx, c.ID, false, "取消震动失败: "+err.Error(), nil)
		return
	}
	opResult(ctx, c.ID, true, "已取消震动", nil)
}

// cpuUsage 进程 CPU 占用(对标 AutoGo system.GetCpuUsage)。Value=pid。
func cpuUsage(ctx *core.Ctx, c core.Cmd) {
	pid := c.Value
	cpu := system.CpuUsage(pid)
	opResult(ctx, c.ID, true, fmt.Sprintf("pid %d CPU %.1f%%", pid, cpu),
		map[string]any{"pid": pid, "cpu": cpu, "memKB": system.MemKB(pid)})
}

// restartAgent 重启 agent(对标 AutoGo system.RestartSelf:退出由看护重拉)。先回执再延时退出。
func restartAgent(ctx *core.Ctx, c core.Cmd) {
	opResult(ctx, c.ID, true, "agent 重启中(由看护重拉)", nil)
	core.Go(ctx, func() {
		time.Sleep(300 * time.Millisecond)
		system.RestartSelf()
	})
}
