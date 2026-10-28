package brain

import (
	"context"
	"strings"
	"testing"
)

// fakeModel 记下每次收到的 messages,并按脚本回话。
type fakeModel struct {
	got     [][]Msg
	replies []string
}

func (f *fakeModel) Chat(_ context.Context, msgs []Msg, _ []ToolDef, _ ...ChatOpts) (Msg, error) {
	cp := make([]Msg, len(msgs))
	copy(cp, msgs)
	f.got = append(f.got, cp)
	r := `<think>看看</think><answer>do(action="Home")</answer>`
	if len(f.replies) > 0 {
		r = f.replies[0]
		f.replies = f.replies[1:]
	}
	return Msg{Role: "assistant", Content: r}, nil
}

func imageCount(m Msg) int {
	parts, ok := m.Content.([]any)
	if !ok {
		return 0
	}
	n := 0
	for _, p := range parts {
		if mp, ok := p.(map[string]any); ok && mp["type"] == "image_url" {
			n++
		}
	}
	return n
}

// 真机上出过 launch → tap → launch → tap 无限震荡:模型看不见自己上一步做了什么。
// 根因是 assistant 的回答从没进过上下文。这里守住"它进去了"。
func TestPhoneContextCarriesAssistantHistory(t *testing.T) {
	fm := &fakeModel{replies: []string{
		`<think>先开App</think><answer>do(action="Launch", app="小红书")</answer>`,
		`<think>点搜索</think><answer>do(action="Tap", element=[935,58])</answer>`,
		`<think>输入</think><answer>do(action="Type", text="美女")</answer>`,
	}}
	d := &Decider{model: fm, dialect: phoneDialect{}, sys: buildPromptFor("autoglm-phone")}
	st := &State{Task: Task{Goal: "打开小红书搜索美女"}}
	obs := Observation{JPEG: []byte("\xff\xd8fakejpeg"), FgApp: "com.xingin.xhs"}

	for i := 0; i < 3; i++ {
		if _, err := d.Decide(context.Background(), st, obs); err != nil {
			t.Fatalf("第 %d 步失败: %v", i+1, err)
		}
	}

	last := fm.got[2] // 第 3 次请求看到的上下文
	var roles []string
	for _, m := range last {
		roles = append(roles, m.Role)
	}
	// system, user, assistant, user, assistant, user
	want := "system,user,assistant,user,assistant,user"
	if got := strings.Join(roles, ","); got != want {
		t.Errorf("上下文角色序列 = %s,期望 %s —— assistant 不入列模型就记不住自己做过什么", got, want)
	}

	// 前两轮的动作必须还在上下文里,模型才知道 App 已经开过了
	var all strings.Builder
	for _, m := range last {
		if s, ok := m.Content.(string); ok {
			all.WriteString(s)
		}
	}
	for _, must := range []string{"Launch", "Tap"} {
		if !strings.Contains(all.String(), must) {
			t.Errorf("上下文里找不到已执行的 %s —— 模型会重复执行它", must)
		}
	}
}

// 全程只有最后一条消息可以带图:官方发完就删,20K 上下文全靠这个撑住。
func TestPhoneContextKeepsOnlyLatestImage(t *testing.T) {
	fm := &fakeModel{}
	d := &Decider{model: fm, dialect: phoneDialect{}, sys: buildPromptFor("autoglm-phone")}
	st := &State{Task: Task{Goal: "测试"}}
	obs := Observation{JPEG: []byte("\xff\xd8fakejpeg"), FgApp: "com.a.b"}

	for i := 0; i < 4; i++ {
		if _, err := d.Decide(context.Background(), st, obs); err != nil {
			t.Fatal(err)
		}
	}

	last := fm.got[3]
	for i, m := range last {
		n := imageCount(m)
		isLast := i == len(last)-1
		if isLast && n != 1 {
			t.Errorf("最后一条(当前屏)应带 1 张图,实际 %d", n)
		}
		if !isLast && n != 0 {
			t.Errorf("第 %d 条(历史)还留着 %d 张图 —— 会把 20K 上下文顶穿", i, n)
		}
	}
}

// 首步带总目标,之后只报屏幕状态 —— 每轮都重申目标像是在下新指令。
func TestPhoneFirstTurnHasGoalLaterDoesNot(t *testing.T) {
	fm := &fakeModel{}
	d := &Decider{model: fm, dialect: phoneDialect{}, sys: buildPromptFor("autoglm-phone")}
	st := &State{Task: Task{Goal: "打开小红书搜索美女"}}
	obs := Observation{JPEG: []byte("\xff\xd8x"), FgApp: "com.xingin.xhs"}

	_, _ = d.Decide(context.Background(), st, obs)
	_, _ = d.Decide(context.Background(), st, obs)

	textOf := func(m Msg) string {
		parts, _ := m.Content.([]any)
		var sb strings.Builder
		for _, p := range parts {
			if mp, ok := p.(map[string]any); ok && mp["type"] == "text" {
				sb.WriteString(mp["text"].(string))
			}
		}
		return sb.String()
	}

	first := textOf(fm.got[1][1]) // 第 2 次请求里的第一条 user = 首轮
	if !strings.Contains(first, "打开小红书搜索美女") {
		t.Error("首轮 user 必须带总目标")
	}
	if !strings.Contains(first, `"current_app"`) {
		t.Error("首轮 user 必须带 screen info JSON")
	}
	later := textOf(fm.got[1][len(fm.got[1])-1]) // 最新一条 user
	if strings.Contains(later, "打开小红书搜索美女") {
		t.Error("后续轮不该重复总目标 —— 官方只发 screen info")
	}
	if !strings.Contains(later, "** Screen Info **") {
		t.Error("后续轮应为 ** Screen Info ** 格式")
	}
}

// fakeModelOpts 记下每次收到的 ChatOpts。
type fakeModelOpts struct{ opts []ChatOpts }

func (f *fakeModelOpts) Chat(_ context.Context, _ []Msg, _ []ToolDef, o ...ChatOpts) (Msg, error) {
	if len(o) > 0 {
		f.opts = append(f.opts, o[0])
	}
	return Msg{Role: "assistant", Content: `<answer>do(action="Home")</answer>`}, nil
}

// 采样参数必须和官方一致(model/client.py:20-22)。
//
// max_tokens 曾按文档写成 2048,真机撞了截断("输出被 max_tokens 截断,动作没写完");
// temperature 之前【根本没传】,走服务端默认(~0.7),同一块屏幕每次决策不同,
// 表现为忽而滑忽而点、来回打转。
func TestPhoneSamplingMatchesOfficial(t *testing.T) {
	fm := &fakeModelOpts{}
	d := &Decider{model: fm, dialect: phoneDialect{}, sys: buildPromptFor("autoglm-phone")}
	st := &State{Task: Task{Goal: "测试"}}
	if _, err := d.Decide(context.Background(), st, Observation{FgApp: "com.a"}); err != nil {
		t.Fatal(err)
	}
	got := fm.opts[0]
	if got.MaxTokens != 3000 {
		t.Errorf("max_tokens = %d,官方源码是 3000(文档写 2048 是错的,真机会截断)", got.MaxTokens)
	}
	if got.Temperature != 0 {
		t.Errorf("temperature = %v,官方是 0 —— 手机操作要确定性,不是创作", got.Temperature)
	}
	if got.TopP != 0.85 {
		t.Errorf("top_p = %v,官方是 0.85", got.TopP)
	}
}

// 通用模型那条路不能被顺手改掉:它得继续走服务端默认温度。
//
// 这个陷阱很隐蔽 —— ChatOpts.Temperature 的零值恰好是 0,而 0 是"确定性输出"
// 这个有意义的取值。调用点不显式写 noTemp,行为就被悄悄改了。
func TestGenericModelKeepsServerDefaultTemperature(t *testing.T) {
	fm := &fakeModelOpts{}
	d := &Decider{model: fm, dialect: genericDialect{}}
	st := &State{Task: Task{Goal: "测试"}}
	if _, err := d.Decide(context.Background(), st, Observation{Elems: `[{"i":1}]`}); err != nil {
		t.Fatal(err)
	}
	if got := fm.opts[0].Temperature; got >= 0 {
		t.Errorf("通用路径 temperature = %v,应为负数(=不传,用服务端默认)", got)
	}
}
