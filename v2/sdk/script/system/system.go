// Package system 进程与 shell(胶水:shell + /proc)。
//
// 能力总览:
//   - Shell / ShellTimeout 执行任意 shell 命令(后者带毫秒超时)。
//   - 进程:Pid 按进程名/包名取 PID。
//   - 资源:CpuUsage 整机 CPU 占用、MemKB 某进程内存(KB)。
package system

import (
	"os"
	"strconv"
	"strings"
	"time"

	"gomaton.dev/sdk/internal/dev"
)

// Shell 执行一条 shell 命令(sh -c),返回合并输出。
func Shell(cmd string) string {
	out, err := dev.Shell(cmd)
	if err != nil && out == "" {
		return err.Error()
	}
	return out
}

// ShellTimeout 带超时(毫秒)的 shell。
func ShellTimeout(cmd string, timeoutMs int) (string, error) {
	return dev.ShellTimeout(cmd, time.Duration(timeoutMs)*time.Millisecond)
}

// Pid 按进程名/包名取 PID(第一个);没有返回 0。
func Pid(name string) int {
	out, _ := dev.Shell("pidof " + name)
	for _, f := range strings.Fields(out) {
		if n, err := strconv.Atoi(f); err == nil {
			return n
		}
	}
	return 0
}

// MemKB 进程物理内存 KB(/proc/<pid>/status VmRSS)。
func MemKB(pid int) int {
	b, err := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/status")
	if err != nil {
		return 0
	}
	for _, ln := range strings.Split(string(b), "\n") {
		if strings.HasPrefix(ln, "VmRSS:") {
			for _, f := range strings.Fields(ln) {
				if n, err := strconv.Atoi(f); err == nil {
					return n
				}
			}
		}
	}
	return 0
}

// CpuUsage 进程 CPU 占用百分比(top 单次采样,解析随 ROM 有差异)。
func CpuUsage(pid int) float64 {
	out, _ := dev.Shell("top -b -n 1 -p " + strconv.Itoa(pid) + " 2>/dev/null")
	lines := strings.Split(out, "\n")
	for _, ln := range lines {
		f := strings.Fields(ln)
		if len(f) > 0 && f[0] == strconv.Itoa(pid) {
			for _, tok := range f {
				if v, err := strconv.ParseFloat(strings.TrimSuffix(tok, "%"), 64); err == nil && v <= 100 && strings.Contains(tok, ".") {
					return v
				}
			}
		}
	}
	return 0
}
