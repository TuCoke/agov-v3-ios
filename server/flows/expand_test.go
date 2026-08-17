package flows

import (
	"encoding/json"
	"strings"
	"testing"
)

// 展开的结果是【直接下发设备执行】的,错了就是白跑一趟真机 —— 逐项钉死。
func TestExpandImages(t *testing.T) {
	names := ImageNames("m123", 3, ".jpg")
	if len(names) != 3 || names[0] != "m123_1.jpg" || names[2] != "m123_3.jpg" {
		t.Fatalf("文件名生成错: %v", names)
	}

	spec := ExpandSpec{
		Images: []ImageRef{
			{URL: "http://s/a.jpg", Name: names[0]},
			{URL: "http://s/b.jpg", Name: names[1]},
			{URL: "http://s/c.jpg", Name: names[2]},
		},
		PickBy: "文件名",
	}
	steps := ExpandImages(spec)

	if len(steps) != 6 { // 3 下载 + 3 选中
		t.Fatalf("步数 = %d, 期望 6", len(steps))
	}
	for i := 0; i < 3; i++ {
		s := steps[i]
		if s.Do != "下载文件" {
			t.Errorf("第 %d 步应是下载文件,实际 %q", i, s.Do)
		}
		// 入库必须为 true:不通知媒体扫描,相册里看不到这张图,
		// 后面的选图步骤必然找不到 —— 最容易漏、现象最迷惑的一环
		if !s.Scan {
			t.Errorf("第 %d 步下载没带入库,相册将看不到该图", i)
		}
		if !strings.HasPrefix(s.Path, "/sdcard/Pictures/flowImage/") {
			t.Errorf("落地路径不对: %q", s.Path)
		}
		if s.Tries <= 1 {
			t.Errorf("下载步应有重试(受网络影响),实际 Tries=%d", s.Tries)
		}
	}
	for i := 3; i < 6; i++ {
		s := steps[i]
		if s.Do != "控件点" || s.By != "text" {
			t.Errorf("第 %d 步应是按文件名控件点,实际 %q by=%q", i, s.Do, s.By)
		}
		if s.Val != names[i-3] {
			t.Errorf("第 %d 步点的文件名不对: %q ≠ %q", i, s.Val, names[i-3])
		}
	}

	if got := ExpandImages(ExpandSpec{}); got != nil {
		t.Errorf("没有图片时应返回 nil,实际 %v", got)
	}
}

// 相册网格(小红书那种)没有任何 text/desc,id 还是混淆的 —— 选择器无从下手。
// 解法是先切进我们自己的文件夹,把不确定性消掉,再按位置点。
func TestExpandImagesAlbumMode(t *testing.T) {
	spec := ExpandSpec{
		Images: []ImageRef{{URL: "http://s/a.jpg", Name: "x_1.jpg"}, {URL: "http://s/b.jpg", Name: "x_2.jpg"}},
		Dir:    "/sdcard/Pictures/m123",
		PickBy: "相册",
	}
	steps := ExpandImages(spec)
	if len(steps) != 2+4+4 { // 2 下载 + (下拉/等/选文件夹/等) + 2×(点坐标/等)
		t.Fatalf("步数 = %d,期望 10\n%+v", len(steps), steps)
	}
	// 必须先切到自己的文件夹,否则按位置点等于在几百张图里瞎点
	//
	// 这一步必须是【坐标】:相册页有两个"全部"(顶部文件夹下拉 + 标签栏内容筛选),
	// 按文字点会命中标签栏,下拉不开、后面全在"全部"里瞎点,而且一路报成功。
	// 真机上因此发出过一张陌生截图 —— 这条断言就是为了不让它再发生。
	// 顶部下拉必须靠【控件属性】定位,不能是坐标 —— 坐标换分辨率/字号就偏,
	// 我们有跨机型硬性要求。区分同名「全部」靠 class(TextView vs 标签栏的 Button)。
	if steps[2].Do != "控件点坐标" {
		t.Errorf("第 3 步应用控件定位下拉,实际 %q", steps[2].Do)
	}
	if steps[2].Class == "" {
		t.Error("下拉这步必须带 class 约束,否则会点到标签栏那个同名的「全部」")
	}
	for i, s := range steps {
		if s.Do == "点坐标" {
			t.Errorf("第 %d 步用了硬编码坐标 (%v,%v) —— 选图链路上不允许", i+1, s.X, s.Y)
		}
	}
	for i, s := range steps {
		if s.Do == "控件点" && s.Val == "全部" {
			t.Errorf("第 %d 步用文字点「全部」—— 页面上有两个,必然点错", i)
		}
	}
	if steps[4].Val != "m123" {
		t.Errorf("第 5 步应点文件夹名 m123(=下载目录名),实际 %q", steps[4].Val)
	}
	// 选图不再硬编码坐标 —— 硬编码那版在真机上量错过(写的 0.205,实际 0.158;
	// x 也整体偏了 0.1),换台机器或换个 App 版本必然错位。
	// 改成运行时按形状认网格取第 N 个,序号放 X。
	if steps[6].Do != "点网格图" || steps[6].X != 1 {
		t.Errorf("第 1 张应是「点网格图」序号 1,实际 %+v", steps[6])
	}
	if steps[8].X != 2 {
		t.Errorf("第 2 张序号应为 2: %+v", steps[8])
	}
}

// 换行的语义现在归 grid.go 管(运行时按形状认网格),
// 覆盖它的是 TestPickGridItemRealDump —— 那里用真机 dump 的样本验证第 4 张回到第 1 列。
// 原先基于硬编码 gridPos 的 TestGridWraps 已随坐标一起删除:它当年"通过"过,
// 而那组坐标本身就是错的,测的只是"我抄对了自己写错的常量"。

// 展开出来的 JSON 要能被 flow 引擎原样吃下(中文 key 不能错)。
func TestExpandedStepsMarshal(t *testing.T) {
	steps := ExpandImages(ExpandSpec{
		Images: []ImageRef{{URL: "http://s/a.jpg", Name: "m1_1.jpg"}},
		PickBy: "文件名",
	})
	b, err := json.Marshal(steps)
	if err != nil {
		t.Fatal(err)
	}
	s := string(b)
	for _, want := range []string{`"动作":"下载文件"`, `"url":"http://s/a.jpg"`, `"路径":`, `"入库":true`, `"动作":"控件点"`} {
		if !strings.Contains(s, want) {
			t.Errorf("序列化结果缺少 %s\n实际: %s", want, s)
		}
	}
}
