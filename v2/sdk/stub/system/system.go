// Package system 进程/系统信息(对标 AutoGo system 包的一部分)。
// 只做 shell 可靠拿到的:进程 PID、进程内存。CPU 占用(top 解析)波动大、RestartSelf/SetBootStart
// 属基础设施(壳/Magisk 管),暂不在此。
package system

// Pid 按进程名/包名取 PID(取第一个);没有返回 0。
func Pid(name string) int { var r0 int; return r0 }

// CpuUsage 进程 CPU 占用百分比(对标 AutoGo system.GetCpuUsage:top -b -n 1 解析第 9 列)。
// 注:top 列布局随 toybox 版本有差异,第 9 列(%CPU)在部分 ROM 可能偏移;取不到返回 0。
func CpuUsage(pid int) float64 { var r0 float64; return r0 }

// RestartSelf 重启 agent(对标 AutoGo system.RestartSelf:直接退出,由外层重新拉起)。
// 我们的 run.bat / APK 看护 / Magisk 都会在 agent 退出后重拉,故 os.Exit 即可。
func RestartSelf() {}

// MemKB 进程占用物理内存 KB(/proc/<pid>/status 的 VmRSS);取不到返回 0。
func MemKB(pid int) int { var r0 int; return r0 }

// ProcInfo 汇总某进程的 pid + 内存(按包名/进程名)。
func ProcInfo(name string) map[string]any { var r0 map[string]any; return r0 }
