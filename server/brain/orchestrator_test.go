package brain

import (
	"strings"
	"testing"
)

// screenChanged 顶替了原来那个"传两张截图问模型界面变没变"的反思调用。
// 它判错的代价很直接:误判成"变了"→ 卡死的任务会一直跑到步数耗尽;
// 误判成"没变"→ 明明生效的动作被当成失败重做。
func TestScreenChanged(t *testing.T) {
	base := Observation{FgApp: "com.xingin.xhs", Elems: `[{"i":1,"t":"首页"}]`}

	cases := []struct {
		name  string
		after Observation
		want  bool
	}{
		{"完全没动", base, false},
		{"前台 App 换了", Observation{FgApp: "com.miui.home", Elems: base.Elems}, true},
		{"元素清单变了(内容刷新/弹窗/键盘)", Observation{FgApp: base.FgApp, Elems: `[{"i":1,"t":"详情"}]`}, true},
		{"两个都变", Observation{FgApp: "com.miui.home", Elems: `[]`}, true},
		// 截图字节几乎每帧都不同(动图、时钟、渲染噪声),拿它当判据会永远返回"变了",
		// 卡死判定就彻底失灵 —— 所以只看前台 App 和元素清单。
		{"只有截图不同不算变", Observation{FgApp: base.FgApp, Elems: base.Elems, JPEG: []byte{1, 2, 3}}, false},
	}
	for _, c := range cases {
		if got := screenChanged(base, c.after); got != c.want {
			t.Errorf("%s: screenChanged = %v, 期望 %v", c.name, got, c.want)
		}
	}
}

// 振荡是 screenChanged 的盲区:每一步界面都确实变了,noProgress 一直被清零,
// 但任务毫无推进。真机上模型在「点 #1 → 返回」之间来回九步,把 15 步预算烧光。
func TestLoopWarning(t *testing.T) {
	if got := loopWarning(nil); got != "" {
		t.Errorf("没有历史时不该报警:%s", got)
	}
	// 两次是合理重试(等加载、滑到底),不该报
	if got := loopWarning([]string{`tap {"i":1}`, `tap {"i":50}`, `tap {"i":1}`}); got != "" {
		t.Errorf("同一动作出现 2 次不该报警:%s", got)
	}
	// A→B→A→B→A:最后一个动作出现 3 次,是振荡
	osc := []string{`tap {"i":1}`, `tap {"i":50}`, `tap {"i":1}`, `tap {"i":50}`, `tap {"i":1}`}
	got := loopWarning(osc)
	if got == "" {
		t.Fatal("A→B→A→B→A 的振荡没被检测出来")
	}
	for _, want := range []string{"原地打转", "不要再重复", "finish"} {
		if !strings.Contains(got, want) {
			t.Errorf("提示里缺少 %q:%s", want, got)
		}
	}
	// 连续重复同一个动作同样要报
	if loopWarning([]string{"swipe", "swipe", "swipe"}) == "" {
		t.Error("连续三次同一动作没被检测出来")
	}
}

// describeEffect 是喂给模型的那句话 —— 界面没动时必须明确说"没生效、别原样重试",
// 否则模型会把同一个动作重复到步数耗尽(真机上见过连点三次同样的滑动)。
func TestDescribeEffect(t *testing.T) {
	a := Observation{FgApp: "com.miui.home", Elems: `[{"i":1,"t":"桌面"}]`}
	b := Observation{FgApp: "com.xingin.xhs", Elems: `[{"i":1,"t":"首页"}]`}

	if got := describeEffect(a, b, ""); got != "" {
		t.Errorf("首步没有上一步动作,应该什么都不说,却说了 %q", got)
	}

	changed := describeEffect(a, b, "launch_app")
	for _, want := range []string{"launch_app", "已变化", "com.miui.home", "com.xingin.xhs"} {
		if !strings.Contains(changed, want) {
			t.Errorf("界面变化的描述里缺少 %q:%s", want, changed)
		}
	}

	same := describeEffect(a, a, "tap_element")
	for _, want := range []string{"没有任何变化", "别原样重试"} {
		if !strings.Contains(same, want) {
			t.Errorf("界面未变的描述里缺少 %q:%s", want, same)
		}
	}
}
