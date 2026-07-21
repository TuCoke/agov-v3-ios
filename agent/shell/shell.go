// Package shell 统一执行设备端 shell 命令。
// 注意:/system/bin 下的 input/svc/wm/am/pm 其实是 shell 脚本,Go 直接 exec 会
// 报 "exec format error",必须走 sh -c。二进制(screencap/screenrecord)两种都行。
package shell

import (
	"os/exec"
	"strings"
)

// Out 执行命令并返回标准输出(文本)。
func Out(cmdline string) (string, error) {
	b, err := exec.Command("sh", "-c", cmdline).Output()
	return string(b), err
}

// Run 执行命令,忽略输出,只关心是否出错。
func Run(cmdline string) error {
	return exec.Command("sh", "-c", cmdline).Run()
}

// OutFields 执行命令并按行去空白返回。
func OutFields(cmdline string) []string {
	s, _ := Out(cmdline)
	var out []string
	for _, line := range strings.Split(s, "\n") {
		out = append(out, strings.TrimSpace(line))
	}
	return out
}
