//go:build android

package core

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/Dasongzi1366/AutoGo/apkctl"
)

// UtilsLogI 和 UtilsLogE 将公共日志接口写入 Android Logcat。
func UtilsLogI(label string, message ...any) { LogI(label, fmt.Sprint(message...)) }
func UtilsLogE(label string, message ...any) { LogE(label, fmt.Sprint(message...)) }

// InputAlert 保留 Android 原有的 APK 外壳输入框链路。
func InputAlert(title, content, placeholder, defaultText, btn1Text, btn2Text string) (string, bool) {
	if os.Getenv("APPPID") == "" {
		return "", false
	}
	return apkctl.InputAlert(title, content, placeholder, defaultText, btn1Text, btn2Text)
}

// ExecBinary 通过既有 Shell 后台启动二进制，返回子进程 PID，不隐式调用 su。
// 标准输入输出重定向，避免子进程持有 Shell 的管道导致调用无法返回。
func ExecBinary(path string, args ...string) int {
	if strings.TrimSpace(path) == "" || strings.IndexByte(path, 0) >= 0 {
		return -1
	}
	absolute, err := filepath.Abs(path)
	if err != nil {
		return -1
	}
	quotedPath := execBinaryShellQuote(absolute)
	command := make([]string, 0, len(args)+1)
	command = append(command, quotedPath)
	for _, arg := range args {
		if strings.IndexByte(arg, 0) >= 0 {
			return -1
		}
		command = append(command, execBinaryShellQuote(arg))
	}
	output := Shell(fmt.Sprintf(execBinaryShellTemplate, quotedPath, quotedPath, strings.Join(command, " ")))
	for _, line := range strings.Split(output, "\n") {
		value, ok := strings.CutPrefix(strings.TrimSpace(line), "__autogo_exec_pid__=")
		if !ok {
			continue
		}
		pid, err := strconv.Atoi(value)
		if err == nil && pid > 0 {
			return pid
		}
		return -1
	}
	return -1
}

func execBinaryShellQuote(value string) string {
	return "'" + strings.ReplaceAll(value, "'", "'\\''") + "'"
}

// $! 是后台子进程的 PID，不是等待程序结束后的退出码。
// 路径与每个参数均单独转义，不能将参数当作 Shell 表达式拼接。
const execBinaryShellTemplate = `if [ -f %s ] && [ -x %s ]; then
%s </dev/null >/dev/null 2>&1 &
printf '__autogo_exec_pid__=%%s\n' "$!"
else
printf '__autogo_exec_pid__=-1\n'
fi`
