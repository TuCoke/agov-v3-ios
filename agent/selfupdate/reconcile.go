package selfupdate

import (
	"os"
	"path/filepath"
	"strings"
)

// RunningSlot 返回【本进程实际运行】的那个槽,拿不准时返回 ""。
//
// 依据是可执行文件的真实路径,不是 active 指针 —— 这两者可能不一致,
// 而不一致恰恰是最危险的状态(见 Reconcile 的说明)。
func RunningSlot() string {
	exe, err := os.Executable()
	if err != nil {
		return ""
	}
	return slotOfPath(exe)
}

// slotOfPath 从可执行文件路径解出槽名(拆出来是为了能离线测)。
func slotOfPath(exe string) string {
	// 进程运行中被替换/删除过的文件,内核给的路径会带 " (deleted)" 后缀 ——
	// 而那正是最需要校正指针的时刻,不能因为多了个后缀就认不出来。
	exe = strings.TrimSuffix(exe, " (deleted)")
	switch filepath.Base(filepath.Dir(exe)) {
	case "slot_" + slotA:
		return slotA
	case "slot_" + slotB:
		return slotB
	}
	return "" // 不在任何槽里跑(比如开发时直接跑二进制)
}

// Reconcile 把 active 指针对齐到【实际正在运行的槽】,返回是否做了修正。
//
// 为什么必须有这一步:切槽和重启之间有个窗口 —— active 已经指向新槽,
// 进程却还跑在旧槽上。如果重启失败(或那一版压根不自动重启),设备就长期
// 停在这个不一致状态里。
//
// 这个状态的杀伤力在下一次更新时才显现:Standby() 是按 active 算的,
// active=b 而进程在 a,备槽就被算成 a —— 于是 Apply 一上来 RemoveAll(备槽),
// 把【正在运行的内核连同它的 so】整个删掉。真机上就这么把 agent 干挂过一次:
// 文件路径变成 "agent.bin (deleted)",进程一被杀就再也起不来。
//
// 以"实际在跑的"为准而不是以 active 为准:进程能跑起来是已经发生的事实,
// 指针只是个意图。事实优先。
func Reconcile() (bool, string) {
	run := RunningSlot()
	if run == "" || run == Active() {
		return false, run
	}
	_ = Switch(run)
	// 指针既然是错的,那条"更新在途"的记录也不可信了 —— 它记的来源槽
	// 是按错误前提写下的,留着只会在下次启动时把设备切到莫名其妙的地方。
	_ = clearPending()
	return true, run
}
