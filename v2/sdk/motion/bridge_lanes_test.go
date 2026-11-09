package motion

import "testing"

// 查询、注入、媒体维护的分流不能因为新增前缀而混用；本批不运行。
func TestBridgeCommandIsolation(t *testing.T) {
	for _, command := range []string{"d 0 10 20", "m 0 20 30", "u 0 20 30", "k 3"} {
		if auxiliaryBridgeFor(command) != &inputBridge {
			t.Fatal("输入没有独立通道", command)
		}
	}
	if auxiliaryBridgeFor("vid.stop") != &mediaBridge {
		t.Fatal("媒体未分流")
	}
	for _, command := range []string{"ui.dump", "ui.settext text value content", "cap.grab"} {
		if auxiliaryBridgeFor(command) != nil {
			t.Fatal("慢查询进入输入/媒体通道", command)
		}
	}
}
