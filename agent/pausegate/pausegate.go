// Package pausegate 停机闸 —— 用户说"停止内核"之后,让 agent【自己退出】,
// 而不是等外面来杀它。
//
// 【为什么不能靠外部 kill】原来的做法是 APK 调 pkill。它在我们的主力形态
// (非 root + adb 装机、不装 APK)上根本不成立:
//
//  1. pkill 要走特权通道(root 或 adb-tcp)。非 root 且 adb-tcp 没开时,
//     AgentLauncher.priv() 直接返回 null —— 命令【压根没执行】。更糟的是判活用的
//     pgrep 也执行不了、同样返回 null,于是代码判定"已经停了",界面报「已停止」,
//     而 agent 一直好好跑着。这就是"勾了停止有时候不停"的真凶。
//  2. 就算杀掉了,守护循环 2 秒后又把它拉起来。
//
// 【闸文件为什么救不了正在跑的 agent】守护循环长这样:
//
//	while true; do
//	  if [ -f pause ]; then sleep 5; continue; fi
//	  agent.bin ...        # ← 阻塞在这一行
//	  sleep 2
//	done
//
// agent 不退出,循环就卡在那一行,永远检查不到闸。所以闸只能防"死后被拉起",
// 停不了"正在跑的" —— 必须由 agent 自己看。
//
// 【改成自己看之后】APK 只要写一个文件(写的是它自己的目录,一定成功),不需要
// 任何特权通道,界面也不用等 pkill 往返 —— 顺手把"停止很慢"一起治了。
// 没装 APK 的设备同样能用:服务端下发 pause_kernel,agent 自己落闸(见 commands)。
//
// 【恢复是怎么做到的】落闸之后 agent 就下线了,它自己再也收不到任何指令 ——
// 所以恢复【不可能】由 agent 完成,只能由设备上还活着的那个守护 sh 来。
// 装机脚本种下的守护在停机期间每 60 秒问一次服务端(GET /api/agent/wake/<id>),
// 拿到 "run" 就把闸文件删掉,下一轮循环自然把 agent 拉起来。
//
// 也就是说:落闸的是 agent,抬闸的是守护,两边都只认这一个文件,谁也不用认识谁。
//
// 例外是【人在手机上亲手勾的停止】(APK 勾选框):它会额外写一个 agent.paused.local,
// 守护看到就不去问服务端 —— 服务端不知道你在手机上按了什么,不加这个标记的话
// 一分钟后它就把你刚停掉的机器叫醒了。规矩是"谁停的谁起"。
package pausegate

import (
	"log"
	"os"
	"path/filepath"
	"time"
)

// Path 闸文件。存在 = 停机。
//
// 【为什么钉死在这个路径】它要被四方共同认得:
//   - APK 的「停止内核」勾选框(写自己的 external files 目录,app uid 写得了)
//   - 装机脚本里的守护循环(shell 读得了,/sdcard 全局可读)
//   - agent 自己(下面这段)
//   - 服务端下发的 pause_kernel 命令
//
// 换成"跟着 -heartbeat 走"过不了这一关:aa.bat 的非 root 分支根本不传 -heartbeat,
// 那条路上闸就没有落脚点了 —— 而那恰恰是我们的主力形态。
const Path = "/sdcard/Android/data/com.autoagent/files/agent.paused"

// checkInterval 多久看一眼闸。
//
// 【为什么是 1 秒而不是 5 秒】这个间隔就是"点了停止之后要等多久"的全部。
// 原来定 5 秒,配合 APK 那边一句阻塞的 pkill 来抢时间 —— 结果 pkill 走 su/adb-tcp
// 本身就要等往返、通道不通还要等超时,按钮灰着不动好几秒,比 5 秒还难受。
// 现在把 pkill 整个去掉、靠这里查得勤一点:停止路径上再没有任何阻塞调用。
//
// 1 秒的成本可以忽略:一次 os.Stat 而已。闸文件在 /sdcard(FUSE)上,
// 一次约 1 毫秒,合下来是千分之一的 CPU —— 换"点了就停"值得。
const checkInterval = time.Second

// ExitPaused 因落闸而退出的退出码。
//
// 【绝对不能用 3】。3 是 exitDuplicate,守护脚本看到 3 会 `break` —— 彻底不再看护。
// 那样"取消勾选"之后就再没人把 agent 拉回来,停止变成不可逆的。
// 用 0:守护继续循环,下一轮看到闸就 sleep 5 continue;抬闸后它自己把 agent 拉回来。
const ExitPaused = 0

// OnExit 落闸退出【之前】要做的收尾。由 main 注入。
//
// 【为什么非有不可】—— agent 进程没了不等于手机消停了。保活期间我们改过几样
// 系统设置,它们不随进程消失:
//
//	settings put system screen_off_timeout 2147483647   屏幕永不熄
//	svc power stayon true                                同上
//	dumpsys deviceidle disable                           压着 Doze,不进深度休眠
//
// 不还原的话,"停止内核"之后屏幕还一直亮着、系统还不许休眠 —— 内核是停了,
// 电照掉,而且掉得比平时还快。用户会觉得"停了个寂寞"。
//
// 做成注入而不是直接 import keepalive:pausegate 要被 commands 和 main 同时用,
// 保持它零依赖才好单测(测的是"看到文件就退",不该被保活那一堆 shell 调用拖住)。
var OnExit func()

// Down 闸落着吗。
func Down() bool {
	_, err := os.Stat(Path)
	return err == nil
}

// ExitNow 收尾并退出。落闸的三条路(启动即退 / 巡检发现 / pause_kernel 命令)共用它,
// 免得哪条路漏掉收尾 —— 漏掉的那条正好就是"停了还耗电"的来源。
func ExitNow(reason string) {
	log.Printf("[pause] %s(%s),主动退出。删掉该文件即可恢复。", reason, Path)
	if OnExit != nil {
		OnExit()
	}
	os.Exit(ExitPaused)
}

// Watch 启动时查一次,之后每 5 秒查一次;闸落下就自己退出。
//
// 【启动时那次不能省】守护循环在落闸期间仍可能每 2 秒试着拉一次 —— 它只在自己
// 那一轮的开头检查闸,而升级前装的老脚本压根不检查。启动即退能把这种情况的
// 代价压到最小(一个进程起来立刻退,不会真的连上服务端去抢设备)。
func Watch() {
	if Down() {
		ExitNow("停机闸已落下,本次不启动")
	}
	go func() {
		for {
			time.Sleep(checkInterval)
			if Down() {
				ExitNow("检测到停机闸")
			}
		}
	}()
}

// Raise 落闸。给 pause_kernel 命令用 —— 没装 APK 的设备靠它远程停。
//
// 目录可能不存在:没装 APK 的机器上 /sdcard/Android/data/com.autoagent/ 是空的。
// agent 跑在 shell 身份下,建这个目录没问题。
func Raise() error {
	if err := os.MkdirAll(filepath.Dir(Path), 0o755); err != nil {
		return err
	}
	f, err := os.Create(Path)
	if err != nil {
		return err
	}
	return f.Close()
}

// Lift 抬闸。agent 落闸后就下线了、自己用不上这个函数 ——
// 它是给【启动路径】用的:装机脚本/APK 重新启动 agent 时先把闸抬掉,
// 否则新起来的 agent 一看闸还在就立刻退,表现成"装完了却连不上"。
func Lift() error {
	err := os.Remove(Path)
	if os.IsNotExist(err) {
		return nil
	}
	return err
}
