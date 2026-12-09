package system

// GetPid 获取指定进程的 PID。
//
// 参数：
//   - processName：进程名。如果为空则返回当前进程的 PID。
func GetPid(processName string) (r0 int) { return }

// GetMemoryUsage 获取指定进程的内存使用量。
//
// 参数：
//   - pid：进程的 PID。如果为 0 则获取当前进程的内存使用量。
func GetMemoryUsage(pid int) (r0 int) { return }

// GetCpuUsage 获取指定进程的 CPU 使用率。
//
// 参数：
//   - pid：进程的 PID。如果为 0 则获取当前进程的 CPU 使用率。
func GetCpuUsage(pid int) (r0 float64) { return }

// RestartSelf 重启当前脚本进程。
func RestartSelf() {}

// SetBootStart 设置脚本开机自动运行，需要 root 权限及系统支持。仅支持安卓。
//
// 参数：
//   - enable：是否启用脚本开机自动运行。
func SetBootStart(enable bool) {}
