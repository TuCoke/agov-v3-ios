//go:build android

// Package system 进程与 shell(胶水:shell + /proc)。
//
// 能力总览:
//   - Shell / ShellTimeout 执行任意 shell 命令(后者带毫秒超时)。
//   - 进程:Pid 按进程名/包名取 PID。
//   - 资源:CpuUsage 整机 CPU 占用、MemKB 某进程内存(KB)。
package system

import (
	"log"
	"os"
	"os/exec"
	"path/filepath"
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
	column := -1
	for _, line := range strings.Split(out, "\n") {
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}
		if fields[0] == "PID" {
			for i, v := range fields {
				if key := strings.Trim(v, "[]%"); key == "CPU" {
					column = i
					break
				}
			}
		} else if fields[0] == strconv.Itoa(pid) && column >= 0 && column < len(fields) {
			n, _ := strconv.ParseFloat(strings.TrimSuffix(fields[column], "%"), 64)
			return n
		}
	}
	return 0
}

func GetPid(processName string) int {
	if processName == "" {
		return os.Getpid()
	}
	raw, err := exec.Command("pidof", processName).Output()
	if err == nil {
		for _, word := range strings.Fields(string(raw)) {
			if pid, e := strconv.Atoi(word); e == nil {
				return pid
			}
		}
	}
	return -1
}
func GetMemoryUsage(pid int) int {
	if pid == 0 {
		pid = os.Getpid()
	}
	if rss := MemKB(pid); rss > 0 {
		return rss
	}
	return -1
}
func GetCpuUsage(pid int) float64 {
	if pid == 0 {
		pid = os.Getpid()
	}
	return CpuUsage(pid)
}
func RestartSelf() { os.Exit(123) }

// SetBootStart toggles the boot receiver declared by the installed host.
func SetBootStart(enable bool) {
	if os.Getenv("APPPID") == "" {
		if err := setStandaloneBoot(enable); err != nil {
			log.Print("agov boot: ", err)
		}
		return
	}
	pkg := filepath.Base(filepath.Dir(os.Args[0]))
	raw, err := exec.Command("cmd", "package", "query-receivers", "--brief", "--components", "--query-flags", "512", "-a", "android.intent.action.BOOT_COMPLETED", "-p", pkg).Output()
	if err != nil {
		return
	}
	mode := "disable"
	if enable {
		mode = "enable"
	}
	for _, line := range strings.Fields(string(raw)) {
		if strings.HasPrefix(line, pkg+"/") {
			_ = exec.Command("pm", mode, line).Run()
		}
	}
}
