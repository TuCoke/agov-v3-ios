package commands

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"autogov1/v2/agent/core"
	"autogov1/v2/device/android/input"
	"autogov1/v2/device/android/layout"
)

// self_uninstall:把我们自己从这台手机上【彻底清干净】。
//
// 【为什么必须由 agent 自己做,而不是靠 adb】
// 移除设备最常用的场景恰恰是"那台机器不在我手边"——一堆手机放在别处,人在控制台上点。
// 只做 adb 卸载的话,这个功能对远程机器等于不存在。agent 本来就跑在设备上、还是 root/shell 身份,
// 卸载 APK + 删文件它全干得了,一条命令就够,不需要电脑。
// 桌面客户端里的 adb 卸载仍然保留,那是"agent 已经连不上了"时的兜底手段。
//
// 【为什么要写一个脚本再 detach,而不是在 agent 进程里删】
// 我们要删的东西里包含 agent.bin 自己、以及正在被使用的 so/dex。进程一边跑一边把自己删掉,
// 删到一半被 kill 就成了"半卸载"状态:文件删了一部分、APK 还在、看护还在拉。
// 交给一个独立的 sh 脚本(先 sleep 一下等 agent 退出),它跑完再删掉自己 —— 干净、可重入。
//
// 顺序不能换,每一步都有原因:
//  1. am force-stop + pm uninstall   先断看护的根。APK 里的 AgentService 会看着 agent、
//     死了就重拉;不先卸掉它,后面删掉的 agent.bin 会被它从 assets 里重新释放出来。
//  2. pkill 桥 / agent               桥占着 UiAutomation,agent 占着单例锁,都得停。
//     adb 直连模式下还有个 `nohup sh ... while true` 看护循环,它的命令行里含 agent.bin,
//     所以 pkill -f agent.bin 一并带走(这也是为什么本脚本自己的命令行里不能出现 agent.bin
//     —— 文件名写在脚本【内容】里没关系,pkill -f 匹配的是命令行)。
//  3. rm                             agent.bin、utils.dex、三个 so、两套模型、A/B 双槽、日志和临时文件。
//  4. rm 自己
//
// 卸载脚本自身也放在当前布局里 —— 写死 autogov2 时,面具模块(扁平 /data/local/tmp)
// 和 APK 壳(槽布局)那两种部署根本没有这个目录,os.WriteFile 直接失败 → 卸载命令全挂。
var uninstallScript = layout.File(".autogov-cleanup.sh")

// 要删的东西。列全比列少好:漏一个就是"卸载了却还剩 60MB 模型文件"。
//
// 【必须跟着布局走】布局规则是"agent.bin 所在目录就是根",而实际根有三种:
//
//	/data/local/tmp/slot_x(APK 壳双槽)、/data/local/tmp(面具模块扁平)、/data/local/tmp/autogov2(shell 部署)。
//
// 原来只列 autogov2 —— 前两种部署卸载后文件全留着,而 pkill 之后看护/壳会立刻把
// agent 重新拉起来,表现就是"卸载了又活过来"。所以下面在清单前动态插入当前布局根,
// 再保留 autogov2 作为历史残留清理。
var uninstallTargets = append(currentLayoutTargets(), []string{
	"/data/local/tmp/autogov2/agent.bin",
	"/data/local/tmp/autogov2/utils.dex",
	"/data/local/tmp/autogov2/slot_a", // 内核热更新 A/B 双槽
	"/data/local/tmp/autogov2/slot_b",
	"/data/local/tmp/autogov2/libc++_shared.so",
	"/data/local/tmp/autogov2/libopencv_java4.so",
	"/data/local/tmp/autogov2/libyolo.so",
	"/data/local/tmp/autogov2/libppocr.so",
	"/data/local/tmp/autogov2/ocr_det.bin",
	"/data/local/tmp/autogov2/ocr_det.param",
	"/data/local/tmp/autogov2/ocr_rec.bin",
	"/data/local/tmp/autogov2/ocr_rec.param",
	"/data/local/tmp/autogov2/yolov8n.bin",
	"/data/local/tmp/autogov2/yolov8n.param",
	"/data/local/tmp/autogov2/uidump.xml",
	"/data/local/tmp/autogov2/agent.log",
	"/data/local/tmp/autogov2/autogov",
	"/data/local/tmp/autogov2/aa.apk", // 装机时推上去的安装包
}...)

// currentLayoutTargets 返回【当前实际布局】里的文件,卸载时一并删掉。
//
// 布局根由正在运行的 agent.bin 决定(layout.Dir()),三种部署各不同:
// APK 壳 = /data/local/tmp/slot_x、面具模块 = /data/local/tmp、shell 部署 = /data/local/tmp/autogov2。
// 只删 autogov2 的话,前两种部署的文件全留着,而 pkill 之后看护会立刻把 agent 拉回来 ——
// 用户看到的就是"卸载了又活过来"。
func currentLayoutTargets() []string {
	dir := layout.Dir()
	if dir == "" {
		return nil
	}
	var out []string
	for _, name := range []string{
		"agent.bin", "agent.bin.ver", "agent.bin.bak", "agent.bin.pending",
		"utils.dex", "update.pending",
		"libc++_shared.so", "libopencv_java4.so", "libyolo.so", "libppocr.so",
		"ocr_det.bin", "ocr_det.param", "ocr_rec.bin", "ocr_rec.param",
		"yolov8n.bin", "yolov8n.param", "uidump.xml", "agent.log",
	} {
		out = append(out, filepath.Join(dir, name))
	}
	// 双槽部署:两个槽和它的 active 都在【上一层】(槽目录本身是 root/slot_x)。
	root := filepath.Dir(dir)
	if _, isSlot := layout.SlotOf(dir); isSlot {
		out = append(out,
			filepath.Join(root, "active"),
			layout.SlotDirAt(root, "a"),
			layout.SlotDirAt(root, "b"),
		)
	}
	return out
}

func init() {
	core.Register("self_uninstall", func(ctx *core.Ctx, c core.Cmd) { core.Go(ctx, func() { selfUninstall(ctx, c) }) })
}

func selfUninstall(ctx *core.Ctx, c core.Cmd) {
	script := buildCleanupScript()
	if err := os.WriteFile(uninstallScript, []byte(script), 0755); err != nil {
		opResult(ctx, c.ID, false, "写卸载脚本失败: "+err.Error(), nil)
		return
	}
	// setsid + nohup:必须彻底脱离 agent 的进程组。否则第 2 步 pkill 把 agent 打死时,
	// 同组的脚本会一起被带走 —— 那正是"删到一半"的由来。
	cmd := exec.Command("sh", "-c", "setsid nohup sh "+uninstallScript+" >/dev/null 2>&1 &")
	if err := cmd.Start(); err != nil {
		opResult(ctx, c.ID, false, "起卸载脚本失败: "+err.Error(), nil)
		return
	}
	_ = cmd.Wait()

	// 【回执必须在这里发,而且要等它真的写出去】。脚本 1 秒后就会把本进程打死,
	// 那之后再想告诉服务端"我开始卸了"已经没有机会 —— 服务端只会看到连接断开,
	// 分不清是"卸载成功"还是"手机掉线了"。
	opResult(ctx, c.ID, true, "已开始清理 v2 内核文件，旧版 APK 保留，连接随即断开", map[string]any{
		"wiping": true,
	})

	// 顺手把桥停掉:它占着 UiAutomation,而且是我们拉起来的孤儿源头之一。
	// 脚本里也会 pkill 一次,这里先来是为了让它有机会干净退出。
	_, _ = motion.UtilsExec("vid.stop")
}

// buildCleanupScript 生成清理脚本。
//
// 【脚本自己的命令行里不能出现 agent.bin】—— 见文件头注释:pkill -f agent.bin 会按命令行匹配,
// 而我们是 `sh /data/local/tmp/autogov2/.autogov-cleanup.sh`,不含那个词,所以不会自杀。
// 文件名出现在脚本【内容】里没有任何问题。
func buildCleanupScript() string {
	var b strings.Builder
	b.WriteString("#!/system/bin/sh\n")
	b.WriteString("sleep 1\n")
	// v2 清理只终止当前内核，不卸载同包名旧 APK，也不按进程名称杀其他版本。
	b.WriteString(fmt.Sprintf("kill -TERM %d 2>/dev/null\n", os.Getpid()))
	b.WriteString("sleep 1\n")
	// 3) 删文件
	b.WriteString("rm -rf")
	for _, p := range uninstallTargets {
		if !strings.HasPrefix(p, "/data/local/tmp/autogov2/") {
			continue
		}
		b.WriteString(" " + p)
	}
	b.WriteString("\n")
	b.WriteString("rm -f /data/local/tmp/autogov2/ocr_annot_*.png 2>/dev/null\n")
	// 4) 删自己
	b.WriteString(fmt.Sprintf("rm -f %s\n", uninstallScript))
	return b.String()
}
