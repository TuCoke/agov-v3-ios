package commands

import (
	"autogov1/v2/agent/core"
	"autogov1/v2/agent/keepalive"
)

// keepalive 命令:控制台可开关息屏保活。action=1 开,其它关。
//
// 【开关状态要落盘】。原来只调 On/Off,状态只活在进程内存里 —— 于是:
//   - 停止内核再恢复:守护按【装机时定死的命令行】重拉 agent,不知道你在控制台开过保活
//   - agent 被 LMK 杀掉后重拉:同理
//
// 两种情况下用户的体感都是"我明明开着,怎么自己没了"。
// SetWanted 把它变成设备上的持久事实,谁拉起 agent 都认(见 main 的启动判断)。
func init() {
	core.Register("keepalive", func(ctx *core.Ctx, c core.Cmd) {
		on := c.Action == 1
		keepalive.SetWanted(on) // 先记下意图,再执行 —— 中途崩了至少意图还在
		if on {
			keepalive.On()
		} else {
			keepalive.Off()
		}
		opResult(ctx, c.ID, true, "保活设置已更新", nil)
	})
}
