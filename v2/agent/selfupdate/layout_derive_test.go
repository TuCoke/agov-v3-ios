package selfupdate

import (
	"path/filepath"
	"testing"
)

// TestLayoutRootDerivation 三种部署的根必须各对各的,不能写死。
//
// 造这套测试的原因:APK 壳把内核放在 /data/local/tmp/{active,slot_a,slot_b},
// 面具模块是扁平 /data/local/tmp/agent.bin,shell 部署在 /data/local/tmp/autogov2。
// 之前把根写死成 /data/local/tmp/autogov2 —— 前两种部署都会判错:
// 槽模式失效、退化成原地替换,active 永远不切(热更新"看起来成功"但没切槽)。
func TestLayoutRootDerivation(t *testing.T) {
	cases := []struct {
		bin  string // 统一用斜杠写,测试内转成本平台路径
		root string
		slot bool
	}{
		{"/data/local/tmp/slot_a/agent.bin", "/data/local/tmp", true},             // APK 壳(双槽)
		{"/data/local/tmp/slot_b/agent.bin", "/data/local/tmp", true},             // APK 壳(备槽)
		{"/data/local/tmp/agent.bin", "/data/local/tmp", false},                   // 面具模块(扁平)
		{"/data/local/tmp/autogov2/agent.bin", "/data/local/tmp/autogov2", false}, // shell 部署
	}
	for _, c := range cases {
		oldBin, oldRoot := binOverride, Root
		binOverride, Root = filepath.FromSlash(c.bin), ""
		gotRoot := LayoutRootDir()
		_, gotSlot := InSlotLayout()
		binOverride, Root = oldBin, oldRoot
		if gotRoot != filepath.FromSlash(c.root) {
			t.Errorf("bin=%s root=%s want %s", c.bin, gotRoot, c.root)
		}
		if gotSlot != c.slot {
			t.Errorf("bin=%s slot=%v want %v", c.bin, gotSlot, c.slot)
		}
	}
}
