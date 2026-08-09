package brain

import "testing"

// 解析器顶替了 function calling —— 它漏一个格式,那一步就白跑几十秒。
// 这里覆盖模型真实会吐出来的各种噪声。
func TestParseModelAction(t *testing.T) {
	cases := []struct {
		name string
		out  string
		tool string         // 期望映射到的 MCP 工具("" = 期望 Done 或 Takeover)
		args map[string]any // 只校验列出的键
		done bool
		take bool
	}{
		{
			name: "标准格式",
			out:  `<think>当前在发现页,14 号是第一条笔记</think><answer>do(action="Tap", element=14)</answer>`,
			tool: "tap_element", args: map[string]any{"i": 14},
		},
		{
			name: "Launch 中文 App 名",
			out:  `<think>先打开</think><answer>do(action="Launch", app="小红书")</answer>`,
			tool: "launch_app", args: map[string]any{"name": "小红书"},
		},
		{
			name: "缺 </answer>(被 max_tokens 切断)",
			out:  `<think>想好了</think><answer>do(action="Tap", element=3)`,
			tool: "tap_element", args: map[string]any{"i": 3},
		},
		{
			name: "完全没有标签 —— 动作写对了就该认",
			out:  `我打算点第一个。do(action="Tap", element=7)`,
			tool: "tap_element", args: map[string]any{"i": 7},
		},
		{
			name: "套了 markdown 代码块",
			out:  "<think>思考</think><answer>```\ndo(action=\"Home\")\n```</answer>",
			tool: "press_key", args: map[string]any{"key": 3},
		},
		{
			name: "单引号 + 动作名小写下划线",
			out:  `<answer>do(action='long_press', element=5)</answer>`,
			tool: "long_press_element", args: map[string]any{"i": 5},
		},
		{
			name: "Open-AutoGLM 的千分制坐标也要收(999→1.0)",
			out:  `<answer>do(action="Tap", element=[999, 0])</answer>`,
			tool: "tap", args: map[string]any{"x": 1.0, "y": 0.0},
		},
		{
			name: "Type 带中文和标点",
			out:  `<answer>do(action="Type", text="你好,世界!")</answer>`,
			tool: "input_text", args: map[string]any{"text": "你好,世界!"},
		},
		{
			// 参数名必须是 x/y/x2/y2 —— 曾经写成 x1/y1,工具层报"缺少必填参数 x",
			// 而模型看不懂这个错(它没写过参数名),只会原样重试到步数耗尽。
			name: "Swipe 方向(up=看下面的内容)",
			out:  `<answer>do(action="Swipe", direction="up")</answer>`,
			tool: "swipe",
			args: map[string]any{"x": 0.5, "y": 0.7, "x2": 0.5, "y2": 0.3},
		},
		{
			name: "Back",
			out:  `<answer>do(action="Back")</answer>`,
			tool: "press_key", args: map[string]any{"key": 4},
		},
		{
			name: "Wait 走本地等待,不下发设备",
			out:  `<answer>do(action="Wait")</answer>`,
			tool: waitTool,
		},
		{
			name: "finish 收尾",
			out:  `<think>已经进详情页了</think><answer>finish(message="已浏览一个帖子")</answer>`,
			done: true,
		},
		{
			name: "Take_over 交还人工",
			out:  `<answer>do(action="Take_over", message="需要手动登录")</answer>`,
			take: true,
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			p, err := parseModelAction(c.out)
			if err != nil {
				t.Fatalf("解析失败: %v", err)
			}
			act, err := p.toAction()
			if err != nil {
				t.Fatalf("映射动作失败: %v", err)
			}
			if act.Done != c.done {
				t.Errorf("Done = %v, 期望 %v", act.Done, c.done)
			}
			if act.Takeover != c.take {
				t.Errorf("Takeover = %v, 期望 %v", act.Takeover, c.take)
			}
			if c.tool != "" && act.Tool != c.tool {
				t.Errorf("Tool = %q, 期望 %q", act.Tool, c.tool)
			}
			for k, want := range c.args {
				got, ok := act.Args[k]
				if !ok {
					t.Errorf("缺少参数 %q(实际 %v)", k, act.Args)
					continue
				}
				if !sameVal(got, want) {
					t.Errorf("参数 %q = %#v, 期望 %#v", k, got, want)
				}
			}
		})
	}
}

// 参数不对时必须报出"哪里不对",而不是笼统地说没产出动作 ——
// 这句话会经 LastReflection 直达下一轮的决策者。
func TestParseModelActionErrors(t *testing.T) {
	for _, c := range []struct{ name, out string }{
		{"没有任何动作调用", `<think>我觉得应该点第一个帖子</think><answer>点第一个</answer>`},
		{"do 缺 action", `<answer>do(element=3)</answer>`},
	} {
		if _, err := parseModelAction(c.out); err == nil {
			t.Errorf("%s: 期望报错,却解析成功了", c.name)
		}
	}

	for _, c := range []struct{ name, out string }{
		{"Launch 缺 app", `<answer>do(action="Launch")</answer>`},
		{"Tap 缺 element", `<answer>do(action="Tap")</answer>`},
		{"Type 缺 text", `<answer>do(action="Type")</answer>`},
		{"Swipe 缺方向", `<answer>do(action="Swipe")</answer>`},
		{"编号从 1 开始", `<answer>do(action="Tap", element=0)</answer>`},
		{"不认识的动作", `<answer>do(action="Teleport", to="月球")</answer>`},
	} {
		p, err := parseModelAction(c.out)
		if err != nil {
			t.Errorf("%s: 不该在解析阶段失败: %v", c.name, err)
			continue
		}
		if _, err := p.toAction(); err == nil {
			t.Errorf("%s: 期望映射时报错,却成功了", c.name)
		}
	}
}

// 思考内容要留下来 —— 它是日志里"模型为什么这么做"的唯一来源。
func TestParseKeepsThink(t *testing.T) {
	p, err := parseModelAction(`<think>14 号是第一条笔记</think><answer>do(action="Tap", element=14)</answer>`)
	if err != nil {
		t.Fatal(err)
	}
	if p.Think != "14 号是第一条笔记" {
		t.Errorf("Think = %q", p.Think)
	}
	act, _ := p.toAction()
	if act.Reason != "14 号是第一条笔记" {
		t.Errorf("Reason = %q,思考没带进动作", act.Reason)
	}
}

// 提示词里写了、代码却不认的动作 = 模型照做就必然失败,而且日志只会说"不认识的动作"。
// 这两边(给模型看的动作表 / 能执行的映射)必须永远对得上。
func TestActionSpaceAllExecutable(t *testing.T) {
	// 每个动作配一份最简合法参数,只为验证动作名认得出、能落到工具上
	sample := map[string]string{
		"Launch":     `do(action="Launch", app="小红书")`,
		"Tap":        `do(action="Tap", element=1)`,
		"Type":       `do(action="Type", text="x")`,
		"Swipe":      `do(action="Swipe", direction="up")`,
		"Long Press": `do(action="Long Press", element=1)`,
		"Back":       `do(action="Back")`,
		"Home":       `do(action="Home")`,
		"Wait":       `do(action="Wait")`,
		"Take_over":  `do(action="Take_over", message="需要登录")`,
	}
	for _, a := range actionSpace {
		call, ok := sample[a.Name]
		if !ok {
			t.Errorf("动作 %q 写进了提示词,但这里没有对应样例 —— 新增动作要一并补测", a.Name)
			continue
		}
		p, err := parseModelAction("<answer>" + call + "</answer>")
		if err != nil {
			t.Errorf("动作 %q 解析失败: %v", a.Name, err)
			continue
		}
		if _, err := p.toAction(); err != nil {
			t.Errorf("动作 %q 提示词里有、却执行不了: %v", a.Name, err)
		}
	}
	// 提示词里必须真的把这些动作都写出来,否则模型根本不知道能用
	prompt := buildActionPrompt()
	for _, a := range actionSpace {
		if !contains(prompt, a.Name) {
			t.Errorf("动作 %q 没出现在系统提示词里", a.Name)
		}
	}
	for _, must := range []string{"<think>", "<answer>", "finish("} {
		if !contains(prompt, must) {
			t.Errorf("系统提示词缺少格式约定 %q", must)
		}
	}
}

// 映射出的参数名必须和 MCP 工具真实收的对得上。
//
// 名字错了在编译期、单测里都看不出来 —— 只有真机上工具层回一句"缺少必填参数 x",
// 而那句话模型读不懂(参数名不是它写的),于是原样重试到步数耗尽。swipe 就这么栽过。
// 这张表照 server/mcp/tools.go 的 mcp.Required() 抄,那边改了这边必须跟着改。
func TestActionArgNamesMatchTools(t *testing.T) {
	required := map[string][]string{
		"launch_app":         {"name"},
		"tap_element":        {"i"},
		"long_press_element": {"i"},
		"tap":                {"x", "y"},
		"long_press":         {"x", "y"},
		"swipe":              {"x", "y", "x2", "y2"},
		"input_text":         {"text"},
		"press_key":          {"key"},
		"open_url":           {"url"},
	}
	calls := []string{
		`do(action="Launch", app="小红书")`,
		`do(action="Tap", element=1)`,
		`do(action="Tap", element=[500,500])`,
		`do(action="Long Press", element=1)`,
		`do(action="Long Press", element=[500,500])`,
		`do(action="Type", text="x")`,
		`do(action="Swipe", direction="down")`,
		`do(action="Back")`,
		`do(action="Home")`,
	}
	for _, call := range calls {
		p, err := parseModelAction("<answer>" + call + "</answer>")
		if err != nil {
			t.Errorf("%s: 解析失败 %v", call, err)
			continue
		}
		act, err := p.toAction()
		if err != nil {
			t.Errorf("%s: 映射失败 %v", call, err)
			continue
		}
		need, ok := required[act.Tool]
		if !ok {
			t.Errorf("%s → 工具 %q 不在必填参数表里 —— 新增映射目标要一并登记", call, act.Tool)
			continue
		}
		for _, k := range need {
			if _, has := act.Args[k]; !has {
				t.Errorf("%s → %s 缺少必填参数 %q(实际给了 %v)", call, act.Tool, k, keysOf(act.Args))
			}
		}
	}
}

func keysOf(m map[string]any) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	return out
}

func contains(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}

func sameVal(got, want any) bool {
	switch w := want.(type) {
	case int:
		if g, ok := got.(int); ok {
			return g == w
		}
		if g, ok := got.(float64); ok {
			return int(g) == w
		}
	case float64:
		if g, ok := got.(float64); ok {
			return g > w-1e-6 && g < w+1e-6
		}
	case string:
		g, ok := got.(string)
		return ok && g == w
	}
	return false
}
