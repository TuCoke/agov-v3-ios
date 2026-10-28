package campaign

import (
	"autogov1/v2/core/artifact/materials"
	"strings"
	"testing"
)

// 手机上的 agent 拿 "/materials/img/x.jpg" 这种相对路径是请求不到的。
// 漏补全的表现是"下载失败",错误信息里看不出根因在地址 —— 这条钉死它。
func TestAbsURL(t *testing.T) {
	base := "http://192.168.1.5:9091"
	cases := []struct{ in, tok, want string }{
		{"/materials/img/a.jpg", "", "http://192.168.1.5:9091/materials/img/a.jpg"},
		{"materials/img/a.jpg", "", "http://192.168.1.5:9091/materials/img/a.jpg"},
		{"http://other/a.jpg", "", "http://other/a.jpg"},   // 已是绝对地址,别动
		{"https://other/a.jpg", "", "https://other/a.jpg"}, // https 同理
		{"", "", ""},
		// 带凭证:自家服务器的图要追加 ?token=,设备裸 GET 才过得了 /materials/img 鉴权
		{"/materials/img/a.jpg", "sess123", "http://192.168.1.5:9091/materials/img/a.jpg?token=sess123"},
		// 公网直链不是我们的服务器,即使给了 token 也不能带上(泄露凭证,且对方根本不认)
		{"http://other/a.jpg", "sess123", "http://other/a.jpg"},
	}
	for _, c := range cases {
		if got := absURL(c.in, base, c.tok); got != c.want {
			t.Errorf("absURL(%q, tok=%q) = %q, 期望 %q", c.in, c.tok, got, c.want)
		}
	}
	// base 末尾有斜杠也不能拼出双斜杠
	if got := absURL("/m/a.jpg", "http://h:9091/", ""); got != "http://h:9091/m/a.jpg" {
		t.Errorf("base 带尾斜杠时拼错: %q", got)
	}
}

// 一对一 = 每个号发不同内容(养号的核心诉求),配错就是几个号发了同一条。
func TestPairUpOneToOne(t *testing.T) {
	got, err := pairUp([]string{"m1", "m2"}, []string{"d1", "d2", "d3"}, "one")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("2 条素材应产生 2 份活,实际 %d", len(got))
	}
	if got[0].material != "m1" || got[0].device != "d1" ||
		got[1].material != "m2" || got[1].device != "d2" {
		t.Errorf("配对顺序不对: %+v", got)
	}
}

// 素材比设备多时必须【明确报错】,不能静默丢掉发不出去的那几条 ——
// 用户以为 5 条都发了,实际只发了 3 条,这种事后很难发现。
func TestPairUpTooManyMaterials(t *testing.T) {
	_, err := pairUp([]string{"m1", "m2", "m3"}, []string{"d1"}, "one")
	if err == nil {
		t.Fatal("素材多于设备时应报错")
	}
	if !strings.Contains(err.Error(), "3") || !strings.Contains(err.Error(), "1") {
		t.Errorf("错误信息该说清多少条对多少台: %v", err)
	}
}

func TestPairUpAll(t *testing.T) {
	got, err := pairUp([]string{"m1", "m2"}, []string{"d1", "d2"}, "all")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 4 {
		t.Fatalf("全量 2×2 应产生 4 份活,实际 %d", len(got))
	}
}

func TestPairUpUnknownMode(t *testing.T) {
	if _, err := pairUp([]string{"m"}, []string{"d"}, "随便"); err == nil {
		t.Error("未知配对方式应报错,不该默默按某种默认行为跑")
	}
}

// 空选择要拦在生成计划这一步,别等到下发时才在设备上炸。
func TestBuildPlanRejectsEmpty(t *testing.T) {
	for _, r := range []Request{
		{Flow: "", MaterialIDs: []string{"m"}, DeviceIDs: []string{"d"}},
		{Flow: "f", MaterialIDs: nil, DeviceIDs: []string{"d"}},
		{Flow: "f", MaterialIDs: []string{"m"}, DeviceIDs: nil},
	} {
		if _, err := BuildPlan(r, "http://h", ""); err == nil {
			t.Errorf("空字段应被拒绝: %+v", r)
		}
	}
}

// 多对多是主力用法:选 N 条素材发给 M 台设备,产生 N×M 份活。
// 早先「一对一」在素材多于设备时直接报错,等于把这个场景堵死了。
func TestPairUpManyToMany(t *testing.T) {
	mats := []string{"m1", "m2", "m3"}
	devs := []string{"d1", "d2"}
	got, err := pairUp(mats, devs, "each")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 6 {
		t.Fatalf("3 条 × 2 台应产生 6 份活,实际 %d", len(got))
	}
	// 同一台设备的活必须【连续排列】:执行层按这个次序取活,
	// 被别的设备隔开的话,同设备内的先后就乱了
	for i := 0; i < 3; i++ {
		if got[i].device != "d1" {
			t.Errorf("前 3 份应都是 d1 的,第 %d 份却是 %s", i+1, got[i].device)
		}
		if got[i].material != mats[i] {
			t.Errorf("d1 的第 %d 份应是 %s,实际 %s", i+1, mats[i], got[i].material)
		}
	}
	for i := 3; i < 6; i++ {
		if got[i].device != "d2" {
			t.Errorf("后 3 份应都是 d2 的,第 %d 份却是 %s", i+1, got[i].device)
		}
	}
}

// 多条素材发给一台设备(多选发布的常见形态)不该被拒绝。
func TestPairUpManyMaterialsOneDevice(t *testing.T) {
	got, err := pairUp([]string{"m1", "m2", "m3"}, []string{"d1"}, "each")
	if err != nil {
		t.Fatalf("多条素材发给一台设备应被允许: %v", err)
	}
	if len(got) != 3 {
		t.Fatalf("应产生 3 份活(排队依次发),实际 %d", len(got))
	}
}

// 相册按 date_modified 倒序显示(最新排第一格),所以下载必须【倒着来】:
// 顺着下的话素材最后一张最晚落地、占住第一格,勾「第 1 张」勾到的是它,
// 它还会成为笔记封面。真机实测 p1..p4 的时间戳递增、界面第一格是 p4。
func TestDownloadOrderIsReversed(t *testing.T) {
	m := &materials.Material{
		Title:  "三图",
		Images: []string{"/img/a.jpg", "/img/b.jpg", "/img/c.jpg"},
	}
	d := slotDataOf(m, "http://h", "")
	dl := d[SlotImageDownload]
	if len(dl) != 3 {
		t.Fatalf("应有 3 条下载,实际 %d", len(dl))
	}
	// 倒序:最后下载的必须是素材第一张(它才会排在相册第一格)
	if dl[len(dl)-1]["url"] != "http://h/img/a.jpg" {
		t.Errorf("最后下载的应是素材第一张(才能占住相册第一格),实际 %s", dl[len(dl)-1]["url"])
	}
	if dl[0]["url"] != "http://h/img/c.jpg" {
		t.Errorf("第一个下载的应是素材最后一张,实际 %s", dl[0]["url"])
	}
	// 文件名跟【素材序号】走,不跟下载顺序 —— 否则 p1.jpg 会是最后一张,排查时看错
	if dl[len(dl)-1]["序"] != "1" {
		t.Errorf("素材第一张的文件名序号应为 1,实际 %s", dl[len(dl)-1]["序"])
	}
	if dl[0]["序"] != "3" {
		t.Errorf("素材第三张的文件名序号应为 3,实际 %s", dl[0]["序"])
	}
	// 勾选条数要和图片数一致(勾选按正序,此时相册第一格已是素材第一张)
	if len(d[SlotImagePick]) != 3 {
		t.Errorf("勾选应有 3 条,实际 %d", len(d[SlotImagePick]))
	}
}

// 主图要能指定:小红书拿第一张当封面,用户不该只能靠调整上传顺序去凑。
func TestCoverGoesFirst(t *testing.T) {
	m := &materials.Material{
		Images: []string{"/img/a.jpg", "/img/b.jpg", "/img/c.jpg"},
		Cover:  2, // 指定第三张为封面
	}
	got := coverFirst(m)
	if got[0] != "/img/c.jpg" {
		t.Errorf("主图应排首位,实际 %v", got)
	}
	// 其余保持原有相对顺序
	if got[1] != "/img/a.jpg" || got[2] != "/img/b.jpg" {
		t.Errorf("其余图片顺序被打乱了: %v", got)
	}
	// 原切片不能被改坏 —— 它来自素材本体,改了会把库里的顺序也带歪
	if m.Images[0] != "/img/a.jpg" || m.Images[2] != "/img/c.jpg" {
		t.Errorf("原素材的图片顺序被就地修改了: %v", m.Images)
	}
}

func TestCoverOutOfRangeKeepsOrder(t *testing.T) {
	for _, c := range []int{0, -1, 9} {
		m := &materials.Material{Images: []string{"/a", "/b"}, Cover: c}
		got := coverFirst(m)
		if got[0] != "/a" || got[1] != "/b" {
			t.Errorf("Cover=%d 时应保持原顺序,实际 %v", c, got)
		}
	}
}

// 主图 + 倒序两条规则要能叠加:主图排首位之后,它应当【最后】下载。
func TestCoverIsDownloadedLast(t *testing.T) {
	m := &materials.Material{
		Images: []string{"/img/a.jpg", "/img/b.jpg", "/img/c.jpg"},
		Cover:  1, // b 是封面
	}
	dl := slotDataOf(m, "http://h", "")[SlotImageDownload]
	if dl[len(dl)-1]["url"] != "http://h/img/b.jpg" {
		t.Errorf("封面应最后下载(才能占住相册第一格),实际最后下的是 %s", dl[len(dl)-1]["url"])
	}
}

// 同一份素材要能喂给不同业务的流程:发布要「标题/正文」,种草要「关键词/话术」。
// 少一个别名的后果是那条流程的变量注不进去 —— 引擎不会报错,
// 只是把空串粘到搜索框里,表现为"搜了个寂寞",极难看出根因。
func TestParamsCoverBothBusinesses(t *testing.T) {
	m := &materials.Material{Title: "露营装备", Body: "学到了,感谢分享"}
	p := paramsOf(m)
	for _, k := range []string{"标题", "正文", "关键词", "话术"} {
		if _, ok := p[k]; !ok {
			t.Errorf("缺少变量别名 %q —— 用到它的流程会注入空值", k)
		}
	}
	// 别名指向同一份内容,不是各存各的
	if p["关键词"] != p["标题"] || p["话术"] != p["正文"] {
		t.Error("别名应指向同一份内容")
	}
	if p["关键词"] != "露营装备" || p["话术"] != "学到了,感谢分享" {
		t.Errorf("内容不对: %+v", p)
	}
}
