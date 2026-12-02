//go:build android

//agov:shared

// Package utils 纯 Go 小工具:等待、随机、日志、类型转换。桌面和真机行为一致。
package utils

import (
	"fmt"
	"log"
	"math/rand"
	"os"
	"runtime"
	"runtime/debug"
	"strconv"
	"strings"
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
func Log(format string, a ...any) { sourceLog(log.Default(), fmt.Sprintf(format, a...)) }

// LogI 打一行带标签的信息日志:[label] message。
func LogI(label string, message ...any) {
	sourceLog(log.Default(), fmt.Sprintf("[%s] %s", label, fmt.Sprint(message...)))
}

// LogE 打一行带标签的错误日志:[label] ERROR message。
func LogE(label string, message ...any) {
	sourceLog(log.Default(), fmt.Sprintf("[%s] ERROR %s", label, fmt.Sprint(message...)))
}

// Printf prints to standard output with a clickable source location in the IDE.
func Printf(format string, a ...any) { sourceLog(stdoutLog, fmt.Sprintf(format, a...)) }

// Println prints to standard output with a clickable source location in the IDE.
func Println(a ...any) { sourceLog(stdoutLog, fmt.Sprintln(a...)) }

var stdoutLog = log.New(os.Stdout, "", log.LstdFlags)

var projectModule = func() string {
	if info, ok := debug.ReadBuildInfo(); ok {
		return info.Main.Path
	}
	return ""
}()

func sourceLog(logger *log.Logger, message string) {
	if _, file, line, ok := runtime.Caller(2); ok {
		file = strings.ReplaceAll(file, "\\", "/")
		if projectModule != "" {
			file = strings.TrimPrefix(file, projectModule+"/")
		}
		prefix := fmt.Sprintf("[AGOV %s:%d] ", file, line)
		message = prefix + strings.ReplaceAll(strings.TrimSuffix(message, "\n"), "\n", "\n"+prefix)
	}
	_ = logger.Output(3, message)
}

// Exit 结束脚本。
func Exit(code int) { os.Exit(code) }

// I2s int 转字符串。
func I2s(i int) string { return strconv.Itoa(i) }

// F2s float64 转字符串(不带多余尾零)。
func F2s(f float64) string { return strconv.FormatFloat(f, 'f', -1, 64) }

// B2s bool 转字符串("true"/"false")。
func B2s(b bool) string { return strconv.FormatBool(b) }

// S2i 字符串转 int;无法解析返回 0。
func S2i(s string) int { i, _ := strconv.Atoi(s); return i }

// S2f 字符串转 float64;无法解析返回 0。
func S2f(s string) float64 { f, _ := strconv.ParseFloat(s, 64); return f }

// S2b 字符串转 bool;无法解析返回 false。
func S2b(s string) bool { b, _ := strconv.ParseBool(s); return b }

// Sprintf 等价 fmt.Sprintf(省一个 import)。
func Sprintf(format string, a ...any) string { return fmt.Sprintf(format, a...) }
