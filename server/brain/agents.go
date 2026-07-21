package brain

import (
	"context"
	"encoding/json"
	"strings"
)

// 三角色都只依赖 ModelClient。

// ---- 规划 Agent:把历史压成紧凑纯文本"任务进度" ----

type Planner struct{ model ModelClient }

const plannerSys = `你是安卓手机自动化任务的「规划者」。
下面的"已执行"列表里都是已确认生效的动作。请如实归纳,只输出两行:
【已完成】到目前为止真正做成了什么(基于已生效的动作,不要臆测)。
【下一步】接下来该做的一个动作方向。
若目标看起来已达成,【下一步】就写"目标已达成,可结束"。不要解释、不要给坐标。`

func (p *Planner) Update(ctx context.Context, st *State) (string, error) {
	hist := strings.Join(st.History, "\n")
	if hist == "" {
		hist = "(还没有执行任何动作)"
	}
	user := "总目标:" + st.Task.Goal + "\n已执行:\n" + hist
	msg, err := p.model.Chat(ctx, []Msg{{Role: "system", Content: plannerSys}, {Role: "user", Content: user}}, nil)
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
	if st.LastReflection != "" {
		brief += "\n注意(上一步反思):" + st.LastReflection
	}
	brief += "\n控件树(截断):" + truncate(obs.UITree, 4000)

	parts := []any{TextPart(brief)}
	if len(obs.JPEG) > 0 {
		parts = append(parts, ImagePart(jpegDataURL(obs.JPEG))) // 多模态:让模型"看"屏幕
	}
	msg, err := d.model.Chat(ctx, []Msg{{Role: "system", Content: deciderSys}, {Role: "user", Content: parts}}, all)
	if err != nil {
		return Action{}, err
	}

	// 原生 tool_calls(qwen3-vl 已确认支持)
	if len(msg.ToolCalls) > 0 {
		tc := msg.ToolCalls[0]
		var args map[string]any
		_ = json.Unmarshal([]byte(tc.Function.Arguments), &args)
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
	return Action{Reason: txt}, nil // 无可执行动作,由编排器兜底
}

// ---- 反思 Agent:比前后截图,判定 正确/无效/错误 ----

type Reflector struct{ model ModelClient }

const reflectorSys = `你是安卓手机自动化任务的「反思者」。对比"动作前"和"动作后"两张截图,判断刚执行的动作是否达到预期。
只按此格式回答:先一个词 correct / ineffective / erroneous,再跟一句简短中文原因。
- correct:界面按预期变化,动作有效。
- ineffective:界面几乎没变,动作没生效(应重试)。
- erroneous:界面变到了错误/意外的地方(应回退)。`

func (r *Reflector) Judge(ctx context.Context, act Action, before, after Observation, goal string) (Verdict, error) {
	parts := []any{TextPart("总目标:" + goal + "\n刚执行的动作:" + act.Tool)}
	if len(before.JPEG) > 0 {
		parts = append(parts, TextPart("动作前:"), ImagePart(jpegDataURL(before.JPEG)))
	}
	if len(after.JPEG) > 0 {
		parts = append(parts, TextPart("动作后:"), ImagePart(jpegDataURL(after.JPEG)))
	}
	msg, err := r.model.Chat(ctx, []Msg{{Role: "system", Content: reflectorSys}, {Role: "user", Content: parts}}, nil)
	if err != nil {
		return Verdict{Status: "correct"}, err // 反思出错时保守推进,不卡死
	}
	txt := asText(msg.Content)
	low := strings.ToLower(txt)
	status := "correct"
	if strings.Contains(low, "ineffective") {
		status = "ineffective"
	} else if strings.Contains(low, "erroneous") {
		status = "erroneous"
	}
	return Verdict{Status: status, Note: txt}, nil
}

// ---- 小工具 ----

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
