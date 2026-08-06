package brain

import (
	"context"
	"encoding/json"
	"regexp"
	"strings"
)

// 三角色都只依赖 ModelClient。

// ---- 规划 Agent:把历史压成紧凑纯文本"任务进度" ----

type Planner struct{ model ModelClient }

// historyWindow 是 State.History 保留的最近动作条数上限。更早的动作已折叠进 Progress
// (滚动摘要),所以可以安全裁掉 —— 否则周期模式长跑时 prompt 会随步数无限膨胀。
const historyWindow = 8

const plannerSys = `你是安卓手机自动化任务的「规划者」。
"先前进度"是此前已归纳出的结论;"最近已执行"是在那之后新发生的、已确认生效的动作。
请在先前进度的基础上合并新动作,只输出两行:
【已完成】到目前为止真正做成了什么(合并先前进度与最近动作;不要臆测,也不要丢掉先前已完成的事)。
【下一步】接下来该做的一个动作方向。
若目标看起来已达成,【下一步】就写"目标已达成,可结束"。不要解释、不要给坐标。`

func (p *Planner) Update(ctx context.Context, st *State) (string, error) {
	hist := strings.Join(st.History, "\n")
	if hist == "" {
		hist = "(还没有执行任何动作)"
	}
	user := "总目标:" + st.Task.Goal
	if st.Progress != "" {
		user += "\n先前进度:\n" + st.Progress // 被裁掉的早期历史都靠这里承载
	}
	user += "\n最近已执行:\n" + hist
	msg, err := p.model.Chat(ctx, []Msg{{Role: "system", Content: plannerSys}, {Role: "user", Content: user}}, nil,
		ChatOpts{MaxTokens: 800}) // 只出两行,但推理模型思考也吃额度,留足
	if err != nil {
		return st.Progress, err
	}
	return asText(msg.Content), nil
}

// ---- 决策 Agent:据 进度 + 当前屏 + 反思,用 function calling 选 1 个动作 ----

type Decider struct{ model ModelClient }

const deciderSys = `你是安卓手机自动化任务的「决策者」。你能看到当前手机截图和控件树。每次只决定下一步的一个动作,并调用一个工具执行。

【选工具的优先级 —— 越靠前越精准,能用就用】
1. 要打开某个 App:一律用 launch_app(按 App 名字或包名直接拉起),绝不去桌面/应用抽屉里找图标点击。
2. 要点击界面元素:优先 ui_tap(按控件的文字/描述/ID 定位),比按坐标稳。
3. 若 ui_tap 反复点不到(见下方"上一步反思"提示无效),或界面没有可用的文字控件:改用 tap_by_vision(用一句话描述目标),让视觉模型看截图定位并点击。
4. 前面都不行,才用 tap 按截图上的归一化坐标(0..1,x=距左比例,y=距顶比例)点击(最后手段)。
5. 输入文字用 input_text;系统键用 press_key(3=主页,4=返回,187=多任务);打开网址/深链用 open_url。

【规则】
- 一次只调用一个工具,不要一次做多步。
- 总目标已达成、无需更多操作时,调用 task_done。`

// taskDoneTool 是给决策者的"收尾"工具(非 MCP 工具,由本层拦截)。
var taskDoneTool = ToolDef{
	Type: "function",
	Function: FunctionSchema{
		Name:        "task_done",
		Description: "当总目标已经达成、无需更多操作时调用,表示任务结束。",
		Parameters:  json.RawMessage(`{"type":"object","properties":{"summary":{"type":"string","description":"完成情况的简短说明"}}}`),
	},
}

func (d *Decider) Decide(ctx context.Context, st *State, obs Observation, tools []ToolDef) (Action, error) {
	all := make([]ToolDef, 0, len(tools)+1)
	all = append(all, taskDoneTool)
	all = append(all, tools...)

	brief := "总目标:" + st.Task.Goal + "\n当前进度:" + st.Progress
	if obs.FgApp != "" {
		brief += "\n当前前台 App:" + obs.FgApp // 对标 AutoGLM 每步塞进 screen info 的 current_app
	}
	if st.LastResult != "" {
		// 查询类工具(list_apps/ocr/…)的返回就是决策依据,必须让模型看到,否则它会反复重查
		brief += "\n上一步「" + st.LastAction + "」的返回:" + truncate(st.LastResult, 2000)
	}
	if st.LastReflection != "" {
		brief += "\n注意(上一步反思):" + st.LastReflection
	}
	brief += "\n控件树(截断):" + truncate(obs.UITree, 4000)

	parts := []any{TextPart(brief)}
	if len(obs.JPEG) > 0 {
		parts = append(parts, ImagePart(jpegDataURL(obs.JPEG))) // 多模态:让模型"看"屏幕
	}
	msg, err := d.model.Chat(ctx, []Msg{{Role: "system", Content: deciderSys}, {Role: "user", Content: parts}}, all,
		ChatOpts{MaxTokens: 2000}) // 思考 + tool_call 都要,给足;不够会连 tool_calls 都吐不出来
	if err != nil {
		return Action{}, err
	}

	// 原生 tool_calls(qwen3-vl 已确认支持)
	if len(msg.ToolCalls) > 0 {
		tc := msg.ToolCalls[0]
		args := parseToolArgs(tc.Function.Arguments)
		if tc.Function.Name == "task_done" {
			reason := asText(msg.Content)
			if s, _ := args["summary"].(string); s != "" {
				reason = s
			}
			return Action{Done: true, Reason: reason}, nil
		}
		return Action{Tool: tc.Function.Name, Args: args, Reason: asText(msg.Content)}, nil
	}

	// 回退:纯文本(不支持 function calling 的模型走这里)
	txt := asText(msg.Content)
	if strings.Contains(strings.ToUpper(txt), "DONE") || strings.Contains(txt, "完成") {
		return Action{Done: true, Reason: txt}, nil
	}
	// 没拿到工具调用。把原因带出去,让编排器能区分该怎么重试:
	// length = 思考把输出额度吃光了(该缩输入/加额度),其它 = 模型这轮只想说话没调工具。
	if msg.FinishReason == "length" {
		txt = "(输出被 max_tokens 截断,未能产出工具调用)" + txt
	}
	return Action{Reason: txt}, nil // 无可执行动作,由编排器重试
}

// ---- 反思 Agent:比前后截图,判定 正确/无效/错误 ----

type Reflector struct{ model ModelClient }

// verdictTool 让反思者以结构化方式回判定。status 的合法取值由 JSON Schema 的 enum
// 在协议层兜死 —— 之前是解析模型的自然语言,它吐了个拼错的 "inffective",匹配不上便
// 静默落到默认的 correct,把一次"没生效"记成了成功。枚举扩展也只需改这里,不用加匹配规则。
var verdictTool = ToolDef{
	Type: "function",
	Function: FunctionSchema{
		Name:        "report_verdict",
		Description: "报告刚执行的动作是否达到预期。",
		Parameters: json.RawMessage(`{"type":"object","properties":{
"status":{"type":"string","enum":["correct","ineffective","erroneous"],"description":"correct=界面按预期变化,动作有效;ineffective=界面几乎没变,动作没生效(应重试);erroneous=界面变到了错误/意外的地方(应回退)"},
"reason":{"type":"string","description":"一句简短中文原因"}},"required":["status","reason"]}`),
	},
}

const reflectorSys = `你是安卓手机自动化任务的「反思者」。对比"动作前"和"动作后"两张截图,并参考前台 App 的变化,
判断刚执行的动作是否达到预期,然后调用 report_verdict 回报判定。前台 App 变了通常意味着动作已生效。`

func (r *Reflector) Judge(ctx context.Context, act Action, before, after Observation, goal string) (Verdict, error) {
	head := "总目标:" + goal + "\n刚执行的动作:" + act.Tool
	if before.FgApp != "" || after.FgApp != "" {
		// 前台 App 变化是比像素对比更硬的证据 —— "打开 X"是否生效看这一行就够了
		head += "\n前台 App:动作前 " + before.FgApp + " → 动作后 " + after.FgApp
	}
	parts := []any{TextPart(head)}
	if len(before.JPEG) > 0 {
		parts = append(parts, TextPart("动作前:"), ImagePart(jpegDataURL(before.JPEG)))
	}
	if len(after.JPEG) > 0 {
		parts = append(parts, TextPart("动作后:"), ImagePart(jpegDataURL(after.JPEG)))
	}
	msg, err := r.model.Chat(ctx,
		[]Msg{{Role: "system", Content: reflectorSys}, {Role: "user", Content: parts}},
		[]ToolDef{verdictTool},
		ChatOpts{ForceTool: "report_verdict", MaxTokens: 1200})
	if err != nil {
		return Verdict{Status: "correct"}, err // 反思出错时保守推进,不卡死
	}
	if len(msg.ToolCalls) > 0 {
		var v struct {
			Status string `json:"status"`
			Reason string `json:"reason"`
		}
		if json.Unmarshal([]byte(msg.ToolCalls[0].Function.Arguments), &v) == nil && v.Status != "" {
			return Verdict{Status: v.Status, Note: v.Reason}, nil
		}
	}
	// 模型没走工具(不支持 function calling 的模型会这样):保守推进,不去猜自然语言的意思。
	// 卡死由编排器的「连续无进展」计数兜底,不靠在这里做脆弱的字符串匹配。
	return Verdict{Status: "correct", Note: asText(msg.Content)}, nil
}

// ---- 小工具 ----

// argKV 匹配 GLM 系偶发吐出的内部参数格式 <arg_key>k</arg_key><arg_value>v</arg_value>。
// 收尾标签可能缺失(被 JSON 字符串截断),所以允许匹配到串尾。
var argKV = regexp.MustCompile(`<arg_key>([\s\S]*?)</arg_key>\s*<arg_value>([\s\S]*?)(?:</arg_value>|$)`)

// parseToolArgs 解析模型给的工具入参。
//
// 正常情况是规规矩矩的 JSON。但实测 GLM-4.6V 在工具多时会退化,把后续参数吐成
// "<arg_key>name</arg_key>\n<arg_value>抖音</arg_value>" 这种内部格式,并且整段
// 混进【上一个参数的值】里 —— 直接 json.Unmarshal 只会得到一个 device_id 被污染、
// name 彻底丢失的 map,表现为"无法识别应用 \"\"",而且模型自己修不了(它纠正的是
// 内容,错的是格式),只能一路失败到连续无进展。
//
// 所以这里先按 JSON 解,再扫一遍标签对补进去,最后清掉被污染的值。
func parseToolArgs(raw string) map[string]any {
	args := map[string]any{}
	_ = json.Unmarshal([]byte(raw), &args)
	for _, m := range argKV.FindAllStringSubmatch(raw, -1) {
		k := strings.TrimSpace(m[1])
		v := strings.TrimSpace(strings.Trim(strings.TrimSpace(m[2]), `"`))
		if k != "" {
			args[k] = v
		}
	}
	// 值里还残留标签的,说明是被拼坏的那个字段,留着只会误导下游(device_id 会被编排器重新注入)
	for k, v := range args {
		if s, ok := v.(string); ok && strings.Contains(s, "<arg_key>") {
			delete(args, k)
		}
	}
	return args
}

func asText(content any) string {
	if s, ok := content.(string); ok {
		return s
	}
	return ""
}

func truncate(s string, n int) string {
	if len(s) > n {
		return s[:n] + "…"
	}
	return s
}
