package brain

import (
	"context"
	"fmt"
	"strings"
)

// 每步只调一次模型 —— 规划和反思都内化进 <think>,对齐 Open-AutoGLM。
//
// 早先是 Mobile-Agent-v2 的三角色(规划/决策/反思),每步三次模型往返。那是论文为刷准确率的
// 结构;放到真机上,实测 110 秒的任务里模型占了 105 秒,而反思那一问要传两张截图(~230KB)、
// 单次 14~182 秒,问的却是"界面变了没"—— 这件事代码比模型更清楚(见 describeEffect)。
// 于是:客观事实交给确定性判定,模型只负责"变得对不对、下一步做什么"。

// historyWindow 是 State.History 保留的最近动作条数上限,防止长跑时 prompt 无限膨胀。
const historyWindow = 8

// ---- 决策 Agent:据 已执行 + 当前屏 + 上一步效果,给出 1 个动作 ----

type Decider struct{ model ModelClient }

// deciderSys 由 actproto.go 的动作表生成 —— 动作空间与提示词永远同源,不会走散。
var deciderSys = buildActionPrompt()

// Decide 让模型决定下一步动作。
//
// 走文本动作协议(<think>/<answer> + do(...)),不用 function calling —— 理由见 actproto.go 顶部。
// 一句话:FC 让"说"和"做"互斥,推理模型经常只说不做;文本协议里两者是同一段连续输出。
func (d *Decider) Decide(ctx context.Context, st *State, obs Observation) (Action, error) {
	brief := "总目标:" + st.Task.Goal
	if obs.FgApp != "" {
		brief += "\n当前前台 App:" + obs.FgApp // 对标 AutoGLM 每步塞进 screen info 的 current_app
	}
	// 已做过什么:记的是执行结果(含被点元素的标题),这是模型判断"哪些看过了"的唯一依据
	if len(st.History) > 0 {
		brief += "\n已执行(最近在后):\n" + strings.Join(st.History, "\n")
	}
	if st.LastResult != "" {
		// 查询类结果就是决策依据,必须让模型看到,否则它会反复重查
		brief += "\n上一步「" + st.LastAction + "」的返回:" + truncate(st.LastResult, 2000)
	}
	if st.LastEffect != "" {
		brief += "\n" + st.LastEffect
	}
	// 元素清单是点击的依据,必须给全 —— 截断了就等于让模型在看不见的选项里挑。
	if obs.Elems != "" && obs.Elems != "[]" {
		brief += "\n当前可操作元素(要点哪个就写它的 i):\n" + obs.Elems
	} else {
		// 清单为空说明控件树读不到东西(纯图形界面/游戏/被应用屏蔽),这时原始控件树也没用,
		// 但要明确告诉模型"不是忘了给",否则它会反复找清单。
		brief += "\n当前可操作元素:(空 —— 读不到可点控件,可以 Swipe 换一屏再看)" +
			"\n控件树(截断):" + truncate(obs.UITree, 4000)
	}

	parts := []any{TextPart(brief)}
	if len(obs.JPEG) > 0 {
		parts = append(parts, ImagePart(jpegDataURL(obs.JPEG))) // 多模态:让模型"看"屏幕
	}
	// 不传 tools:动作空间写在系统提示词里,模型用文本表达动作。
	//
	// MaxTokens 给到 4000 是文本协议带来的新约束:用 FC 时 tool_calls 是独立字段,
	// 思考再长也不影响;现在 <answer> 就在正文里,推理模型一多想就把它挤出额度 ——
	// 真机上遇到锁屏这种意外时思考变长,<answer> 直接被截断,整步作废。
	msgs := []Msg{{Role: "system", Content: deciderSys}, {Role: "user", Content: parts}}
	msg, err := d.model.Chat(ctx, msgs, nil, ChatOpts{MaxTokens: 4000})
	if err != nil {
		return Action{}, err
	}

	out := asText(msg.Content)
	// 推理模型可能把整段(含 <answer>)放进 reasoning_content 而让 content 空着。
	// 只看 content 会把一次本来成功的决策判成"没产出动作"。
	if strings.TrimSpace(out) == "" {
		out = msg.Reasoning
	}

	p, perr := parseModelAction(out)
	if perr != nil {
		if msg.FinishReason == "length" {
			// 被截断和"模型没给动作"要分开:前者该缩输入/加额度,后者是模型自己的问题。
			return Action{Reason: "(输出被 max_tokens 截断,动作没写完)" + truncate(out, 300)}, nil
		}
		return Action{Reason: fmt.Sprintf("(%v)%s", perr, truncate(out, 300))}, nil
	}

	act, aerr := p.toAction()
	if aerr != nil {
		// 动作解析出来了但参数不对(缺 app、编号非法…)。把具体哪里不对带回去,
		// 下一轮经 LastReflection 直达决策者 —— 比笼统的"没产出动作"有用得多。
		return Action{Reason: fmt.Sprintf("(%v)", aerr)}, nil
	}
	return act, nil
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
