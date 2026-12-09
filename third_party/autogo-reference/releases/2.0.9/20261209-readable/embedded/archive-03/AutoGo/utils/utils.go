package utils

import (
	"crypto/rand"
	"math/big"
	"strconv"
	"strings"
	"time"

	"github.com/Dasongzi1366/AutoGo/core"
)

func LogI(label string, message ...any) {
	core.UtilsLogI(label, message...)
}

func LogE(label string, message ...any) {
	core.UtilsLogE(label, message...)
}

// Shell 仅支持 Android；iOS 不执行命令并返回空字符串。
func Shell(cmd string) string {
	return core.Shell(cmd)
}

func Toast(message string, x, y, duration int) {
	core.Toast(message, x, y, duration)
}

func Alert(title, content, btn1Text, btn2Text string) int {
	return core.Alert(title, content, btn1Text, btn2Text)
}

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

// Sleep 等待指定毫秒数；Android 保留业务暂停检查，iOS 沿用普通等待。
// 正在进行的 Down/Move/Up 手势内部应使用 time.Sleep。
func Sleep(i int) {
	core.WaitIfPaused()
	time.Sleep(time.Duration(i) * time.Millisecond)
	core.WaitIfPaused()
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

// ExecBinary 后台启动二进制并返回子进程 PID，未能提交启动时返回 -1。
func ExecBinary(path string, args ...string) int {
	return core.ExecBinary(path, args...)
}
