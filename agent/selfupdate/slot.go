// Package selfupdate —— agent 自更新:A/B 双槽 + 指针切换。
//
// 为什么是双槽而不是就地换文件:内核是【一组】文件(agent.bin + 三个 so + 模型),
// ABI 必须配套。单个文件 rename 是原子的,但四个文件挨个换整体不是 ——
// 中途断网或进程被杀,设备就停在"新 bin 配旧 so"上,启动直接段错误。
// 而崩了就连不上服务端,连推回滚指令的通道都没有。
//
// 双槽把"换一组文件"降级成"改一个指针":新内容全写进备槽,校验通过才改 active,
// 这一步只写一个字节、天然原子。失败就是 active 没动,旧槽原封不动继续跑。
package selfupdate

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Root 是内核槽的根目录(可在测试里改)。
var Root = "/data/local/tmp"

const (
	slotA      = "a"
	slotB      = "b"
	activeFile = "active"
)

// Active 返回当前生效的槽名。
//
// 读不到或内容不认识时一律回退到 a,而不是报错:这个函数在启动路径上,
// 返回错误只会让调用方无所适从,而"回到 a"至少是个能跑起来的确定状态
// (壳的启动脚本用的也是同一条兜底规则,两边必须一致)。
func Active() string {
	b, err := os.ReadFile(filepath.Join(Root, activeFile))
	if err != nil {
		return slotA
	}
	s := strings.TrimSpace(string(b))
	if s == slotA || s == slotB {
		return s
	}
	return slotA
}

// Standby 返回备槽(要写入新版本的那个)。
func Standby() string {
	if Active() == slotA {
		return slotB
	}
	return slotA
}

// Dir 返回某个槽的绝对路径。
func Dir(slot string) string { return filepath.Join(Root, "slot_"+slot) }

// ActiveDir / StandbyDir 便捷方法。
func ActiveDir() string  { return Dir(Active()) }
func StandbyDir() string { return Dir(Standby()) }

// Switch 把 active 指针切到指定槽。
//
// 先写临时文件再 rename:直接覆盖写 active 的话,写到一半断电会留下一个
// 内容残缺的指针文件 —— 那正是这套设计要避免的"半新半旧"状态。
// rename 是原子的,要么指向新槽要么还指着旧槽,没有中间态。
func Switch(slot string) error {
	if slot != slotA && slot != slotB {
		return fmt.Errorf("非法槽名 %q(只能是 a/b)", slot)
	}
	tmp := filepath.Join(Root, activeFile+".tmp")
	if err := os.WriteFile(tmp, []byte(slot), 0644); err != nil {
		return fmt.Errorf("写 active 临时文件失败: %w", err)
	}
	if err := os.Rename(tmp, filepath.Join(Root, activeFile)); err != nil {
		_ = os.Remove(tmp)
		return fmt.Errorf("切换 active 失败: %w", err)
	}
	return nil
}

// CurrentVersion 返回当前生效槽里记的版本号(没有则空串)。
//
// 这个值要经心跳文件带给 APK 壳:非 root 的 app 读不了 /data/local/tmp
// (shell 私有目录),没法自己去槽里翻 version 文件 —— 只能由 agent 主动报。
func CurrentVersion() string {
	b, err := os.ReadFile(filepath.Join(ActiveDir(), "version"))
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(b))
}
