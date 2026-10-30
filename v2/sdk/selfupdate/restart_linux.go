//go:build linux

package selfupdate

import (
	"fmt"
	"os"
	"syscall"
)

// Restart 用【替换后的 agent.bin】替换本进程。
//
// 为什么用 syscall.Exec 而不是"退出等看护拉起":
//   - PID 不变,看护察觉不到,不会和它的重拉逻辑打架(两边同时拉会起两个 agent)
//   - 立刻生效,不用等心跳超时
//   - 不经过 shell,不依赖启动脚本还在不在
//
// bin 就是本进程的可执行文件路径(见 BinPath):Apply 已经把它原子替换成新版,
// 所以 exec 它就是 exec 新内核。LD_LIBRARY_PATH 指 bin 同目录 —— .so 就在那儿
// (热更不动它们);agent 启动时会 Unsetenv 掉 LD_LIBRARY_PATH(免得污染
// input/svc 拉起的 app_process),所以这里必须显式带上,不能指望继承。
//
// 注意 Exec 成功就不返回;返回了一定是失败。
func Restart() error {
	bin := BinPath()
	if _, err := os.Stat(bin); err != nil {
		return fmt.Errorf("找不到 agent.bin(%s): %w", bin, err)
	}
	env := append(os.Environ(), "LD_LIBRARY_PATH="+BinDir())
	return syscall.Exec(bin, os.Args, env)
}
