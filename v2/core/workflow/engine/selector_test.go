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

// 闲鱼选图页(7.28.20 真机 dump)的勾选圈:每张图一个 desc="选择",
// 选择器完全一样,只能靠序号区分第几张。坐标是实测值,不是编的。
//
// 布局:4 列。第一行左起是【相机格】和一个【视频】,所以第一行只有 2 个图片勾选圈;
// 视频那个的 desc 是 "选择视频, 03:37" —— 精确匹配挑不中它,包含匹配会,
// 这个差别直接决定"第 1 张"是哪一张,必须钉住。
func xianyuPickerNodes() []Node {
	return []Node{
		// 控件树给出的顺序【故意打乱】:真实的树序取决于视图层级,
		// 不等于屏幕顺序。PickNth 必须自己按阅读顺序排。
		{Desc: "选择", CX: 0.95, CY: 0.23},
		{Desc: "选择", CX: 0.70, CY: 0.11},
		{Desc: "查看大图", CX: 0.63, CY: 0.15},
		{Desc: "选择", CX: 0.20, CY: 0.23},
		{Desc: "选择视频, 03:37", CX: 0.37, CY: 0.15},
		{Desc: "选择", CX: 0.95, CY: 0.11},
		{Desc: "选择", CX: 0.70, CY: 0.23},
		{Desc: "选择", CX: 0.45, CY: 0.23},
	}
}

func TestPickNthReadingOrderOnXianyuPicker(t *testing.T) {
	nodes := xianyuPickerNodes()
	// 阅读顺序:第一行 (0.70,0.11) (0.95,0.11);第二行 (0.20,0.23) (0.45,0.23) …
	want := []struct{ cx, cy float64 }{
		{0.70, 0.11}, {0.95, 0.11},
		{0.20, 0.23}, {0.45, 0.23}, {0.70, 0.23}, {0.95, 0.23},
	}
	for i, w := range want {
		n, hits, ok := PickNth(nodes, "desc", "选择", "", i+1)
		if !ok {
			t.Fatalf("第 %d 个没取到(命中 %d 个)", i+1, hits)
		}
		if n.CX != w.cx || n.CY != w.cy {
			t.Errorf("第 %d 个应是 (%.2f,%.2f),实际 (%.2f,%.2f) —— 排序没按先行后列",
				i+1, w.cx, w.cy, n.CX, n.CY)
		}
	}
}

// 序号越界要报"命中了几个",别只说"没找到"。
// 这两种失败的处置完全不同:数量不够多半是页面没加载完(重试有用),
// 一个都没有是选择器不对(重试多少次都一样)。
func TestPickNthOutOfRangeReportsHits(t *testing.T) {
	nodes := xianyuPickerNodes()
	if _, hits, ok := PickNth(nodes, "desc", "选择", "", 9); ok || hits != 6 {
		t.Errorf("要第 9 个应失败并报命中 6 个,实际 ok=%v hits=%d", ok, hits)
	}
	if _, hits, ok := PickNth(nodes, "desc", "不存在的", "", 1); ok || hits != 0 {
		t.Errorf("选择器不对时应报 0 命中,实际 ok=%v hits=%d", ok, hits)
	}
}

// 精确匹配挑不中那个视频(desc="选择视频, 03:37"),包含匹配会 —— 于是
// 同一个序号在两种写法下指向【不同的格子】。流程里这一步写错,勾中的就是别人的视频。
//
// 注意视频那个节点的 cy=0.15 而勾选圈是 0.11:它标的是整个格子(中心),
// 勾选圈标的是右上角,两者本来就不在一"行"。所以视频不是插在第一行的中间,
// 而是排在两个勾选圈之后 —— 这种"语义不同的节点混在同一个选择器里"的情况,
// 光看流程 JSON 是看不出来的,只能靠真机 dump 发现。
func TestPickNthExactVsContainsPicksDifferentCell(t *testing.T) {
	nodes := xianyuPickerNodes()
	exact, exactHits, _ := PickNth(nodes, "desc", "选择", "", 3)
	contains, containsHits, _ := PickNth(nodes, "descContains", "选择", "", 3)
	if exactHits != 6 || containsHits != 7 {
		t.Errorf("包含匹配应该多算进那个视频:精确 %d 个、包含 %d 个(应为 6 和 7)", exactHits, containsHits)
	}
	if exact.CX != 0.20 || exact.CY != 0.23 {
		t.Errorf("精确匹配的第 3 个应是第二行首格 (0.20,0.23),实际 (%.2f,%.2f)", exact.CX, exact.CY)
	}
	if contains.CX != 0.37 || contains.CY != 0.15 {
		t.Errorf("包含匹配的第 3 个应是那个视频 (0.37,0.15),实际 (%.2f,%.2f)", contains.CX, contains.CY)
	}
}

// 序号留空(0)必须等于第一个 —— 单图流程不该被迫写 "序号":1。
func TestPickNthZeroMeansFirst(t *testing.T) {
	nodes := xianyuPickerNodes()
	a, _, _ := PickNth(nodes, "desc", "选择", "", 0)
	b, _, _ := PickNth(nodes, "desc", "选择", "", 1)
	if a != b {
		t.Errorf("序号 0 应等同第 1 个,实际 %v vs %v", a, b)
	}
}

// 点法的默认必须是坐标点。
//
// 这条看着像在测一个 if,但它守的是一条容易被无声改回去的契约:performAction
// 【不产生 MotionEvent】,那一步就没有 deviceId / toolType / pressure 可言 ——
// 我们在 Utils.java 里做的整套触摸指纹在那条路上没有载体。默认要是哪天被改成
// "动作",现象是流程照跑、点击照常生效,只有风控那边看得出来,自己测不出来。
func TestDefaultHitIsCoordTap(t *testing.T) {
	// 没写点法 = 坐标点(带指纹),这是绝大多数步骤的情况
	if IsActionHit("") {
		t.Error("留空的点法被当成了 performAction —— 默认必须是坐标点")
	}
	if IsActionHit(HitCoord) {
		t.Error("显式写「坐标」反而被当成 performAction")
	}
	// 只有显式要求时才退回 performAction;英文 action 也认(免得抄配置的人卡在一个字上)
	if !IsActionHit(HitAction) || !IsActionHit("action") {
		t.Error("显式要求 performAction 时没退回去")
	}
	// 写错的值按默认走(坐标点),不能因为拼错就悄悄退回无指纹的那条路
	if IsActionHit("performAction") || IsActionHit("无障碍") {
		t.Error("未知点法应按默认(坐标点)处理")
	}
}
