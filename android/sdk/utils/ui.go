//go:build android

// 交互提示（对标 AutoGo utils.Toast / Alert）。
package utils

import (
	"encoding/base64"
	"fmt"

	"gomaton.dev/sdk/internal/bridge"
)

// Toast 设备端弹一条 Toast（走框架桥，主线程）。
func ToastWithStatus(msg string) bool {
	return showToast(msg, -1, -1, -1)
}

func showToast(msg string, x, y, duration int) bool {
	r, ok := bridge.Exec(fmt.Sprintf("toast.show %s %d %d %d", base64.StdEncoding.EncodeToString([]byte(msg)), x, y, duration))
	return ok && len(r) >= 2 && r[0] == 'o' && r[1] == 'k'
}

func Toast(message string, x, y, duration int) {
	showToast(message, x, y, duration)
}
