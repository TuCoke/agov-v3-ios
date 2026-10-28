// Package testsystem 测试 system 包(shell / 进程 / 资源)。
package testsystem

import (
	"gomaton.dev/sdk/system"
	"testdemoSDK/demo/tk"
)

func Run() {
	tk.Sec("system —— shell / 进程 / 资源")

	tk.V("Shell(\"echo hi\")", system.Shell("echo hi"))
	out, err := system.ShellTimeout("getprop ro.product.model", 3000)
	tk.V("ShellTimeout(getprop)", tk3(out, err))

	pid := system.Pid("system_server")
	tk.V("Pid(system_server)", pid)
	if pid > 0 {
		tk.V("CpuUsage(system_server)", system.CpuUsage(pid))
		tk.V("MemKB(system_server)", system.MemKB(pid))
	} else {
		tk.N("system_server 没取到 PID,跳过 CpuUsage/MemKB")
	}
}

func tk3(s string, err error) string {
	if err != nil {
		return "ERR " + err.Error()
	}
	return s
}
