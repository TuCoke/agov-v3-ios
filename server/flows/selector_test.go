package flows

import "testing"

// 真机(小红书相册页)dump 出来的两个「全部」。
// 它们文字完全一样、id 都是混淆的,只有 class 不同 —— 这就是加 class 过滤的全部理由。
// 点错的后果不是报错,而是"下拉没开、后面在错误的相册里按位置点图",一路报成功。
func TestMatchNodeDisambiguatesSameText(t *testing.T) {
	dropdown := Node{Text: "全部", Class: "android.widget.TextView", ID: "com.xingin.xhs:id/0_resource_name_obfuscated", CX: 0.207, CY: 0.058}
	tab := Node{Text: "全部", Class: "android.widget.Button", ID: "com.xingin.xhs:id/0_resource_name_obfuscated", CX: 0.1, CY: 0.103}

	// 不加 class:两个都命中 —— 这正是原来点错的原因
	if !MatchNode(dropdown, "text", "全部", "") || !MatchNode(tab, "text", "全部", "") {
		t.Fatal("不加 class 时两个都该命中(说明它们确实无法靠文字区分)")
	}
	// 加了 class:各归各
	if !MatchNode(dropdown, "text", "全部", "TextView") {
		t.Error("顶部下拉应命中 TextView")
	}
	if MatchNode(tab, "text", "全部", "TextView") {
		t.Error("标签栏的 Button 不该被 TextView 命中 —— 点它下拉不会打开")
	}
	if !MatchNode(tab, "text", "全部", "Button") {
		t.Error("标签栏应命中 Button")
	}
}

// 流程 JSON 里写短名更好读,写全限定名也得认。
func TestMatchClassSuffix(t *testing.T) {
	n := Node{Text: "x", Class: "android.widget.TextView"}
	for _, c := range []string{"TextView", "android.widget.TextView", ""} {
		if !MatchNode(n, "text", "x", c) {
			t.Errorf("class=%q 应匹配", c)
		}
	}
	// 后缀匹配必须按【点分段】来,不能是裸字符串后缀:
	// 否则 "extView" 之类也会命中,更要命的是 "Button" 能命中 "ImageButton"。
	for _, c := range []string{"extView", "View", "Text"} {
		if MatchNode(n, "text", "x", c) {
			t.Errorf("class=%q 不该匹配 android.widget.TextView", c)
		}
	}
	if MatchNode(Node{Text: "x", Class: "android.widget.ImageButton"}, "text", "x", "Button") {
		t.Error("Button 不该命中 ImageButton —— 这俩在页面上是不同控件")
	}
}

// 没有文字和描述的控件(下拉容器就是这种)只能按类型找。
func TestMatchByClassOnly(t *testing.T) {
	n := Node{Class: "android.widget.RelativeLayout", CX: 0.236, CY: 0.058}
	if !MatchNode(n, "class", "RelativeLayout", "") {
		t.Error("by=class 应能单独定位无文字控件")
	}
}

// by 写错时要能被认出来,而不是静默匹配不到、当成"页面上没这个控件"。
func TestKnownBy(t *testing.T) {
	if !KnownBy("") || !KnownBy("text") || !KnownBy("descContains") {
		t.Error("合法 by 被判为不支持")
	}
	if KnownBy("texts") || KnownBy("名字") {
		t.Error("非法 by 应被判出来")
	}
}
