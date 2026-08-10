package flows

import "testing"

// 选中数是从界面文字读回来的【真实值】。真机上撞过:点了 3 次只选中 1 张,
// 而每一步都报成功 —— 因为 tap 是即发不等回执的,从来没人核对过结果。
func TestParseSelectedCount(t *testing.T) {
	cases := []struct {
		texts []string
		want  int
		ok    bool
	}{
		{[]string{"一键成片", "下一步(1)"}, 1, true},
		{[]string{"下一步(3)"}, 3, true},
		{[]string{"下一步（2）"}, 2, true},           // 全角括号:小红书部分版本用的是这个
		{[]string{"一键成片", "下一步"}, 0, false},     // 一张没选时不带计数 → 不校验,别误判成失败
		{[]string{"全部", "草稿箱", "视频"}, 0, false}, // 不在这个页面
		{nil, 0, false},
	}
	for _, c := range cases {
		got, ok := ParseSelectedCount(c.texts)
		if got != c.want || ok != c.ok {
			t.Errorf("%v → (%d,%v),期望 (%d,%v)", c.texts, got, ok, c.want, c.ok)
		}
	}
}

// 不能把别处的数字误读成选中数 —— 误判会让正确的流程失败重试,更难查。
func TestParseSelectedCountStrict(t *testing.T) {
	for _, s := range []string{"下一步(1)张", "上一步(2)", "共下一步(3)", "下一步()", "下一步(abc)"} {
		if _, ok := ParseSelectedCount([]string{s}); ok {
			t.Errorf("%q 不该被当成选中计数", s)
		}
	}
}
