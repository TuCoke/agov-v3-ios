//go:build ios

package core

import "log"

// LogI 与 iOS 已有 LogE 使用相同日志出口。
func LogI(label, message string) { log.Printf("[%s] %s", label, message) }

// UtilsLogI 和 UtilsLogE 是 Android Logcat 接口；iOS 不输出或格式化消息。
func UtilsLogI(label string, message ...any) {}
func UtilsLogE(label string, message ...any) {}

// Shell 是 Android 专用接口；iOS 不执行命令。
func Shell(cmd string) string { return "" }

// InputAlert 与安卓一致：btn1 取消、btn2 确认。
func InputAlert(title, content, placeholder, defaultText, btn1, btn2 string) (string, bool) {
	if btn1 == "" && btn2 == "" {
		btn2 = "确定"
	}
	if btn2 == "" {
		inputAlertIOS(title, content, placeholder, defaultText, btn1, "")
		return "", false
	}
	return inputAlertIOS(title, content, placeholder, defaultText, btn2, btn1)
}
