//go:build ios

package system

import (
	"os"

	"gomaton.dev/sdk/core"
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

// SetBootStart is Android-only in the unified SDK.
func SetBootStart(enable bool) {}
