package motion

import (
	"log"
	"os"
	"strconv"
	"strings"
	"syscall"
	"time"
)

// UiAutomation 槽位抢占。
//
// 【为什么需要这个】UiAutomation 在一台安卓上【只有一个】槽位:谁先
// registerUiTestAutomationService 谁独占,后来者一律拿到
//
//	IllegalStateException: UiAutomationService ...already registered!
//
// 真机踩过(2026-08-14,MI 5X):一个【孤儿 scrcpy server】(adb 客户端早退了、进程还在,
// PPID=1)占着这个槽,于是我们的控件树 / 粘贴 / 滚动 / 长按全废,而投屏和点击照常
// (它们走 SurfaceControl 和 /dev/input,和无障碍无关)。这种"一半好一半坏"最难查:
// 界面上只有一句"失败",谁也想不到去看 scrcpy 还活着。
// 更糟的是控件树失败后会退到 shell `uiautomator dump`,而那条路占的是同一个槽,
// 必然也失败 —— 实测 20 秒内白起了 20 个进程,每个都以 FATAL EXCEPTION 结束。
//
// 【为什么敢直接杀】这些进程都是"自动化工具的残留",本身就是别人忘了收拾的垃圾:
// 孤儿 scrcpy server、卡住的 uiautomator、uiautomator2 的 atx-agent、我们自己的孤儿桥。
// 手机是我们在托管的,槽位被占等于这台机器【干不了活】—— 让它一直废着比杀掉危险得多。
//
// 【为什么用白名单而不是"杀掉所有 app_process"】黑名单式的清理迟早杀到 system_server
// 或者别人的正经业务上。这里只认名单里这几种,认不出来的一律不动 ——
// 宁可这次修不好、留一条日志让人来看,也不能变成一个会乱杀进程的 agent。
//
// 【为什么按需触发,不在启动时无条件清理】只有真的拿到 "already registered" 才动手。
// 启动时无条件杀,会在我们压根不需要控件树(只点击/只投屏)的场合把别人的 scrcpy 干掉,
// 那是越权。证据驱动:先失败,再抢。
var uiSquatters = []struct{ pattern, name string }{
	{"com.genymobile.scrcpy", "scrcpy server(孤儿残留)"},
	{"com.android.commands.uiautomator", "uiautomator 命令"},
	{"com.github.uiautomator", "uiautomator2 助手 App"},
	{"atx-agent", "atx-agent(uiautomator2 守护进程)"},
	{"androidx.test.runner", "instrumentation 测试"},
	{"android.support.test.runner", "instrumentation 测试(旧)"},
	// 我们自己的孤儿桥。正常情况下桥随 agent 生死(socket EOF → System.exit),
	// 但 agent 被 kill -9 时来不及收尾就会留下孤儿 —— 它照样占着槽位。
	// 【当前这条桥会被排除】,见 reclaimUiAutomationLocked 里的 ppid/pid 判断。
	{"com.autogov.utils.Utils", "上一条 utils 桥(孤儿)"},
}

// reclaimCooldown 两次抢占之间的最小间隔。
//
// 不设的话:LLM 循环里每秒都可能发一条控件树命令,每条失败都触发一次全 /proc 扫描 + kill,
// 而杀掉之后槽位要等对方进程真正退出才空出来 —— 变成一个高频空转的杀进程循环。
const reclaimCooldown = 15 * time.Second

var lastReclaim time.Time

type procEntry struct {
	pid, ppid int
	cmdline   string
}

// reclaimUiAutomationLocked 找出占着 UiAutomation 的已知残留进程并杀掉,返回杀掉了什么。
// 调用方须持 uMu(它会读 uProc)。
//
// force=true 跳过冷却:只给【桥启动前】那一次用。桥启动很少发生(懒启动 + 断了才重启),
// 而"起桥之前先把槽位清干净"是最省事的时机 —— 等失败了再抢,那次命令已经错给上层了。
// 失败后的抢占必须守冷却,否则 LLM 每秒一条控件树命令会变成每秒一轮扫 /proc + kill。
func reclaimUiAutomationLocked(ack string, force bool) []string {
	if !force && !lastReclaim.IsZero() && time.Since(lastReclaim) < reclaimCooldown {
		return nil
	}
	lastReclaim = time.Now()

	// 我们自己这条桥:uProc 是 `sh -c app_process ...` 那一层,app_process 是它的子进程。
	// 两层都要排除 —— 杀了自己等于把注入和控件树一起弄断。
	selfSh := -1
	if uProc != nil && uProc.Process != nil {
		selfSh = uProc.Process.Pid
	}
	me := os.Getpid()

	var killed []string
	for _, p := range listProcs() {
		if p.pid == me || p.pid == selfSh || p.ppid == selfSh {
			continue
		}
		name := matchSquatter(p.cmdline)
		if name == "" {
			continue
		}
		if err := syscall.Kill(p.pid, syscall.SIGKILL); err != nil {
			log.Printf("[uislot] 想杀 %s(pid %d)但没杀成: %v", name, p.pid, err)
			continue
		}
		killed = append(killed, name)
		// 把命令行原样记下来:下次再出这种事,日志里能直接看出是谁占的。
		log.Printf("[uislot] 已杀掉占着 UiAutomation 的进程: %s (pid %d) %s", name, p.pid, brief(p.cmdline))
	}
	if len(killed) == 0 {
		if force {
			return nil // 起桥前的例行清理,没垃圾可清是常态,不用刷日志
		}
		// 一个都没认出来 —— 说明占槽的是名单外的东西。绝不乱杀,留证据让人来看。
		log.Printf("[uislot] UiAutomation 被占但没找到已知的残留进程(桥回: %s);"+
			"手工查:adb shell dumpsys accessibility(能正常打印 services:{} 才是槽位空着)", brief(ack))
		return nil
	}
	// 对方退出 + 系统释放注册要一点时间(binder 死亡通知)。等一小会儿再让调用方重试,
	// 否则重试还是撞在"already registered"上,白白浪费这次抢占。
	time.Sleep(300 * time.Millisecond)
	return killed
}

// listProcs 读 /proc 拿到 (pid, ppid, cmdline)。
//
// 不用 `ps` 是为了少起一个进程、也免得跟各家 ROM 的 ps 输出格式较劲(toybox/busybox 的列都不一样)。
// 读不到的条目直接跳过:非 root 身份下读别人的 cmdline 会被拒,那属正常。
func listProcs() []procEntry {
	ents, err := os.ReadDir("/proc")
	if err != nil {
		return nil
	}
	out := make([]procEntry, 0, 64)
	for _, e := range ents {
		pid, err := strconv.Atoi(e.Name())
		if err != nil {
			continue // 不是 pid 目录
		}
		raw, err := os.ReadFile("/proc/" + e.Name() + "/cmdline")
		if err != nil || len(raw) == 0 {
			continue
		}
		// cmdline 是 NUL 分隔的,末尾还有一个 NUL
		cmd := strings.TrimRight(string(raw), "\x00")
		cmd = strings.ReplaceAll(cmd, "\x00", " ")
		out = append(out, procEntry{pid: pid, ppid: ppidOf(e.Name()), cmdline: cmd})
	}
	return out
}

// ppidOf 从 /proc/<pid>/stat 取父进程号(第 4 个字段)。
//
// 【必须从右往左找】:第 2 个字段是 comm,形如 "(app_process)",而进程名里可以有空格
// 和括号 —— 直接按空格切会把字段号整个错开。标准做法是先定位【最后一个】右括号。
func ppidOf(pid string) int {
	raw, err := os.ReadFile("/proc/" + pid + "/stat")
	if err != nil {
		return -1
	}
	s := string(raw)
	i := strings.LastIndexByte(s, ')')
	if i < 0 || i+2 >= len(s) {
		return -1
	}
	f := strings.Fields(s[i+2:]) // [state, ppid, ...]
	if len(f) < 2 {
		return -1
	}
	v, err := strconv.Atoi(f[1])
	if err != nil {
		return -1
	}
	return v
}

func matchSquatter(cmdline string) string {
	for _, s := range uiSquatters {
		if strings.Contains(cmdline, s.pattern) {
			return s.name
		}
	}
	return ""
}

// brief 截断长字符串,日志里别刷屏。
func brief(s string) string {
	s = strings.TrimSpace(s)
	if len(s) > 160 {
		return s[:160] + "…"
	}
	return s
}
