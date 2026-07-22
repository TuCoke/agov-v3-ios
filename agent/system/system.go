// Package system 进程/系统信息(对标 AutoGo system 包的一部分)。
// 只做 shell 可靠拿到的:进程 PID、进程内存。CPU 占用(top 解析)波动大、RestartSelf/SetBootStart
// 属基础设施(壳/Magisk 管),暂不在此。
package system

import (
	"strconv"
	"strings"

	"autogov1/agent/shell"
)

// Pid 按进程名/包名取 PID(取第一个);没有返回 0。
func Pid(name string) int {
	s, _ := shell.Out("pidof " + name + " 2>/dev/null")
	for _, f := range strings.Fields(s) {
		if v, err := strconv.Atoi(f); err == nil {
			return v
		}
	}
	return 0
}

// MemKB 进程占用物理内存 KB(/proc/<pid>/status 的 VmRSS);取不到返回 0。
func MemKB(pid int) int {
	if pid <= 0 {
		return 0
	}
	s, _ := shell.Out("cat /proc/" + strconv.Itoa(pid) + "/status 2>/dev/null")
	for _, line := range strings.Split(s, "\n") {
		if strings.HasPrefix(line, "VmRSS:") {
			f := strings.Fields(line)
			if len(f) >= 2 {
				v, _ := strconv.Atoi(f[1])
				return v
			}
		}
	}
	return 0
}

// ProcInfo 汇总某进程的 pid + 内存(按包名/进程名)。
func ProcInfo(name string) map[string]any {
	pid := Pid(name)
	return map[string]any{"name": name, "pid": pid, "memKB": MemKB(pid), "running": pid > 0}
}
