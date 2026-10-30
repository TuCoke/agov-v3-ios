package selfupdate

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// 内核部署布局 —— 【全项目唯一的定义】。
//
// 现状是同一件事有三种路径约定,这是"改一个地方要改三处"的根源:
//
//	App 壳(Java)   /data/local/tmp/autogov2/{active, slot_a, slot_b}/agent.bin   ← 双槽 A/B
//	热更新(Go)     os.Executable() 原地替换 + .bak/.new/.pending/.ver
//	手工安装        /data/local/tmp/agent.bin                                    ← v1 老路径,已废弃
//
// 现在统一到 App 壳那套(它是设备上真正的启动者,而且 A/B 双槽换一整套 bin+so
// 只靠改 active 一个指针,天然原子)。热更新按槽写:写备槽 → 校验 → 改 active。
//
// 【为什么不在原地替换】内核是【一组】文件(bin + 三个 so),ABI 必须配套。
// 原地换四个文件整体不原子;双槽把"换一组"变成"改一个指针",失败就是 active 没变。
const (
	// LayoutRoot 内核根目录。App 壳的 D=/data/local/tmp 下就是 autogov2。
	LayoutRoot = "/data/local/tmp/autogov2"
	// ActiveFile 记当前用哪个槽("a" / "b")。
	ActiveFile = "active"
	// SlotPrefix 槽目录前缀,完整名是 slot_a / slot_b。
	SlotPrefix = "slot_"
	// BinName 槽内内核文件名(和 App 壳脚本里的 $K/agent.bin 一致)。
	BinName = "agent.bin"
	// VersionSuffix 版本号文件名后缀(紧跟 bin,槽内独立)。
	VersionSuffix = ".ver"
	// SlotUpdatePending 槽更新的在途标记,放【根目录】而不是槽内 ——
	// 两个槽都要能看到它(新内核从新槽启动,回滚也要能读到)。
	SlotUpdatePending = "update.pending"
)

// SlotOf 判断目录是不是槽目录,返回槽名("a"/"b")。
func SlotOf(dir string) (string, bool) {
	base := filepath.Base(filepath.Clean(dir))
	if !strings.HasPrefix(base, SlotPrefix) {
		return "", false
	}
	slot := strings.TrimPrefix(base, SlotPrefix)
	if slot != "a" && slot != "b" {
		return "", false
	}
	return slot, true
}

// LayoutRootDir 返回内核根目录。
//
// 【按二进制推导,不用常量】三种部署的根各不相同,写死任何一个都会错:
//
//	APK 壳(无 root/有 root)   /data/local/tmp/{active, slot_a, slot_b}   → 二进制在槽里,根是上一层
//	面具模块(Magisk)          /data/local/tmp/agent.bin(扁平)            → 根就是二进制所在目录
//	shell 手工部署             /data/local/tmp/autogov2/agent.bin         → 同上
//
// 规则与 device/android/layout 完全一致:**二进制所在目录就是落脚点**;
// 只有当这个目录本身是 slot_a/slot_b 时,根才上移一层(因为 active 在槽的上一层)。
// 这样 root 与否、哪种部署,都不需要分支判断。
//
// Root 仅用于测试覆盖(生产为空)。
func LayoutRootDir() string {
	if Root != "" {
		return Root
	}
	// 用 BinDir() 而不是 layout.Dir():前者是同一个结论(可执行文件所在目录),
	// 但能被测试用 binOverride 驱动,否则这段布局推导就没法在开发机上验证。
	dir := BinDir()
	if _, ok := SlotOf(dir); ok {
		return filepath.Dir(dir)
	}
	return dir
}

// SlotDir 返回某个槽的目录。
func SlotDir(slot string) string { return filepath.Join(LayoutRootDir(), SlotPrefix+slot) }

// OtherSlot 返回另一个槽。
func OtherSlot(slot string) string {
	if slot == "a" {
		return "b"
	}
	return "a"
}

// ReadActive 读当前槽;缺失或损坏按 "a" 处理(与 App 壳脚本的兜底一致)。
func ReadActive() string {
	b, err := os.ReadFile(filepath.Join(LayoutRootDir(), ActiveFile))
	if err != nil {
		return "a"
	}
	slot := strings.TrimSpace(string(b))
	if slot != "a" && slot != "b" {
		return "a"
	}
	return slot
}

// WriteActive 切换当前槽。只写几个字节 + fsync,这一步是原子的。
func WriteActive(slot string) error {
	if slot != "a" && slot != "b" {
		return fmt.Errorf("槽名无效: %s", slot)
	}
	path := filepath.Join(LayoutRootDir(), ActiveFile)
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, []byte(slot), 0644); err != nil {
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		return err
	}
	return syncUpdateDirectory(path)
}

// InSlotLayout 报告"当前运行的内核是否在双槽布局里",并返回当前槽。
//
// 不在布局里(比如手工装到 /data/local/tmp/agent.bin、或开发机直接跑)
// 就退回原来的"原地替换 + .bak"路径,保证老部署不被这个改动打断。
func InSlotLayout() (string, bool) {
	slot, ok := SlotOf(BinDir())
	if !ok {
		return "", false
	}
	// 根目录要对得上,避免把别的 slot_xx 目录误认成我们的槽。
	if filepath.Clean(filepath.Dir(BinDir())) != filepath.Clean(LayoutRootDir()) {
		return "", false
	}
	return slot, true
}

// slotPendingPath 槽更新的在途标记(根目录下)。
func slotPendingPath() string { return filepath.Join(LayoutRootDir(), SlotUpdatePending) }
