//go:build linux

package selfupdate

import (
	"fmt"
	"os"
	"path/filepath"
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
	libDir := BinDir()
	// 【双槽布局:按 active 起,而不是"起我自己"】
	// 回滚时 active 已经切回旧槽,这时若还 exec 本进程的路径,就把刚判定失败的新内核
	// 又拉起来了 —— 回滚等于没做。所以槽模式下目标路径一律从 active 推出来。
	if _, ok := InSlotLayout(); ok {
		slot := ReadActive()
		dir := SlotDir(slot)
		bin = filepath.Join(dir, BinName)
		libDir = dir
	}
	if _, err := os.Stat(bin); err != nil {
		return fmt.Errorf("找不到 agent.bin(%s): %w", bin, err)
	}
	env := append(os.Environ(), "LD_LIBRARY_PATH="+libDir)
	return syscall.Exec(bin, os.Args, env)
}
