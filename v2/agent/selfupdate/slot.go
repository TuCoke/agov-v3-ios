// Package selfupdate —— agent 自更新:只换 agent.bin 一个文件(.so/模型不动)。
//
// 【为什么是"换单文件"而不是双槽】双槽是为"一次原子换一整组文件(bin+so)"设计的;
// 但我们的 .so/模型是稳定的、永不随热更走,每次热更只换 agent.bin 一个文件。
// 换单文件本身 rename 就是原子的,双槽反而多余。
//
// 【为什么能免改看护/开机脚本还活过重启】我们替换的就是【正在被运行/被看护拉起的那个
// 路径】(os.Executable(),部署里是 /data/local/tmp/autogov2/agent.bin)。Linux 允许 rename 覆盖
// 正在运行的可执行文件(旧进程续用旧 inode,文件名指向新 bin)。所以:
//   - 当前进程重启即用新 bin;
//   - 看护/开机下次拉起的还是那个路径 = 自动就是新 bin;
//   - .so 在同目录原地不动,LD_LIBRARY_PATH 仍指这里,新 bin 照样加载。
package selfupdate

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// Root 仅测试用:覆盖布局根。生产为空 —— 根一律由【正在运行的 bin】推导
// (见 LayoutRootDir)。写死任何一个目录都会和 APK 壳/面具模块的实际布局对不上:
// APK 壳是 /data/local/tmp/{active,slot_x},面具模块是扁平 /data/local/tmp。
var Root = ""

// binOverride 仅测试用:覆盖 BinPath 的返回,让测试能对着临时文件跑
// (os.Executable() 是测试二进制,不能被 rename 覆盖)。生产恒为空。
var binOverride string

// BinPath 返回要更新/重启的 agent 二进制路径 = 本进程正在运行的可执行文件。
//
// 用 os.Executable() 而不是写死:agent 可能被部署在不同位置(/data/local/tmp/autogov2、
// APK 的 files 目录…),"要热更的目标"永远是"我自己现在这个文件",跟着它最稳。
// 进程运行中被替换过的文件,内核给的路径会带 " (deleted)" 后缀,去掉它。
func BinPath() string {
	if binOverride != "" {
		return binOverride
	}
	if exe, err := os.Executable(); err == nil {
		return strings.TrimSuffix(exe, " (deleted)")
	}
	return filepath.Join(Root, "agent.bin")
}

// BinDir 返回 bin 所在目录 —— .so/模型也在这里,重启时 LD_LIBRARY_PATH 指它。
func BinDir() string { return filepath.Dir(BinPath()) }

// 各辅助文件都放在 bin 旁边(同目录),跟着 bin 走。
func stagePath() string   { return BinPath() + ".new" }     // 下载中的临时文件
func bakPath() string     { return BinPath() + ".bak" }     // 上一个"确认好用"的版本,回滚用
func pendingPath() string { return BinPath() + ".pending" } // 更新在途标记(替换后、确认前)
func versionPath() string { return BinPath() + ".ver" }     // 当前版本号

// CurrentVersion 返回当前 bin 的版本号(没有则空串)。
//
// 非 root 的 APK 壳读不了 /data/local/tmp/autogov2(shell 私有),没法自己去翻版本;
// 只能由 agent 主动经心跳/kernel_info 报出去。
func CurrentVersion() string {
	b, err := os.ReadFile(versionPath())
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(b))
}

// copyFile 复制文件(带可执行权限)。备份当前 bin 到 .bak 用。
func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0755)
	if err != nil {
		return err
	}
	n, err := io.Copy(out, io.LimitReader(in, (128<<20)+1))
	if err != nil {
		out.Close()
		return err
	}
	if n < 1 || n > 128<<20 {
		out.Close()
		return fmt.Errorf("备份内核大小无效")
	}
	if err := out.Sync(); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}
