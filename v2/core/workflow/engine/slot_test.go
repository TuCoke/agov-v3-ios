package flows

import (
	"encoding/json"
	"strings"
	"testing"
)

// 插槽存在的全部理由:同一个素材要在流程的【两个不同位置】展开成【不定条数】的步骤。
// 这里用真实的三图发布场景钉死行为。
func threeImageFlow() *Flow {
	return &Flow{
		Name: "测试-三图",
		Steps: []Step{
			{Do: "插槽", Slot: "图片下载", Each: []Step{
				{Do: "下载文件", URL: "{{url}}", Path: "/sdcard/Pictures/flowImage/p{{序号}}.jpg", Scan: true, Tries: 4},
			}},
			{Do: "打开App", Val: "小红书"},
			{Do: "控件点坐标", By: "text", Val: "flowImage"},
			{Do: "插槽", Slot: "图片勾选", Each: []Step{
				{Do: "点网格图", Val: "{{序号}}"},
				{Do: "等", Sec: 1},
			}},
			{Do: "控件点", By: "textContains", Val: "下一步"},
		},
	}
}

func threeImages() []SlotItem {
	return []SlotItem{
		{"url": "http://s/a.jpg"},
		{"url": "http://s/b.jpg"},
		{"url": "http://s/c.jpg"},
	}
}

func TestExpandSlotsThreeImages(t *testing.T) {
	f := threeImageFlow()
	imgs := threeImages()
	steps, err := ExpandSlots(f, SlotData{"图片下载": imgs, "图片勾选": imgs})
	if err != nil {
		t.Fatal(err)
	}
	// 3 下载 + 打开App + 切文件夹 + 3×(点网格图+等) + 下一步 = 12
	if len(steps) != 12 {
		t.Fatalf("展开后应有 12 步,实际 %d\n%+v", len(steps), steps)
	}
	// 下载段:URL 和文件名序号都要跟着变
	for i := 0; i < 3; i++ {
		s := steps[i]
		if s.Do != "下载文件" {
			t.Fatalf("第 %d 步应是下载文件,实际 %q", i+1, s.Do)
		}
		if s.URL != imgs[i]["url"] {
			t.Errorf("第 %d 张 URL 错: %q", i+1, s.URL)
		}
		want := "/sdcard/Pictures/flowImage/p" + string(rune('1'+i)) + ".jpg"
		if s.Path != want {
			t.Errorf("第 %d 张落地路径应为 %q,实际 %q", i+1, want, s.Path)
		}
		// 模板里的其它字段(入库/重试)必须原样带过来,否则相册看不到图
		if !s.Scan || s.Tries != 4 {
			t.Errorf("第 %d 步丢了模板字段: 入库=%v 重试=%d", i+1, s.Scan, s.Tries)
		}
	}
	// 中间的固定步骤不能被插槽挤掉或改动
	if steps[3].Do != "打开App" || steps[4].Val != "flowImage" {
		t.Errorf("固定步骤被破坏: %+v %+v", steps[3], steps[4])
	}
	// 勾选段:序号必须是 1,2,3 —— 全点第 1 张的话真机上就是反复勾选/取消
	for i := 0; i < 3; i++ {
		s := steps[5+i*2]
		if s.Do != "点网格图" {
			t.Fatalf("第 %d 个勾选步不对: %q", i+1, s.Do)
		}
		if want := string(rune('1' + i)); s.Val != want {
			t.Errorf("第 %d 个勾选步序号应为 %q,实际 %q", i+1, want, s.Val)
		}
	}
	// 展开产物不该再带模板残留,否则二次展开会出鬼
	for i, s := range steps {
		if s.Do == "插槽" || s.Slot != "" || s.Each != nil {
			t.Errorf("第 %d 步仍带插槽残留: %+v", i+1, s)
		}
	}
}

// 单图也要能用同一个模板 —— 模板不该"为 3 张写死"。
func TestExpandSlotsSingleImage(t *testing.T) {
	one := []SlotItem{{"url": "http://s/only.jpg"}}
	steps, err := ExpandSlots(threeImageFlow(), SlotData{"图片下载": one, "图片勾选": one})
	if err != nil {
		t.Fatal(err)
	}
	if len(steps) != 1+1+1+2+1 {
		t.Fatalf("单图应展开成 6 步,实际 %d", len(steps))
	}
	if steps[0].Path != "/sdcard/Pictures/flowImage/p1.jpg" {
		t.Errorf("单图路径错: %q", steps[0].Path)
	}
}

// 数据缺失必须【报错】,不能静默跳过。
// 静默跳过的后果是"每一步都成功、手机纹丝没动",这个坑已经踩过一次(见 replay.go 的 default 分支)。
func TestExpandSlotsMissingDataErrors(t *testing.T) {
	_, err := ExpandSlots(threeImageFlow(), SlotData{"图片下载": threeImages()}) // 少了图片勾选
	if err == nil {
		t.Fatal("插槽没有数据时必须报错,不能静默产出一条缺步骤的流程")
	}
	if !strings.Contains(err.Error(), "图片勾选") {
		t.Errorf("错误信息该点名是哪个插槽: %v", err)
	}
}

func TestExpandSlotsBadTemplate(t *testing.T) {
	// 插槽没写名字
	if _, err := ExpandSlots(&Flow{Steps: []Step{{Do: "插槽"}}}, SlotData{}); err == nil {
		t.Error("没写插槽名应报错")
	}
	// 插槽没写「每项」→ 展开不出步骤,等于这段流程凭空消失
	f := &Flow{Steps: []Step{{Do: "插槽", Slot: "图片"}}}
	if _, err := ExpandSlots(f, SlotData{"图片": threeImages()}); err == nil {
		t.Error("没写「每项」应报错,否则这段流程会凭空消失")
	}
}

// 没有插槽的老流程要原样通过,不能因为引入插槽把已跑通的流程弄坏。
func TestExpandSlotsPassthrough(t *testing.T) {
	f := &Flow{Steps: []Step{
		{Do: "打开App", Val: "小红书"},
		{Do: "等", Sec: 3},
		{Do: "控件点", By: "desc", Val: "发布"},
	}}
	steps, err := ExpandSlots(f, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(steps) != 3 || steps[2].Val != "发布" {
		t.Errorf("无插槽的流程应原样返回: %+v", steps)
	}
}

// 占位符只做字面替换。没被替换的占位符要能一眼看出来,而不是把 "{{url}}" 当成真 URL 发出去。
func TestSubstOnlyLiteral(t *testing.T) {
	vals := map[string]string{"url": "http://s/a.jpg", "序号": "2"}
	if got := subst("p{{序号}}.jpg", vals); got != "p2.jpg" {
		t.Errorf("替换错: %q", got)
	}
	if got := subst("{{未知}}", vals); got != "{{未知}}" {
		t.Errorf("未知占位符应原样留着(好排查),实际 %q", got)
	}
	if got := subst("没有占位符", vals); got != "没有占位符" {
		t.Errorf("无占位符不该被改: %q", got)
	}
}

// 插槽名要能被列出来,界面才知道该向用户要哪些数据。
func TestSlotNames(t *testing.T) {
	got := SlotNames(threeImageFlow())
	if len(got) != 2 || got[0] != "图片下载" || got[1] != "图片勾选" {
		t.Errorf("插槽名列表不对: %v", got)
	}
}

// 展开结果要能被引擎原样吃下(中文 key 不能错)。
func TestExpandedStepsSerialize(t *testing.T) {
	imgs := threeImages()
	steps, err := ExpandSlots(threeImageFlow(), SlotData{"图片下载": imgs, "图片勾选": imgs})
	if err != nil {
		t.Fatal(err)
	}
	b, err := json.Marshal(steps)
	if err != nil {
		t.Fatal(err)
	}
	s := string(b)
	for _, want := range []string{`"动作":"下载文件"`, `"入库":true`, `"动作":"点网格图"`, `"值":"2"`} {
		if !strings.Contains(s, want) {
			t.Errorf("序列化结果缺少 %s", want)
		}
	}
	if strings.Contains(s, "插槽") || strings.Contains(s, "每项") {
		t.Error("展开产物里不该还有插槽/每项字段")
	}
}
