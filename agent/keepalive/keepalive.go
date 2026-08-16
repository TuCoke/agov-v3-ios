// Package keepalive 保活:让 agent 息屏也在线。
//   - CPU 唤醒锁:root 直接写内核节点 /sys/power/wake_lock;非 root 由 APK 前台服务顶上。
//   - 压制 Doze:dumpsys deviceidle disable,防深度休眠掐网络。
//   - 屏幕常亮:熄屏后注入的点击会落在"睡屏"上不生效。
//
// 代价:CPU 常醒 → 更费电发热,所以由命令/开关控制,不默认常开。
package keepalive

import (
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"autogov1/agent/shell"
)

const lockName = "autogov"

// guardInterval 复查间隔。
//
// 必须明显小于系统进入 Doze 的时间:真机(小米14/A14)实测【锁屏约 8 分钟】掉线,
// 所以取 2 分钟,留足余量。一次性的 disable 是不够的 —— 系统会把它复原,
// 而复原之后没有任何人再管,表现就是"锁一会儿就找不到设备了"。
const guardInterval = 2 * time.Minute

var (
	guardMu   sync.Mutex
	guardStop chan struct{}
)

// Active 保活【此刻】开着吗。
//
// 【为什么需要它】Off() 不是幂等的无害操作 —— 它会把 screen_off_timeout 写回 60000、
// 把 stayon 关掉。保活【本来就没开】的时候调它,等于擅自改了用户手机的息屏设置。
// 所以收尾前要先问一句。用 guardStop 判断:它和 On/Off 是同生共死的。
func Active() bool {
	guardMu.Lock()
	defer guardMu.Unlock()
	return guardStop != nil
}

// stateFile 记"用户要不要保活"。和停机闸、心跳文件放同一个目录。
//
// 【为什么要落盘】保活的开关状态原来只活在【进程内存】和【启动参数】里,
// 于是有两个丢法:
//
//  1. 停止内核 → 恢复。恢复是守护【按装机时定死的命令行】重新拉起 agent,
//     它不知道你后来在控制台点过"开保活" —— 用户的体感是"我明明开着,
//     停一下再开就没了"。
//  2. agent 被 LMK 杀掉后守护重拉,同理丢失。
//
// 落到文件之后,"要不要保活"变成设备上的一个持久事实,谁把 agent 拉起来都认它。
const stateFile = "/sdcard/Android/data/com.autoagent/files/agent.keepalive"

// Wanted 用户要不要保活(持久状态,和"此刻开没开"是两回事)。
func Wanted() bool {
	_, err := os.Stat(stateFile)
	return err == nil
}

// SetWanted 记下"要不要保活"。
//
// 【只有用户显式开关时才调】。落闸退出前的那次 Off() 【不能】调它 ——
// 那是临时收尾(把屏幕还给用户),不是"用户不想要保活了"。
// 调了的话取消勾选之后保活就再也回不来,而这正是用户明确要的行为。
func SetWanted(on bool) {
	if on {
		if err := os.MkdirAll(filepath.Dir(stateFile), 0o755); err != nil {
			log.Printf("[keepalive] 记录保活状态失败(目录建不了): %v", err)
			return
		}
		f, err := os.Create(stateFile)
		if err != nil {
			log.Printf("[keepalive] 记录保活状态失败: %v", err)
			return
		}
		_ = f.Close()
		return
	}
	if err := os.Remove(stateFile); err != nil && !os.IsNotExist(err) {
		log.Printf("[keepalive] 清除保活状态失败: %v", err)
	}
}

// On 开启保活:拿唤醒锁 + 压制 doze + 屏幕常亮,并启动看守定期复查。
func On() {
	// /sys/power/wake_lock 是内核节点,只有 root 写得进去。无 root 时这条走不通,
	// 但 CPU 保活由 APK 壳的前台服务持 PARTIAL_WAKE_LOCK 顶上,
	// 所以这里失败不是故障,别再打成刺眼的"失败"——否则每次启动都像出了错。
	if err := os.WriteFile("/sys/power/wake_lock", []byte(lockName), 0644); err != nil {
		log.Printf("[keepalive] 内核唤醒锁不可用(非 root),CPU 保活由 APK 前台服务接管")
	} else {
		log.Printf("[keepalive] 唤醒锁已获取(息屏 CPU 不睡)")
	}

	suppressDoze("启动")

	// 屏幕常亮:唤醒锁只保 CPU,屏幕照样会到点熄灭;熄屏后注入的点击落在"睡屏"上不生效
	//(现象:控制台能连、画面不动、点了没反应,去设备上真点一下才恢复)。
	// 注意它挡不住用户【手动按电源键】锁屏 —— 那之后就全靠上面的 Doze 压制了。
	_ = shell.Run("settings put system screen_off_timeout 2147483647")
	_ = shell.Run("svc power stayon true")
	_ = shell.Run("input keyevent 224") // WAKEUP
	log.Printf("[keepalive] 屏幕已设常亮(永不熄;手动锁屏仍会熄)")

	startGuard()
}

// Off 关闭保活:停看守 + 释放唤醒锁 + 恢复 doze。
func Off() {
	stopGuard()
	if err := os.WriteFile("/sys/power/wake_unlock", []byte(lockName), 0644); err != nil {
		log.Printf("[keepalive] 内核唤醒锁本就未持有(非 root),跳过释放")
	} else {
		log.Printf("[keepalive] 唤醒锁已释放")
	}
	_ = shell.Run("dumpsys deviceidle enable")
	log.Printf("[keepalive] 已恢复 doze")
	_ = shell.Run("svc power stayon false")
	_ = shell.Run("settings put system screen_off_timeout 60000")
	log.Printf("[keepalive] 屏幕恢复自动熄屏")
}

// startGuard 起看守:定期复查 Doze 状态,发现被系统复原就再压一次。
func startGuard() {
	guardMu.Lock()
	defer guardMu.Unlock()
	if guardStop != nil {
		return // 已在跑
	}
	stop := make(chan struct{})
	guardStop = stop
	go func() {
		t := time.NewTicker(guardInterval)
		defer t.Stop()
		for {
			select {
			case <-stop:
				return
			case <-t.C:
				if st := dozeState(); st != "" && !strings.EqualFold(st, "ACTIVE") {
					// 已经滑进 Doze(或正在滑):压回去。网络这时可能已经断了,
					// 但压制成功后重连循环会自己接上。
					log.Printf("[keepalive] Doze 状态为 %s,重新压制", st)
					suppressDoze("看守")
				}
			}
		}
	}()
}

func stopGuard() {
	guardMu.Lock()
	defer guardMu.Unlock()
	if guardStop != nil {
		close(guardStop)
		guardStop = nil
	}
}

// suppressDoze 关掉 Doze,并【核对】结果。
//
// 原来是 `_ = shell.Run(...)` 后无条件打印"已关 doze" —— 命令成功与否根本没看,
// 于是日志里那行漂亮话在真机上根本不能作为证据(实测锁屏 8 分钟照样掉线)。
// 现在把命令输出和事后状态都记下来,压不住时能一眼看出是哪一步没成。
func suppressDoze(reason string) {
	out, err := shell.Out("dumpsys deviceidle disable 2>&1")
	out = strings.TrimSpace(out)
	if err != nil {
		log.Printf("[keepalive] 关 doze 失败(%s): %v %s", reason, err, out)
		return
	}
	st := dozeState()
	if st == "" {
		log.Printf("[keepalive] 已关 doze(%s):%s(状态读不到)", reason, out)
		return
	}
	log.Printf("[keepalive] 已关 doze(%s):%s;当前状态 %s", reason, out, st)
}

// dozeState 读 deviceidle 的深度休眠状态。ACTIVE = 没在 Doze;读不到返回空串。
func dozeState() string {
	out, err := shell.Out("dumpsys deviceidle get deep 2>&1")
	if err != nil {
		return ""
	}
	return strings.TrimSpace(out)
}
