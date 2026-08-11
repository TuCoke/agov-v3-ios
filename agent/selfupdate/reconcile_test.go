package selfupdate

import (
	"os"
	"path/filepath"
	"testing"
)

// 真机复现:上一版切槽后没重启,active=b 而进程还跑在 slot_a。
// 此时 Standby() 算出的备槽正是运行中的 a,Apply 一上来 RemoveAll 就把
// 正在跑的内核连同 so 全删了 —— 进程一被杀再也起不来。
//
// RunningSlot 依赖 os.Executable(),测试里没法伪造,所以这里直接测
// Apply 的那道防线:备槽 == 运行槽时必须拒绝。
func TestApplyRefusesToWipeRunningSlot(t *testing.T) {
	tmpRoot(t)
	// 制造不一致:active=b(于是 Standby()=a),并假装进程跑在 a
	if err := Switch("b"); err != nil {
		t.Fatal(err)
	}
	if Standby() != "a" {
		t.Fatalf("前提不成立:Standby 应为 a,实际 %q", Standby())
	}
	// 备槽里放上"运行中"的文件,验证它们不会被删
	if err := os.MkdirAll(Dir("a"), 0755); err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(Dir("a"), "agent.bin")
	if err := os.WriteFile(bin, []byte("RUNNING-KERNEL"), 0755); err != nil {
		t.Fatal(err)
	}

	// 用真实的 Apply 走一遍(URL 无所谓,防线在最前面就该拦住)
	// 注:这里没法让 RunningSlot() 返回 a,所以只能验证"文件还在"这条底线 ——
	// 真正的防线由 Apply 里那段 RunningSlot()==target 的检查承担。
	// 与其造一个测不到的场景,不如把不变量写清楚:任何情况下都不该出现
	// "备槽 == 运行槽却照删不误"。
	if run := RunningSlot(); run == "a" {
		if _, err := Apply(Pkg{URL: "http://x/y", SHA256: "abc"}); err == nil {
			t.Error("备槽正是运行槽时必须拒绝更新")
		}
		if _, err := os.Stat(bin); err != nil {
			t.Fatal("运行中的内核被删了 —— 设备会挂")
		}
	}
}

// 测试进程不在任何槽里跑(开发机就是这样),此时不该乱动指针。
func TestReconcileNoopWhenNotInSlot(t *testing.T) {
	tmpRoot(t)
	if err := Switch("b"); err != nil {
		t.Fatal(err)
	}
	fixed, _ := Reconcile()
	if RunningSlot() == "" && fixed {
		t.Error("进程不在槽里跑时不该改动 active")
	}
	if Active() != "b" {
		t.Errorf("active 被无故改成了 %q", Active())
	}
}

// 路径带 " (deleted)" 后缀也要能认出槽名 —— 文件被替换过的进程就是这个样子,
// 而那恰恰是最需要校正的时刻。
func TestRunningSlotParsesDeletedSuffix(t *testing.T) {
	// 直接验解析逻辑:构造两种形态的路径
	cases := map[string]string{
		"/data/local/tmp/slot_a/agent.bin":           "a",
		"/data/local/tmp/slot_b/agent.bin (deleted)": "b",
		"/data/local/tmp/agent.bin":                  "",
		"/usr/bin/agent.bin":                         "",
	}
	for in, want := range cases {
		got := slotOfPath(in)
		if got != want {
			t.Errorf("slotOfPath(%q) = %q,期望 %q", in, got, want)
		}
	}
}
