package brain

import (
	"context"
	"fmt"
	"strings"
	"unicode/utf8"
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

type Decider struct {
	model ModelClient
	// phone=true 走 autoglm-phone 的官方协议(自己看图定千分制坐标),
	// 否则走通用模型协议(给元素清单、点编号)。见 actproto.go 的 usePhoneProtocol。
	phone bool
	sys   string
	// turns 是 phone 协议的多轮对话上下文(累积)。通用协议不用它 ——
	// 那条路每步开一段新对话,历史压成文本塞进 user。详见 phoneturn.go。
	turns []Msg
}

// deciderSys 由 actproto.go 的动作表生成 —— 动作空间与提示词永远同源,不会走散。
// 仅作缺省(Decider 没指定 sys 时用),真正生效的是 Decider.sys。
var deciderSys = buildActionPrompt()

// newDecider 按配置的模型名挑协议。
//
// 在这儿定死一次、之后全程不再判断:协议是模型的固有属性,不是运行时开关。
func newDecider(cfg Config, model ModelClient) *Decider {
	phone := usePhoneProtocol(cfg.Model)
	return &Decider{model: model, phone: phone, sys: buildPromptFor(cfg.Model)}
}

func (d *Decider) sysPrompt() string {
	if d.sys != "" {
		return d.sys
	}
	return deciderSys
}

// Decide 让模型决定下一步动作。
//
// 走文本动作协议(<think>/<answer> + do(...)),不用 function calling —— 理由见 actproto.go 顶部。
// 一句话:FC 让"说"和"做"互斥,推理模型经常只说不做;文本协议里两者是同一段连续输出。
func (d *Decider) Decide(ctx context.Context, st *State, obs Observation) (Action, error) {
	// autoglm-phone 走官方的多轮上下文,和下面这套"每步一段新对话 + 文字摘要历史"
	// 是两条独立的路。混用的后果真机上见过:模型看不到自己的上一步,
	// 于是 launch → tap → launch → tap 无限震荡。详见 phoneturn.go。
	if d.phone {
		return d.decidePhone(ctx, st, obs)
	}

	brief := "总目标:" + st.Task.Goal + notesGuide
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

	// 进度清单放最后一段 —— 和 phone 那条路同一个道理:位置就是机制,
	// 把"还差几个、哪些别重复"顶到注意力最近端(见 phoneturn.go 的 notesBlock)。
	brief += notesBlock(st)

	parts := []any{TextPart(brief)}
	if len(obs.JPEG) > 0 {
		parts = append(parts, ImagePart(jpegDataURL(obs.JPEG))) // 多模态:让模型"看"屏幕
	}
	// 不传 tools:动作空间写在系统提示词里,模型用文本表达动作。
	//
	// MaxTokens 给到 4000 是文本协议带来的新约束:用 FC 时 tool_calls 是独立字段,
	// 思考再长也不影响;现在 <answer> 就在正文里,推理模型一多想就把它挤出额度 ——
	// 真机上遇到锁屏这种意外时思考变长,<answer> 直接被截断,整步作废。
	msgs := []Msg{{Role: "system", Content: d.sysPrompt()}, {Role: "user", Content: parts}}
	// Temperature 显式设 noTemp = 保持原样不传,走服务端默认。
	// 不能省:结构体零值是 0,而 0 是"确定性输出"这个有意义的取值 ——
	// 省掉的话这条通用模型路径会被悄悄改成 temperature=0,行为变了却没人改过它。
	msg, err := d.model.Chat(ctx, msgs, nil, ChatOpts{MaxTokens: 4000, Temperature: noTemp})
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

// truncate 按【字节】截断,但绝不把一个字切成两半。
//
// 原来是裸的 s[:n]:中文一个字三字节,切在中间会产生半个字,前端和日志里
// 显示成一个乱码方块。以前只出现在日志尾巴上,不太起眼;现在进度清单里全是
// 中文标题,而那份清单每一轮都要发给模型 —— 喂一个乱码字符进去毫无必要。
//
// 【仍然按字节而不是按 rune 计数】:调用点都是在控上下文预算(truncate(UITree, 4000)
// 之类),改成按字符数会让同一个数字对应的实际体积涨到三倍,悄悄撑大 prompt。
func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	// 从 n 往回退到一个字符边界上。UTF-8 的后续字节都是 10xxxxxx,退最多 3 步。
	for n > 0 && !utf8.RuneStart(s[n]) {
		n--
	}
	return s[:n] + "…"
}
