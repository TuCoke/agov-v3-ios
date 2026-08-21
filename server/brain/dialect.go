package brain

import "context"

// Dialect 是"一种模型方言"的驱动 —— 拥有一整步决策:按这个模型的口味组织上下文、
// 调模型、把它的输出解析成统一的 Action。
//
// 这是接入不同模型的唯一接缝:换一个模型家族 = 加一个 Dialect 实现,
// 下游(orchestrator 循环 / MCP 工具 / 设备端 / RunResult)一行都不用改。
// 对标 MobileWorld 的 agents/registry:每个模型一份 predict,env 全共享。
//
// 现有两种方言(genericDialect / phoneDialect)本质是同一家(Open-AutoGLM 文本协议),
// 共用 parseModelAction + toAction,区别在"怎么组织上下文"。真正的新家族(如输出 JSON
// tool_call 的模型)才需要一个带自己解析的新 Dialect —— 那时也只加一个文件。
type Dialect interface {
	Name() string
	Decide(ctx context.Context, d *Decider, st *State, obs Observation) (Action, error)
}

// Resolve 按模型名挑方言。协议是模型训练时定死的固有属性,按名字认而不是加运行时开关
// —— 配错了现象是模型满嘴幻觉、极难联想到是这里设错(见 usePhoneProtocol)。
func Resolve(model string) Dialect {
	if usePhoneProtocol(model) {
		return phoneDialect{}
	}
	return genericDialect{}
}
