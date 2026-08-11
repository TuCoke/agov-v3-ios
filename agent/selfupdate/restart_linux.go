//go:build linux

package selfupdate

import (
	"fmt"
	"os"
	"path/filepath"
	"syscall"
)

// Restart 用【当前 active 槽】里的 agent.bin 替换本进程。
//
// 为什么用 syscall.Exec 而不是"退出等看护拉起":
//   - PID 不变,看护察觉不到,不会和它的重拉逻辑打架(两边同时拉会起两个 agent)
//   - 立刻生效,不用等心跳超时(壳判活是 20s 一档,退出重拉最慢要等这么久)
//   - 不经过 shell,不依赖启动脚本还在不在
//
// LD_LIBRARY_PATH 必须显式指到新槽:agent 启动时会 Unsetenv 它(免得污染
// input/svc 拉起的 app_process),所以这里不能指望继承——不设的话新 bin
// 找不到 libopencv/libyolo,起来就是找不到符号。
//
// 注意 Exec 成功就不会返回;返回了一定是失败。
func Restart() error {
	dir := ActiveDir()
	bin := filepath.Join(dir, "agent.bin")
	if _, err := os.Stat(bin); err != nil {
		return fmt.Errorf("目标槽里没有 agent.bin(%s): %w", bin, err)
	}
	env := append(os.Environ(), "LD_LIBRARY_PATH="+dir)
	return syscall.Exec(bin, os.Args, env)
}
