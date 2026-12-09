//go:build ios

package core

import (
	"os"
)

func SystemGetPid(processName string) int {
	if processName == "" {
		return os.Getpid()
	}
	return GetPidByName(processName)
}

func SystemGetMemoryUsage(pid int) int {
	return GetMemoryUsageKB(pid)
}

func SystemGetCpuUsage(pid int) float64 {
	return GetCpuUsage(pid)
}

// SystemSetBootStart 仅支持 Android；iOS 保留接口但不执行。
func SystemSetBootStart(enable bool) {}
