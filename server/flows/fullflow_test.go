package flows

import (
	"encoding/json"
	"os"
	"testing"
)

// 完整发布流程的 JSON 里带了「说明」「备注」这类给人看的字段。
// 引擎必须能原样吃下它 —— 多余字段不该让解析失败,已知动作也不该被认成未知。
func TestFullPublishFlowParses(t *testing.T) {
	b, err := os.ReadFile("templates/小红书发布-完整.json")
	if err != nil {
		t.Skip("流程文件不在:", err)
	}
	var f Flow
	if err := json.Unmarshal(b, &f); err != nil {
		t.Fatalf("解析失败: %v", err)
	}
	if len(f.Steps) == 0 {
		t.Fatal("步骤为空 —— 中文 key 对不上")
	}
	known := map[string]bool{
		"亮屏": true, "强停App": true, "打开App": true, "点坐标": true, "滑动坐标": true,
		"按键": true, "输入": true, "输入中文": true, "找字点": true, "找字并点": true,
		"控件点": true, "控件点坐标": true, "点网格图": true, "下载文件": true, "等": true,
	}
	for i, s := range f.Steps {
		if !known[s.Do] {
			t.Errorf("第 %d 步动作 %q 引擎不认识", i+1, s.Do)
		}
	}
	// 最后一步是真发布,必须是可选的 —— 不小心跑一遍不该把笔记发出去
	last := f.Steps[len(f.Steps)-1]
	if last.Val != "发笔记" || !last.Opt {
		t.Errorf("最后一步应是【可选】的「发笔记」,实际 %q 可选=%v", last.Val, last.Opt)
	}
}

// 定位一律走控件属性。硬编码坐标换分辨率/系统字号就偏,
// 这条流程里出现过两次坐标、两次都在真机上出了事(选错图 / 下拉点不开)。
func TestFullPublishFlowHasNoHardcodedCoords(t *testing.T) {
	b, err := os.ReadFile("templates/小红书发布-完整.json")
	if err != nil {
		t.Skip("流程文件不在:", err)
	}
	var f Flow
	if err := json.Unmarshal(b, &f); err != nil {
		t.Fatal(err)
	}
	for i, s := range f.Steps {
		// 「点网格图」的 X 是【序号】不是坐标,豁免
		if s.Do == "点坐标" || s.Do == "滑动坐标" {
			t.Errorf("第 %d 步 %q 用了硬编码坐标 (%v,%v) —— 应改用控件定位", i+1, s.Do, s.X, s.Y)
		}
	}
}
