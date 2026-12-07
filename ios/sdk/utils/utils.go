//go:build ios

package utils

import (
	"crypto/rand"
	"math/big"
	"strconv"
	"strings"
	"time"

	"gomaton.dev/sdk/core"
)

func Toast(message string, x, y, duration int) {
	core.Toast(message, x, y, duration)
}

// Alert 弹出系统级对话框，阻塞直到用户点击。
// 返回 0 表示点击了 btn1，返回 1 表示点击了 btn2。
// btn2Text 为空则只显示一个按钮。
func Alert(title, content, btn1Text, btn2Text string) int {
	return core.Alert(title, content, btn1Text, btn2Text)
}

// InputAlert 弹出带输入框的系统级对话框，阻塞等待用户输入。
// 点击确认按钮返回 (输入内容, true)，点击取消返回 ("", false)。
// placeholder 为输入框占位提示文字，defaultText 为输入框默认文本，btn2Text 为空则只显示一个按钮。
func InputAlert(title, content, placeholder, defaultText, btn1Text, btn2Text string) (string, bool) {
	return core.InputAlert(title, content, placeholder, defaultText, btn1Text, btn2Text)
}

func Random(min, max int) int {
	if min > max {
		min, max = max, min // 确保 min <= max
	}

	delta := max - min + 1 // 计算范围（包含 max）
	if delta <= 0 {
		return min // 当 min == max 时直接返回
	}

	// 生成 0 到 delta-1 的随机数
	nBig, err := rand.Int(rand.Reader, big.NewInt(int64(delta)))
	if err != nil {
		panic(err) // 处理错误（例如系统随机源不可用）
	}

	return min + int(nBig.Int64()) // 转换为 min ~ max 的范围
}

func Sleep(i int) {
	time.Sleep(time.Duration(i) * time.Millisecond)
}

// ExecBinary 以 root 权限启动一个二进制文件，返回子进程 PID，失败返回 -1。
func ExecBinary(path string, args ...string) int {
	return core.ExecBinary(path, args...)
}

func I2s(i int) string {
	return strconv.Itoa(i)
}

func S2i(s string) int {
	i, _ := strconv.Atoi(strings.TrimSpace(s))
	return i
}

// F2s 将浮点数转换为字符串。
func F2s(f float64) string {
	return strconv.FormatFloat(f, 'f', -1, 64)
}

// S2f 将字符串转换为浮点数。如果转换失败返回0.0。
func S2f(s string) float64 {
	f, _ := strconv.ParseFloat(strings.TrimSpace(s), 64)
	return f
}

// B2s 将布尔值转换为字符串 ("true" 或 "false")。
func B2s(b bool) string {
	if b {
		return "true"
	}
	return "false"
}

// S2b 将字符串转换为布尔值。如果无法转换则返回 false。
func S2b(s string) bool {
	b, _ := strconv.ParseBool(strings.TrimSpace(s))
	return b
}

// Android-only calls retain the iOS behavior of the unified SDK.
func LogI(label string, message ...any) {}
func LogE(label string, message ...any) {}
func Shell(cmd string) string           { return "" }
