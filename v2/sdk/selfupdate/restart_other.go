//go:build !linux

package selfupdate

import "fmt"

// Restart 在非 Linux 上没有对应实现(开发机是 Windows,只跑单元测试)。
// 真正运行的目标是 Android —— GOOS=android 满足 linux 约束,走 restart_linux.go。
func Restart() error {
	return fmt.Errorf("当前平台不支持自重启(仅 Android/Linux)")
}
