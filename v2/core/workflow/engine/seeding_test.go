package flows

import (
	"encoding/json"
	"os"
	"testing"
)

const seedTpl = "../../../business/workflows/templates/小红书种草.json"

// 种草流程是【纯 JSON】写出来的 —— 加这个业务没有改引擎,
// 只用了已有动作 + 通用能力(概率/随机等待)。这条测试同时确认两件事:
// 模板能被引擎吃下,以及它确实没依赖任何新动作。
func TestSeedingFlowUsesOnlyExistingActions(t *testing.T) {
	b, err := os.ReadFile(seedTpl)
	if err != nil {
		t.Fatalf("模板读不到(它是入库文件): %v", err)
	}
	var f Flow
	if err := json.Unmarshal(b, &f); err != nil {
		t.Fatalf("解析失败: %v", err)
	}
	if len(f.Steps) == 0 {
		t.Fatal("步骤为空 —— 中文 key 对不上")
	}
	// 这份清单是【发布流程就已经有的动作】。种草如果用到清单外的东西,
	// 说明"加业务只加 JSON"这个约定破了,应该先问为什么。
	existing := map[string]bool{
		"亮屏": true, "强停App": true, "打开App": true, "点坐标": true, "滑动坐标": true,
		"按键": true, "输入": true, "输入中文": true, "找字点": true, "找字并点": true,
		"控件点": true, "控件点坐标": true, "点网格图": true, "下载文件": true, "等": true,
		"插槽": true, "清空目录": true,
	}
	for i, s := range f.Steps {
		if !existing[s.Do] {
			t.Errorf("第 %d 步用了新动作 %q —— 种草应该纯 JSON 表达,不该逼引擎加动作", i+1, s.Do)
		}
	}
}

// 互动必须带概率:见帖就赞、逢帖必评不是真人行为,
// 几十台设备做出完全一样的动作组合更是明摆着。
func TestSeedingActionsAreProbabilistic(t *testing.T) {
	b, _ := os.ReadFile(seedTpl)
	var f Flow
	if json.Unmarshal(b, &f) != nil {
		t.Skip("模板读不到")
	}
	var like, comment *Step
	for i := range f.Steps {
		s := &f.Steps[i]
		if s.Do == "点坐标" && s.Y > 0.9 { // 底部互动栏
			like = s
		}
		if s.Val == "说点什么..." {
			comment = s
		}
	}
	if like == nil {
		t.Fatal("模板里没有点赞步骤")
	}
	if like.Prob <= 0 || like.Prob >= 1 {
		t.Errorf("点赞必须带概率(当前 %v):每条都赞不像真人", like.Prob)
	}
	if comment == nil {
		t.Fatal("模板里没有评论步骤")
	}
	if comment.Prob <= 0 || comment.Prob >= 1 {
		t.Errorf("评论必须带概率(当前 %v)", comment.Prob)
	}
	// 评论应当比点赞少得多 —— 真人刷到帖子随手点赞很常见,逐条留言极少
	if comment.Prob >= like.Prob {
		t.Errorf("评论概率(%v)不该高于点赞(%v):真人是赞多评少", comment.Prob, like.Prob)
	}
}

// 停顿要随机。固定节奏会让几十台设备时序完全同步,
// 那比任何单点技术特征都更容易被聚类识别。
func TestSeedingWaitsAreRandomized(t *testing.T) {
	b, _ := os.ReadFile(seedTpl)
	var f Flow
	if json.Unmarshal(b, &f) != nil {
		t.Skip("模板读不到")
	}
	total, ranged := 0, 0
	for _, s := range f.Steps {
		if s.Do == "等" {
			total++
			if s.SecMax > s.Sec {
				ranged++
			}
		}
	}
	if total == 0 {
		t.Fatal("模板里没有等待步骤")
	}
	// 不要求全部随机(个别短等待固定也无妨),但大头必须是随机区间
	if ranged*2 < total {
		t.Errorf("%d 个等待里只有 %d 个是随机区间 —— 固定节奏会让多台设备时序同步", total, ranged)
	}
}

// 评论入口不能退回 performAction:那个 TextView 自身 clickable=false,
// performAction 会一路爬到底部整条栏,返回 true 但根本没打开评论框 ——
// 又一次"报成功却没生效"。
//
// 【这条测试的理由变过一次】原来查的是"动作名必须是控件点坐标",因为当时
// 「控件点」走 performAction、「控件点坐标」走坐标点,两者是两种行为。
// 现在两个动作名等价(都默认坐标点,见 replay.go),真正要防的就只剩
// 显式写 点法="动作" 把它退回去。
func TestSeedingCommentDoesNotUseActionHit(t *testing.T) {
	b, _ := os.ReadFile(seedTpl)
	var f Flow
	if json.Unmarshal(b, &f) != nil {
		t.Skip("模板读不到")
	}
	for _, s := range f.Steps {
		if s.Val == "说点什么..." && IsActionHit(s.Hit) {
			t.Errorf("评论入口写了 点法=%q —— 该 TextView 不可点,performAction 会爬到父容器并假装成功", s.Hit)
		}
	}
}
