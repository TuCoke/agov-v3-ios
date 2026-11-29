// 交互提示（对标 AutoGo utils.Toast / Alert）。
package utils

import (
	"encoding/base64"

	"gomaton.dev/sdk/internal/bridge"
)

// Toast 设备端弹一条 Toast（走框架桥，主线程）。
func Toast(msg string) bool {
	r, ok := bridge.Exec("toast " + base64.StdEncoding.EncodeToString([]byte(msg)))
	return ok && len(r) >= 2 && r[0] == 'o' && r[1] == 'k'
}

// Alert 弹确认框：桥进程没有 Activity，退化为 Toast（APK 壳里可用 GoJni 的原生对话框）。
func Alert(title, content string) bool { return Toast(title + ": " + content) }
