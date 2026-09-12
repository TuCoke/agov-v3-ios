package flows

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

const tplPath = "templates/小红书发布-完整.json"

// 这个模板是【真机逐步跑通】的产物,读它是为了保证改代码不会把它悄悄弄坏。
// 注意读的是入库的 templates/ 而不是运行时的 data/ —— data/ 不入库,
// 换台机器上没有它,测试会走 Skip 分支静默"通过",守卫等于没设。
func loadTemplate(t *testing.T) *Flow {
	t.Helper()
	b, err := os.ReadFile(tplPath)
	if err != nil {
		t.Fatalf("模板读不到(它是入库文件,不该缺): %v", err)
	}
	var f Flow
	if err := json.Unmarshal(b, &f); err != nil {
		t.Fatalf("解析失败: %v", err)
	}
	if len(f.Steps) == 0 {
		t.Fatal("步骤为空 —— 中文 key 对不上")
	}
	return &f
}

// 完整发布流程的 JSON 里带了「说明」「备注」这类给人看的字段。
// 引擎必须能原样吃下它 —— 多余字段不该让解析失败,已知动作也不该被认成未知。
func TestFullPublishFlowParses(t *testing.T) {
	f := loadTemplate(t)
	known := map[string]bool{
		"亮屏": true, "强停App": true, "打开App": true, "点坐标": true, "滑动坐标": true,
		"按键": true, "输入": true, "输入中文": true, "找字点": true, "找字并点": true,
		"控件点": true, "控件点坐标": true, "点网格图": true, "下载文件": true, "等": true,
		"插槽": true, "清空目录": true,
	}
	var check func(steps []Step, where string)
	check = func(steps []Step, where string) {
		for i, s := range steps {
			if !known[s.Do] {
				t.Errorf("%s第 %d 步动作 %q 引擎不认识", where, i+1, s.Do)
			}
			if len(s.Each) > 0 {
				check(s.Each, "插槽「"+s.Slot+"」的")
			}
		}
	}
	check(f.Steps, "")

	// 最后一步是真发布(具体的拦截方式见 TestFullPublishFlowPublishStepIsOffNotOptional)
	last := f.Steps[len(f.Steps)-1]
	if last.Val != "发笔记" {
		t.Errorf("最后一步应是「发笔记」,实际 %q", last.Val)
	}
}

// 定位一律走控件属性。硬编码坐标换分辨率/系统字号就偏,
// 这条流程里出现过两次坐标、两次都在真机上出了事(选错图 / 下拉点不开)。
func TestFullPublishFlowHasNoHardcodedCoords(t *testing.T) {
	f := loadTemplate(t)
	for i, s := range f.Steps {
		if s.Do == "点坐标" || s.Do == "滑动坐标" {
			t.Errorf("第 %d 步 %q 用了硬编码坐标 (%v,%v) —— 应改用控件定位", i+1, s.Do, s.X, s.Y)
		}
		for j, e := range s.Each {
			if e.Do == "点坐标" || e.Do == "滑动坐标" {
				t.Errorf("插槽「%s」第 %d 项用了硬编码坐标", s.Slot, j+1)
			}
		}
	}
}

// 模板必须能被【真实素材】展开成可执行步骤。
// 只测"能解析"是不够的:占位符名字写错、插槽名两处对不上,解析照样通过,
// 到真机上才炸 —— 而真机排查一轮要好几分钟。
func TestFullPublishFlowExpandsWithRealMaterial(t *testing.T) {
	f := loadTemplate(t)

	names := SlotNames(f)
	if len(names) != 2 {
		t.Fatalf("该模板应有 2 个插槽(下载 / 勾选),实际 %v", names)
	}

	// 「序」是素材里的原始序号,和下载顺序【不一定一致】:
	// 相册按修改时间倒序显示,所以派发时是倒着下的(素材第一张最后落地才能占住第一格),
	// 而文件名要跟素材序号走 —— 否则 p1.jpg 会是最后一张,排查时看错。
	imgs := []SlotItem{
		{"url": "http://s/a.jpg", "序": "1"},
		{"url": "http://s/b.jpg", "序": "2"},
		{"url": "http://s/c.jpg", "序": "3"},
	}
	data := SlotData{}
	for _, n := range names {
		data[n] = imgs
	}
	steps, err := ExpandSlots(f, data)
	if err != nil {
		t.Fatalf("三图展开失败: %v", err)
	}

	var dl, pick []Step
	for _, s := range steps {
		switch s.Do {
		case "下载文件":
			dl = append(dl, s)
		case "点网格图":
			pick = append(pick, s)
		}
		if s.Do == "插槽" {
			t.Error("展开后还留着插槽步骤")
		}
	}
	if len(dl) != 3 || len(pick) != 3 {
		t.Fatalf("三张图应展开成 3 下载 + 3 勾选,实际 %d/%d", len(dl), len(pick))
	}
	// 占位符必须真被替换掉。留着 "{{url}}" 会被当成真 URL 发给设备,
	// 报的错是"下载失败",看不出根因在模板。
	for i, s := range dl {
		if strings.Contains(s.URL, "{{") || strings.Contains(s.Path, "{{") {
			t.Errorf("第 %d 条下载有占位符没替换: url=%q path=%q", i+1, s.URL, s.Path)
		}
		if s.URL != imgs[i]["url"] {
			t.Errorf("第 %d 条下载的 URL 对不上素材: %q", i+1, s.URL)
		}
	}
	// 勾选序号必须是 1/2/3。全是 1 的话真机上表现为反复勾选同一张
	for i, s := range pick {
		if want := string(rune('1' + i)); s.Val != want {
			t.Errorf("第 %d 次勾选序号应为 %q,实际 %q", i+1, want, s.Val)
		}
	}
	// 清空目录必须排在所有下载【之前】,否则等于把刚下好的图删掉
	clearAt, firstDL := -1, -1
	for i, s := range steps {
		if s.Do == "清空目录" && clearAt < 0 {
			clearAt = i
		}
		if s.Do == "下载文件" && firstDL < 0 {
			firstDL = i
		}
	}
	if clearAt < 0 {
		t.Error("模板缺「清空目录」—— 残留旧图会让按位置勾选全错")
	} else if clearAt > firstDL {
		t.Errorf("清空目录(第 %d 步)排在了下载(第 %d 步)之后,会把刚下的图删掉", clearAt+1, firstDL+1)
	}
}

// 单图/多图共用一个模板。做不到的话就退回"每种张数一个模板",插槽就白做了。
func TestFullPublishFlowWorksForOneImage(t *testing.T) {
	f := loadTemplate(t)
	one := []SlotItem{{"url": "http://s/only.jpg", "序": "1"}}
	data := SlotData{}
	for _, n := range SlotNames(f) {
		data[n] = one
	}
	steps, err := ExpandSlots(f, data)
	if err != nil {
		t.Fatalf("单图展开失败: %v", err)
	}
	n := 0
	for _, s := range steps {
		if s.Do == "下载文件" {
			n++
		}
	}
	if n != 1 {
		t.Errorf("单图应只展开 1 条下载,实际 %d", n)
	}
}

// 「发笔记」是不可逆动作(公开到账号、只能手动删),它的开关必须是【禁用】而不是【可选】。
//
// 可选只是"失败不中断",该点照点 —— 拿它当开关等于没有开关。模板里一度写着
// "可选=true 所以不会真发",那是错的。这条测试不管当前开没开(发布本来就是要开的),
// 只钉死一件事:别再退回用「可选」来控制它。
func TestPublishStepUsesOffAsTheSwitch(t *testing.T) {
	f := loadTemplate(t)
	var pub *Step
	for i := range f.Steps {
		if f.Steps[i].Val == "发笔记" {
			pub = &f.Steps[i]
		}
	}
	if pub == nil {
		t.Fatal("模板里找不到「发笔记」步骤")
	}
	if pub.Opt {
		t.Error("「发笔记」不该用「可选」—— 可选只是失败不中断,点得到照样发出去,拦不住任何事。要控制它请用「禁用」")
	}
}

// 冷启后若上次有没发完的笔记,首页会弹「继续编辑图文笔记吗?」把整个界面挡住,
// 底部+号根本点不到,流程从第一步就走不下去。必须有一步把它收起来。
func TestFlowHandlesDraftDialog(t *testing.T) {
	f := loadTemplate(t)
	var draftAt, publishAt = -1, -1
	for i, s := range f.Steps {
		if s.Val == "存草稿" {
			draftAt = i
			if !s.Opt {
				t.Error("关草稿弹窗必须是【可选】的:大多数时候并没有草稿,不可选会让流程每次都失败在这")
			}
		}
		if s.Val == "发布" && s.By == "desc" {
			publishAt = i
		}
		if s.Val == "去编辑" {
			t.Error("绝不能点「去编辑」—— 那会进入【上一条】未完成的笔记,后面所有步骤都作用在旧内容上")
		}
	}
	if draftAt < 0 {
		t.Fatal("模板缺少「关掉草稿弹窗」这一步,有草稿时流程会卡在首页")
	}
	if publishAt >= 0 && draftAt > publishAt {
		t.Errorf("关草稿弹窗(第 %d 步)必须排在点发布(第 %d 步)【之前】,否则弹窗挡着根本点不到+号", draftAt+1, publishAt+1)
	}
}

// 每条内置模板都必须带【平台 + 意图】。
//
// 这两个字段是派发时挑流程的唯一查询键(dispatch.resolveFlow)。少了它们,
// 模板照样能入库、能在列表里看见、手动指定名字也能跑 —— 只有"挑素材点发布"
// 这条路会静默失败,报"流程库里没有【xhs · 图文】这条流程"。
// 加模板时最容易漏的就是这两个字段,让测试来管。
func TestBuiltinTemplatesHavePlatformAndIntent(t *testing.T) {
	entries, err := os.ReadDir("templates")
	if err != nil {
		t.Fatalf("模板目录读不到: %v", err)
	}
	seen := 0
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		b, err := os.ReadFile("templates/" + e.Name())
		if err != nil {
			t.Errorf("%s 读不到: %v", e.Name(), err)
			continue
		}
		var f Flow
		if err := json.Unmarshal(b, &f); err != nil {
			t.Errorf("%s 解析失败: %v", e.Name(), err)
			continue
		}
		seen++
		if f.Platform == "" || f.Intent == "" {
			t.Errorf("%s 缺少平台/意图(平台=%q 意图=%q)—— 挑素材发布时按这两个键查不到它",
				e.Name(), f.Platform, f.Intent)
		}
	}
	if seen == 0 {
		t.Fatal("一条模板都没读到 —— 目录空了还是后缀变了?")
	}
}
