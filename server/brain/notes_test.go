package brain

import (
	"context"
	"strings"
	"testing"
)

// 这几条守的是「说十个就做十个」那条链路。
//
// 现象是"帮我查看十个视频"实际做了 7 个或 13 个,或者反复看同一个。
// 根因不是提示词不好,是没有一个地方存这个数 —— 模型只能从二十来轮历史里重新数,
// 而历史里"看完了一个"和"点进去又退出来"长得一模一样。
//
// 修法是官方动作表里本来就有的 Note:模型处理完一个就记一行,程序存着,
// 每轮拼回 user 消息末尾。模型因此不需要"数",只需要"加一行"和"看一眼清单"。

// Note 必须是【真做事】的动作,带着 message 落进 State.Notes。
//
// 它原来被降级成空操作(waitTool)并且把 message 整个丢掉 —— 等于把官方留好的
// 记账通道浪费了,而"十个做成七个"缺的恰恰就是这个记账。
func TestNoteBecomesProgressEntry(t *testing.T) {
	p, err := parseModelAction(`<think>看完了</think><answer>do(action="Note", message="露营装备开箱｜完成")</answer>`)
	if err != nil {
		t.Fatal(err)
	}
	act, err := p.toAction()
	if err != nil {
		t.Fatal(err)
	}
	if act.Tool != noteTool {
		t.Fatalf("Note 应该落到 noteTool,实际是 %q —— 又被当成空操作了", act.Tool)
	}
	if got, _ := act.Args["message"].(string); got != "露营装备开箱｜完成" {
		t.Fatalf("message 丢了或被改了: %q", got)
	}
}

// 没写 message 时用思考兜底。空白条目会让清单变成一串看不懂的编号。
func TestNoteWithoutMessageFallsBackToThink(t *testing.T) {
	p, _ := parseModelAction(`<think>这条是广告,跳过</think><answer>do(action="Note")</answer>`)
	act, err := p.toAction()
	if err != nil {
		t.Fatal(err)
	}
	if got, _ := act.Args["message"].(string); got != "这条是广告,跳过" {
		t.Fatalf("message 没有用思考兜底: %q", got)
	}
}

// 清单必须出现在 user 消息的【最末尾】。
//
// 位置就是机制,不是排版偏好:官方协议首步之后不再重复总目标(靠对话历史记着),
// 二十轮之后那条目标已经埋在上下文中间,正是 lost-in-the-middle 的靶心。
// 把清单顶到最近端,才是它起作用的原因。
func TestNotesRecitedAtTheEnd(t *testing.T) {
	st := &State{
		Task:       Task{Goal: "查看十个视频"},
		Notes:      []string{"露营装备开箱｜完成", "某某｜跳过:是广告"},
		LastAction: "tap",
		LastResult: "已点击",
		LastEffect: "上一步之后界面已变化",
	}
	text := phoneUserText(st, Observation{FgApp: "com.xingin.xhs"}, false)

	if !strings.Contains(text, "露营装备开箱｜完成") || !strings.Contains(text, "跳过:是广告") {
		t.Fatalf("清单没有回灌进 user 消息:\n%s", text)
	}
	// 「已记录」这一段必须排在「上一步效果」后面 —— 否则它就不在最近端了
	iNotes := strings.Index(text, "** 已记录")
	iEffect := strings.Index(text, "上一步之后界面已变化")
	if iNotes < 0 || iNotes < iEffect {
		t.Fatalf("清单不在最末尾(notes@%d, effect@%d):\n%s", iNotes, iEffect, text)
	}
}

// 一条都没记时不要拼空段落 —— 短任务("打开小红书")没必要被这段噪声占上下文。
func TestNoNotesNoBlock(t *testing.T) {
	st := &State{Task: Task{Goal: "打开小红书"}}
	if got := notesBlock(st); got != "" {
		t.Fatalf("没记过任何条目却拼出了内容: %q", got)
	}
}

// 记账要求只在【首轮】随总目标发一次,之后每轮不再重复。
//
// 官方协议就是这么分的(首步带目标,之后只发屏幕状态),每轮重申等于在下新指令;
// 而"还差几个"靠每轮回灌的清单本身就够了。
func TestNotesGuideOnlyOnFirstTurn(t *testing.T) {
	st := &State{Task: Task{Goal: "查看十个视频"}}
	obs := Observation{FgApp: "com.xingin.xhs"}

	first := phoneUserText(st, obs, true)
	if !strings.Contains(first, "任务里带数量就必须记账") {
		t.Fatal("首轮没有随目标带上记账要求")
	}
	if later := phoneUserText(st, obs, false); strings.Contains(later, "任务里带数量就必须记账") {
		t.Fatal("记账要求在后续每一轮都重发了 —— 官方协议首步之后不重申任务要求")
	}
}

// 记账要求必须同时覆盖两种形态:【N 个不同对象】和【同一个动作 N 次】。
//
// 这条是真机踩出来的:第一版只说"要处理多个条目的任务",于是"滑动 10 次"
// 模型一条也不记 —— 滑一下不像"一个条目" —— 继续在心里数,连着四步都输出
// 「我已经完成了6次滑动,还需要4次」,swipe 参数一模一样,永远停在 6。
//
// 所以触发条件是【目标里带数量】,不是【是不是条目】。措辞一旦改窄就会复发,
// 而复发的样子(模型在心里数)从代码上完全看不出来,只能在真机日志里发现。
func TestNotesGuideCoversRepeatedActions(t *testing.T) {
	for _, must := range []string{
		"N 次",       // 同一个动作重复 N 次也要记
		"N 个",       // N 个不同对象
		"滑动 10 次",  // 明确给一个"重复同一动作"的例子
		"不要自己在心里数", // 直接堵掉模型的默认行为
	} {
		if !strings.Contains(notesGuide, must) {
			t.Errorf("记账要求里缺少 %q —— 少了它,%s", must,
				"「滑动 N 次」这类任务会退回模型自己数,而它数不准")
		}
	}
}

// 端到端:模型记两条,两条都要进 State.Notes,并且【下一轮它自己看得见】。
//
// 看得见是关键 —— 看不见的话模型下一轮又滑到同一个东西前面再纠结一遍,
// 而那正是我们已经在打补丁的"原地打转"。
func TestNotesVisibleInNextTurn(t *testing.T) {
	fm := &fakeModel{replies: []string{
		`<think>看完第一个</think><answer>do(action="Note", message="露营装备开箱｜完成")</answer>`,
		`<think>这条是广告</think><answer>do(action="Note", message="某某｜跳过:是广告")</answer>`,
		`<think>继续找</think><answer>do(action="Swipe", direction="up")</answer>`,
	}}
	d := &Decider{model: fm, dialect: phoneDialect{}, sys: buildPromptFor("autoglm-phone")}
	st := &State{Task: Task{Goal: "查看十个视频"}}
	obs := Observation{JPEG: []byte("\xff\xd8fakejpeg"), FgApp: "com.xingin.xhs"}

	for i := 0; i < 3; i++ {
		act, err := d.Decide(context.Background(), st, obs)
		if err != nil {
			t.Fatalf("第 %d 步: %v", i+1, err)
		}
		// 编排器那边做的记账,这里手工模拟一下(Decider 不碰 State.Notes)
		if act.Tool == noteTool {
			st.Notes = append(st.Notes, act.Args["message"].(string))
		}
	}

	if len(st.Notes) != 2 {
		t.Fatalf("应该记下 2 条,实际 %d 条: %v", len(st.Notes), st.Notes)
	}
	// 第 3 次请求里,模型看到的最后一条 user 消息应当带着这 2 条。
	// user 消息的 Content 是分片数组(图+文),图在发完后被摘掉,这里把文字拼出来。
	var userText string
	for _, m := range fm.got[2] {
		if m.Role != "user" {
			continue
		}
		parts, ok := m.Content.([]any)
		if !ok {
			userText = asText(m.Content)
			continue
		}
		var sb strings.Builder
		for _, p := range parts {
			if mp, ok := p.(map[string]any); ok {
				if s, ok := mp["text"].(string); ok {
					sb.WriteString(s)
				}
			}
		}
		userText = sb.String()
	}
	if !strings.Contains(userText, "露营装备开箱") {
		t.Fatalf("下一轮模型看不见自己记过的条目:\n%s", userText)
	}
}
