package flows

import (
	"encoding/json"
	"os"
	"strconv"
	"testing"
)

const xianyuTpl = "templates/闲鱼发闲置.json"

// 闲鱼模板是【真机 7.28.20 逐屏探明】的产物。它是手写 JSON,
// 动作名打错、插槽占位符没填上、发布步忘了关 —— 这些都不会在编译期暴露,
// 只会在真机上表现成"跑到一半停住"或者更糟"真发出去了"。
func loadXianyu(t *testing.T) *Flow {
	t.Helper()
	b, err := os.ReadFile(xianyuTpl)
	if err != nil {
		t.Fatalf("模板读不到(入库文件,不该缺): %v", err)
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

func TestXianyuFlowParses(t *testing.T) {
	f := loadXianyu(t)
	known := map[string]bool{
		"亮屏": true, "强停App": true, "打开App": true, "点坐标": true, "滑动坐标": true,
		"按键": true, "输入": true, "输入中文": true, "找字点": true, "找字并点": true,
		"控件点": true, "控件点坐标": true, "点网格图": true, "下载文件": true, "等": true,
		"插槽": true, "清空目录": true, "按位输入": true, "等文字": true,
		"开输入法": true, "关输入法": true,
	}
	var check func(steps []Step, where string)
	check = func(steps []Step, where string) {
		for i, s := range steps {
			if !known[s.Do] {
				t.Errorf("%s第 %d 步动作 %q 引擎不认识", where, i+1, s.Do)
			}
			if s.Do == "插槽" {
				check(s.Each, "插槽「"+s.Slot+"」的")
			}
		}
	}
	check(f.Steps, "")
	if f.Platform != "xianyu" || f.Intent != "闲置" {
		t.Errorf("平台/意图是派发时的查询键,必须对上:平台=%q 意图=%q", f.Platform, f.Intent)
	}
}

// 「发布」必须默认关着。
//
// 这条比小红书那边更要紧:笔记发错了还能删,闲鱼商品一旦挂出去就公开在账号上,
// 而且会进搜索、可能真有人来问。只能靠 Off(整步跳过),不能靠「可选」——
// 可选只是"失败不中断",点得到照样发出去。
func TestXianyuPublishStepIsOffByDefault(t *testing.T) {
	f := loadXianyu(t)
	found := false
	for _, s := range f.Steps {
		if !s.Submit {
			continue
		}
		found = true
		if !s.Off {
			t.Error("提交步没有禁用 —— 派发就会真把商品挂出去")
		}
	}
	if !found {
		t.Error("模板里没有标「提交」的步骤 —— 收尾逻辑(发布/草稿/停)按这个标记找它,没有就等于安全开关失灵")
	}
}

// 插槽展开后,第 N 张图必须勾第 N 个圈。
//
// 这是闲鱼选图唯一容易错的地方:所有勾选圈的选择器完全一样(desc="选择"),
// 全靠序号区分。占位符没被替换的话,三张图会一起勾第 1 张 —— 而流程一路报成功。
func TestXianyuSlotFillsNth(t *testing.T) {
	f := loadXianyu(t)
	data := SlotData{
		"图片下载": {{"url": "http://s/a.jpg", "序": "1"}, {"url": "http://s/b.jpg", "序": "2"}, {"url": "http://s/c.jpg", "序": "3"}},
		"图片勾选": {{}, {}, {}},
	}
	steps, err := ExpandSlots(f, data)
	if err != nil {
		t.Fatalf("展开失败: %v", err)
	}
	var got []string
	for _, s := range steps {
		if s.Do == "控件点" && s.Val == "选择" {
			got = append(got, s.Nth)
		}
	}
	if len(got) != 3 {
		t.Fatalf("三张图应展开出 3 个勾选步,实际 %d 个", len(got))
	}
	for i, n := range got {
		want := strconv.Itoa(i + 1)
		if n != want {
			t.Errorf("第 %d 个勾选步的序号应是 %q,实际 %q —— 占位符没被替换,会重复勾同一张", i+1, want, n)
		}
	}
}

// 勾选必须用【精确】匹配,不能用 descContains。
//
// 相册里的视频节点是 desc="选择视频, 03:37",包含匹配会把它算进来,
// 于是「第 1 个」变成那条视频 —— 发出去的商品配着别人的视频封面。
// 这个差别在 selector_test 里用真机坐标钉过一次,这里守住模板别写错。
func TestXianyuPickUsesExactDesc(t *testing.T) {
	f := loadXianyu(t)
	for _, s := range f.Steps {
		if s.Do != "插槽" || s.Slot != "图片勾选" {
			continue
		}
		for _, e := range s.Each {
			if e.Do == "控件点" && e.By != "desc" {
				t.Errorf("勾选步用了 by=%q,必须是精确的 desc —— descContains 会把相册里的视频算进来", e.By)
			}
		}
		return
	}
	t.Error("模板里没有「图片勾选」插槽")
}

// 价格必须走「按位输入」。
//
// 闲鱼价格是 App 自带的九宫格键盘,不走系统输入法 —— 用「输入」或「输入中文」
// 一个字符都进不去,而且失败得很安静(输入法没起来,不报错)。
func TestXianyuPriceUsesDigitTap(t *testing.T) {
	f := loadXianyu(t)
	for _, s := range f.Steps {
		if s.Var == "价格" {
			if s.Do != "按位输入" {
				t.Errorf("价格用了 %q,必须是「按位输入」—— 闲鱼价格是自定义数字键盘,塞不进文本", s.Do)
			}
			return
		}
	}
	t.Error("模板里没有用到「价格」变量")
}

// 【等待判据】绝不能用会点击的动作。
//
// 这条是真机上踩出来的:模板原本用「找字点 存草稿」等图片上传完(上传完顶部
// 才从「草稿箱·N」变成「存草稿」),而「找字点」的 tap 是写死 true 的 ——
// 它把存草稿真点了下去,发布页当场关闭,后面十几步全在首页上找不到东西,
// 而且账号里【多了一条草稿】(实测 49 变 50,只能手动删掉)。
//
// 所以:凡是拿「存草稿 / 发布 / 确定」这类【按下去有后果】的文字当判据的,
// 必须用「等文字」。守住这条,别让谁改流程时又图省事换回去。
func TestXianyuWaitMarkersNeverTap(t *testing.T) {
	f := loadXianyu(t)
	// 按下去有后果的词:出现在「找字点」里就是要真点它,只有当判据时才危险。
	// 这里只挡"用它当判据"的写法 —— 提交步本来就该是找字点(而且默认禁用)。
	dangerous := map[string]bool{"存草稿": true, "草稿箱": true}
	for i, s := range f.Steps {
		if s.Do == "找字点" && dangerous[s.Val] && !s.Submit {
			t.Errorf("第 %d 步用「找字点」等 %q —— 它会真点下去。等状态请用「等文字」", i+1, s.Val)
		}
	}
}

// 输入法必须【在点输入框之前】开、输完之后关,顺序错了等于没开。
//
// 真机上的教训:切输入法会让当前已聚焦的输入框丢焦点(系统 restart input)。
// 先点框再切,键入立刻报"屏幕上没有获得焦点的输入框",重试三次全一样 ——
// 而且这个错看起来像"框没点中",很容易往定位方向排查,其实是顺序问题。
func TestXianyuImeOrder(t *testing.T) {
	f := loadXianyu(t)
	on, focus, input, off := -1, -1, -1, -1
	for i, s := range f.Steps {
		switch {
		case s.Do == "开输入法":
			on = i
		case s.Do == "关输入法":
			off = i
		case s.Do == "输入中文":
			input = i
		case s.Do == "找字点" && s.Val == "描述一下":
			focus = i
		}
	}
	if on < 0 || focus < 0 || input < 0 {
		t.Fatalf("缺步骤:开输入法=%d 点输入框=%d 输入=%d", on, focus, input)
	}
	if !(on < focus && focus < input) {
		t.Errorf("顺序必须是 开输入法(%d) → 点输入框(%d) → 输入(%d),现在不是 —— 切输入法会让已聚焦的框丢焦点", on+1, focus+1, input+1)
	}
	if off < 0 {
		t.Error("没有「关输入法」—— 机主会对着一个没有可见键盘的 ADBKeyBoard,自己打不了字")
	} else if off < input {
		t.Errorf("「关输入法」(%d) 排在输入(%d) 之前,输入会落空", off+1, input+1)
	}
}
