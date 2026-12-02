package system

import (
	"os"

	"github.com/Dasongzi1366/AutoGo/core"
)

func GetPid(processName string) int {
	if processName == "" {
		return os.Getpid()
	}
	return core.GetPidByName(processName)
}

func GetMemoryUsage(pid int) int {
	return core.GetMemoryUsageKB(pid)
}

func GetCpuUsage(pid int) float64 {
	return core.GetCpuUsage(pid)
}

func RestartSelf() {
	os.Exit(123)
}
