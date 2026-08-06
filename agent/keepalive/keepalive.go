// Package keepalive 保活:让 agent 息屏也在线(需 root)。
//   - CPU 唤醒锁:root 直接写内核节点 /sys/power/wake_lock,息屏 CPU 不睡、WS 不断。
//   - 关 Doze:dumpsys deviceidle disable,防深度休眠掐网络。
// 代价:CPU 常醒 → 更费电发热,所以由命令/开关控制,不默认常开。
package keepalive

import (
	"log"
	"os"

	"autogov1/agent/shell"
)

const lockName = "autogov"

// On 开启保活:拿唤醒锁 + 关 doze。
func On() {
	// /sys/power/wake_lock 是内核节点,只有 root 写得进去。无 root 时这条走不通,
	// 但 CPU 保活由 APK 壳的前台服务持 PARTIAL_WAKE_LOCK 顶上(效果等价:CPU 不休眠是全局的),
	// 所以这里失败不是故障,别再打成刺眼的"失败"——否则每次启动都像出了错。
	if err := os.WriteFile("/sys/power/wake_lock", []byte(lockName), 0644); err != nil {
		log.Printf("[keepalive] 内核唤醒锁不可用(非 root),CPU 保活由 APK 前台服务接管")
	} else {
		log.Printf("[keepalive] 唤醒锁已获取(息屏 CPU 不睡)")
	}
	_ = shell.Run("dumpsys deviceidle disable")
	log.Printf("[keepalive] 已关 doze")
	// 屏幕常亮:唤醒锁只保 CPU,屏幕照样会到点熄灭;熄屏后注入的点击落在"睡屏"上不生效
	//(现象:控制台能连、画面不动、点了没反应,去设备上真点一下才恢复)。所以把屏幕设永不灭 + 常亮 + 立刻唤醒。
	_ = shell.Run("settings put system screen_off_timeout 2147483647")
	_ = shell.Run("svc power stayon true")
	_ = shell.Run("input keyevent 224") // WAKEUP
	log.Printf("[keepalive] 屏幕已设常亮(永不熄)")
}

// Off 关闭保活:释放唤醒锁 + 恢复 doze。
func Off() {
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
