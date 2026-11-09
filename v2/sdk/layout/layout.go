// Package layout 定义 agent 运行时文件放在哪儿 —— 【全项目唯一规则】。
//
// 规则只有一条:**正在运行的那个 agent.bin 所在目录 = 布局根**,所有运行时文件
// (utils.dex、lib*.so、模型、A/B 槽、版本号 .ver)都在这个目录里或其子目录里。
//
// 【为什么不用"判断 root / 试写探测"】
// 之前几处代码按"当前是不是 root""这个目录能不能写"去选路径,结果是:
//   - 同一台设备 root 状态一变(装了 magisk / 关掉 root),路径就跟着变;
//   - 试写探测还会因为一时权限抖动(如 SELinux 上下文、目录属主)选错分支;
//   - 表现是"上次好使,这次桥起不来/模型找不到",而且日志里看不出选了哪条路。
//
// 真正的约束不是 root,而是【谁在跑这个进程】:
//   - APK 壳(无 root):它在自己的目录里铺内核,agent 就跑在那儿 → 文件也放那儿;
//   - shell/root 部署:装到 /data/local/tmp/autogov2,agent 跑在那儿 → 文件放那儿。
//
// 两种情况下"文件跟二进制同目录"都成立,所以不需要分支 —— 启动器把内核放哪儿,
// 运行时就以哪儿为根,天然一致。
package layout

import (
	"os"
	"path/filepath"
	"strings"
)

// FallbackDir 只在拿不到自身可执行文件路径时使用(理论上不会发生)。
const FallbackDir = "/data/local/tmp/autogov2"

// Dir 返回布局根:正在运行的 agent.bin 所在目录。
//
// 用 os.Executable() 而不是写死路径:热更新会原地/切槽替换这个文件,
// 但"目录"始终是这个进程所在的那个,跟着它永远不会错位。
func Dir() string {
	exe, err := os.Executable()
	if err != nil {
		return FallbackDir
	}
	// 运行中被替换过的文件,内核给的路径会带 " (deleted)" 后缀。
	dir := filepath.Dir(strings.TrimSuffix(exe, " (deleted)"))
	if dir == "" || dir == "." || dir == string(filepath.Separator) {
		return FallbackDir
	}
	return dir
}

// File 返回布局根下某个文件的完整路径。
func File(name string) string { return filepath.Join(Dir(), name) }

// SlotDir 返回某个槽的目录(a/b);槽是布局根下的子目录。
func SlotDir(slot string) string { return filepath.Join(Dir(), "slot_"+slot) }

// SlotOf 判断目录名是不是槽目录(slot_a / slot_b),返回槽名。
// 槽是"双槽部署"(APK 壳)的概念:内核装在 root/slot_a 或 root/slot_b,active 记当前用哪个。
func SlotOf(dir string) (string, bool) {
	base := filepath.Base(filepath.Clean(dir))
	if !strings.HasPrefix(base, "slot_") {
		return "", false
	}
	slot := strings.TrimPrefix(base, "slot_")
	if slot != "a" && slot != "b" {
		return "", false
	}
	return slot, true
}

// SlotDirAt 返回某个根下指定槽的目录。
func SlotDirAt(root, slot string) string { return filepath.Join(root, "slot_"+slot) }
