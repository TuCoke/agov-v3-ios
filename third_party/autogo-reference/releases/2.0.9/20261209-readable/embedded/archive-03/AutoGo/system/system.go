package system

import (
	"github.com/Dasongzi1366/AutoGo/core"
	"os"
)

func GetPid(processName string) int { return core.SystemGetPid(processName) }
func GetMemoryUsage(pid int) int    { return core.SystemGetMemoryUsage(pid) }
func GetCpuUsage(pid int) float64   { return core.SystemGetCpuUsage(pid) }
func RestartSelf()                  { os.Exit(123) }

// SetBootStart 仅支持 Android；iOS 不执行。
func SetBootStart(enable bool) { core.SystemSetBootStart(enable) }
