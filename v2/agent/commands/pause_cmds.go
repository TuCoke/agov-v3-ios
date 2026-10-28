package commands

import (
	"time"

	"autogov1/v2/agent/core"
	"autogov1/v2/agent/pausegate"
)

// pause_kernel:远程停机。落闸 + 自己退出,守护看到闸就不再拉。
//
// 【为什么需要它】APK 里那个「停止内核」勾选框,在我们的主力形态上用不上 ——
// 主力是"非 root + adb 装机、不装 APK"(见 aa.bat 的非 root 分支,它一条 install 都没有)。
// 那些设备上没有 APK,勾选框无从谈起,而闸本身只是一个文件,agent 自己就能落。
//
// 【和 restart 的区别】restart 是退出让守护重拉(换配置/换内核用);
// pause 是退出【并且让守护别再拉】。两者的退出码不同,守护据此区别对待。
func init() {
	core.Register("pause_kernel", func(ctx *core.Ctx, c core.Cmd) { core.Go(ctx, func() { pauseKernel(ctx, c) }) })
}

func pauseKernel(ctx *core.Ctx, c core.Cmd) {
	if err := pausegate.Raise(); err != nil {
		opResult(ctx, c.ID, false, "落闸失败(写不了闸文件): "+err.Error(), nil)
		return
	}
	// 【回执必须在退出之前发出去】。退出之后这条 WS 帧就没人发了,控制台看到的是
	// "命令发了但没有任何回音" —— 而那恰恰最让人怀疑"是不是没生效"。
	// 同一个道理在 switch_conn 上踩过一次,那边也是先回执再断连。
	opResult(ctx, c.ID, true,
		"已停止内核。恢复:在控制台点唤醒(设备最迟 60 秒后自己起来),"+
			"或删掉 "+pausegate.Path, nil)

	// 留一点时间把回执真正写出网卡再退。500ms 是经验值:WS 写缓冲刷出去足够,
	// 又不至于让用户觉得"点了半天没反应"。
	time.Sleep(500 * time.Millisecond)
	// 走 ExitNow 而不是裸 os.Exit:它会把保活改过的系统设置(屏幕常亮 / Doze 压制)
	// 还原回去。少这一步的话内核是停了,手机屏幕还亮着,电照样掉。
	pausegate.ExitNow("收到远程停止命令")
}
