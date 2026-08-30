//agov:shared

// Package utils 纯 Go 小工具:等待、随机、日志、类型转换。桌面和真机行为一致。
package utils

import (
	"fmt"
	"log"
	"math/rand"
	"os"
	"strconv"
	"time"
)

// Sleep 等 ms 毫秒。
func Sleep(ms int) { time.Sleep(time.Duration(ms) * time.Millisecond) }

// SleepRange 等 [minMs, maxMs] 之间的随机毫秒(拟人间隔)。
func SleepRange(minMs, maxMs int) { Sleep(Random(minMs, maxMs)) }

// Random 取 [min, max] 闭区间随机整数。
func Random(min, max int) int {
	if max < min {
		min, max = max, min
	}
	return min + rand.Intn(max-min+1)
}

// Log 打一行日志(agov run 会实时显示)。
func Log(format string, a ...any) { log.Printf(format, a...) }

// LogI / LogE 带标签的日志。
func LogI(label, message string) { log.Printf("[%s] %s", label, message) }
func LogE(label, message string) { log.Printf("[%s] ERROR %s", label, message) }

// Exit 结束脚本。
func Exit(code int) { os.Exit(code) }

// 类型转换。
func I2s(i int) string     { return strconv.Itoa(i) }
func F2s(f float64) string { return strconv.FormatFloat(f, 'f', -1, 64) }
func B2s(b bool) string    { return strconv.FormatBool(b) }
func S2i(s string) int     { i, _ := strconv.Atoi(s); return i }
func S2f(s string) float64 { f, _ := strconv.ParseFloat(s, 64); return f }
func S2b(s string) bool    { b, _ := strconv.ParseBool(s); return b }

// Sprintf 等价 fmt.Sprintf(省一个 import)。
func Sprintf(format string, a ...any) string { return fmt.Sprintf(format, a...) }
