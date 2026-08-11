package selfupdate

import (
	"os"
	"path/filepath"
	"testing"
)

func tmpRoot(t *testing.T) string {
	t.Helper()
	d := t.TempDir()
	old := Root
	Root = d
	t.Cleanup(func() { Root = old })
	return d
}

// active 缺失/损坏时必须回到一个【确定能跑】的状态,而不是报错或返回空 ——
// 这个函数在启动路径上,返回空会让调用方拼出 /slot_ 这种路径。
// 壳的启动脚本用的是同一条兜底规则,两边不一致就会各跑各的槽。
func TestActiveFallsBackToA(t *testing.T) {
	tmpRoot(t)
	if got := Active(); got != "a" {
		t.Errorf("active 文件不存在时应回退到 a,实际 %q", got)
	}
	for _, bad := range []string{"", "c", "xyz", "  "} {
		if err := os.WriteFile(filepath.Join(Root, activeFile), []byte(bad), 0644); err != nil {
			t.Fatal(err)
		}
		if got := Active(); got != "a" {
			t.Errorf("active=%q(非法)时应回退到 a,实际 %q", bad, got)
		}
	}
}

// 文件里带换行是常态(shell 的 echo 会加),不能因此认不出来。
func TestActiveTrimsWhitespace(t *testing.T) {
	tmpRoot(t)
	if err := os.WriteFile(filepath.Join(Root, activeFile), []byte("b\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if got := Active(); got != "b" {
		t.Errorf("带换行的 b 应被认出来,实际 %q", got)
	}
}

// 备槽必须是"另一个",写错就会把正在跑的槽覆盖掉 —— 那等于没有回滚余地。
func TestStandbyIsTheOtherOne(t *testing.T) {
	tmpRoot(t)
	if Active() != "a" || Standby() != "b" {
		t.Errorf("默认应 active=a standby=b,实际 %s/%s", Active(), Standby())
	}
	if err := Switch("b"); err != nil {
		t.Fatal(err)
	}
	if Active() != "b" || Standby() != "a" {
		t.Errorf("切到 b 后应 active=b standby=a,实际 %s/%s", Active(), Standby())
	}
	if ActiveDir() == StandbyDir() {
		t.Fatal("活动槽和备槽指到了同一个目录 —— 更新会覆盖正在跑的内核")
	}
}

func TestSwitchRejectsBadSlot(t *testing.T) {
	tmpRoot(t)
	for _, bad := range []string{"c", "", "a b", "../etc"} {
		if err := Switch(bad); err == nil {
			t.Errorf("非法槽名 %q 应被拒绝", bad)
		}
	}
	// 被拒之后 active 不该被改坏
	if Active() != "a" {
		t.Errorf("非法切换后 active 被弄坏了: %q", Active())
	}
}

// 切换要原子:不能留下临时文件,更不能出现内容残缺的 active。
func TestSwitchIsAtomic(t *testing.T) {
	tmpRoot(t)
	if err := Switch("b"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(Root, activeFile+".tmp")); !os.IsNotExist(err) {
		t.Error("切换后残留了 active.tmp")
	}
	b, err := os.ReadFile(filepath.Join(Root, activeFile))
	if err != nil {
		t.Fatal(err)
	}
	if string(b) != "b" {
		t.Errorf("active 内容不对: %q", b)
	}
}

func TestDirLayout(t *testing.T) {
	tmpRoot(t)
	if want := filepath.Join(Root, "slot_a"); Dir("a") != want {
		t.Errorf("槽路径不对: %q ≠ %q", Dir("a"), want)
	}
}
