package brain

import (
	"context"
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
	// dialect 决定"怎么跟这个模型说话、怎么把它的输出解析成 Action"。
	// 按模型名在 newDecider 里定死一次,之后全程不再判断。见 dialect.go。
	dialect Dialect
	sys     string
	// turns 是 autoglm-phone 协议的多轮对话上下文(累积)。通用协议不用它 ——
	// 那条路每步开一段新对话,历史压成文本塞进 user。详见 phoneturn.go。
	turns []Msg
}

// deciderSys 由 actproto.go 的动作表生成 —— 动作空间与提示词永远同源,不会走散。
// 仅作缺省(Decider 没指定 sys 时用),真正生效的是 Decider.sys。
var deciderSys = buildActionPrompt()

// newDecider 按配置的模型名挑方言。
//
// 在这儿定死一次、之后全程不再判断:协议是模型的固有属性,不是运行时开关。
func newDecider(cfg Config, model ModelClient) *Decider {
	return &Decider{model: model, sys: buildPromptFor(cfg.Model), dialect: Resolve(cfg.Model)}
}

func (d *Decider) sysPrompt() string {
	if d.sys != "" {
		return d.sys
	}
	return deciderSys
}

// Decide 让模型决定下一步动作 —— 分派给当前模型的方言(见 dialect.go)。
// 换模型家族只加一个 Dialect,这里和下游都不用动。
func (d *Decider) Decide(ctx context.Context, st *State, obs Observation) (Action, error) {
	return d.dialect.Decide(ctx, d, st, obs)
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
