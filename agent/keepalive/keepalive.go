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
	if err := os.WriteFile("/sys/power/wake_lock", []byte(lockName), 0644); err != nil {
		log.Printf("[keepalive] 拿唤醒锁失败(可能非 root 或无该节点): %v", err)
	} else {
		log.Printf("[keepalive] 唤醒锁已获取(息屏 CPU 不睡)")
	}
	_ = shell.Run("dumpsys deviceidle disable")
	log.Printf("[keepalive] 已关 doze")
}

// Off 关闭保活:释放唤醒锁 + 恢复 doze。
func Off() {
	if err := os.WriteFile("/sys/power/wake_unlock", []byte(lockName), 0644); err != nil {
		log.Printf("[keepalive] 释放唤醒锁失败: %v", err)
	} else {
		log.Printf("[keepalive] 唤醒锁已释放")
	}
	_ = shell.Run("dumpsys deviceidle enable")
	log.Printf("[keepalive] 已恢复 doze")
}
