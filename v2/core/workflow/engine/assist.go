package flows

import (
	"context"
	"strings"
)

// AIAssist 是注入的【AI 兜底层】—— 确定性控件步卡住时,用视觉模型看屏幕、
// 推进一步(关掉挡路的意外弹窗,或按语义找到目标点它)。
//
// 【为什么用注入而不是让 flows 直接依赖 LLM】和 Gate、hub.TenantResolver、
// mcp.Authorize 一个路子:flows 是"确定性回放引擎",不该反向依赖模型/持久层。
// main 把它接到 vision 逻辑(见 mcp.NewFlowAssist);没接(nil)时,行为退回
// 原来的"控件找不到就报错",一行老逻辑都不变。
//
// 这层解决的是固定回放最脆的地方:App 改版控件挪位/改名、随机插屏弹窗
// (版本更新、活动、权限框)、以及 performAction 的 false-success —— 这些
// 是真机上把整条流程搞崩的主因,而它们恰恰是 AI 擅长、写死步骤搞不定的。
var Assist AIAssist

// RecordStep 在真实步骤前后写入审计，不保存步骤参数和凭据。
var RecordStep func(context.Context, string, string, int, string, string) error

// AIAssist 只有一个方法。返回 action 告诉调用方接下来怎么办:
//
//	"dismiss" —— 发现并关掉了一个与任务无关的弹窗/插屏。目标可能就在弹窗底下,
//	             调用方应【重试老办法】(可能还有下一个弹窗,所以会循环几次)。
//	"tap"     —— 按语义找到 goal 并点了。调用方【继续下一步】,由下一步自然验证到没到位。
//	""        —— 没辙(屏幕上既没无关弹窗,也没找到目标)。调用方保留原始失败。
type AIAssist interface {
	Recover(deviceID, goal string) (action string, err error)
}

// ContextAIAssist 必须在实际下发动作前调用 guard，模型分析期间的旧授权不能继续生效。
type ContextAIAssist interface {
	RecoverContext(context.Context, string, string, func() error) (string, error)
}

// aiGoal 把一步组织成给视觉模型的目标描述:值 +(可选)AI 提示。
//
// 【为什么不带「备注」】备注是写给维护者的设计说明。真机上把它一起喂过去,
// 模型读到"…这就是为什么这条流程以 OCR 为准"这种话,以为在跟人讨论方案,
// 回了一整段独白、一个 JSON 都没有,兜底当场失效。
// 要给模型的消歧信息请写「AI提示」(Hint)——它是专门为此存在的字段。
func aiGoal(s Step) string {
	g := strings.TrimSpace(s.Val)
	if h := strings.TrimSpace(s.Hint); h != "" {
		if g != "" {
			g += "。" + h
		} else {
			g = h
		}
	}
	return g
}
