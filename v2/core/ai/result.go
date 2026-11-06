package brain

// Outcome 是一次 brain 运行结束的原因(对齐 gelab-zero 的 stop_reason)。
//
// 【为什么要它】循环有十来个出口,原来到了 manager 全被压成一个布尔 ok:
// finish("没找到,放弃") 和 finish("发布成功") 都变成"失败/成功"两选一,
// 于是"任务完成通知"会撒谎、真实成功率算不出、前端只能红绿两色。
// Outcome 把"为什么停"这个事实原样保留下来,供通知/统计/前端分类消费。
type Outcome string

const (
	OutcomeFinished       Outcome = "finished"        // act.Done:模型判定任务完成
	OutcomeLoop           Outcome = "loop"            // 原地打转被强制脱出(方案①产出,当前预留)
	OutcomeStuck          Outcome = "stuck"           // 连续无进展停止
	OutcomeMaxSteps       Outcome = "max_steps"       // 超过最大步数
	OutcomeTakeover       Outcome = "takeover"        // 需要人工接管(登录/验证码/支付)
	OutcomeCanceled       Outcome = "canceled"        // 被用户停止 / 暂停中取消
	OutcomeModelFailed    Outcome = "model_failed"    // 连续决策调用失败(网络/限流/超时)
	OutcomePerceiveFailed Outcome = "perceive_failed" // 首次感知失败
	OutcomeNoAction       Outcome = "no_action"       // 连续多步没产出可执行动作
	OutcomeCrashed        Outcome = "crashed"         // 任务 goroutine panic(已兜住)
	OutcomeSetupFailed    Outcome = "setup_failed"    // 还没进循环就失败(MCP 连接/配置)
)

// RunResult 是一次 brain 运行的结构化结果。
//
// 为什么不塞进 error:error 只能表达"失败",而"完成/被停止"不是失败、却同样
// 需要精确区分。Success 三态(nil=未知)——现在没有能可靠输出成败的模型,
// 先留 nil,等接了会输出 status 的模型、或加了校验层再填,别硬编造。
type RunResult struct {
	Outcome   Outcome // 为什么停
	Err       error   // 原始错误(finished/canceled 时为 nil)
	Steps     int     // 实际跑了几步
	Success   *bool   // 成没成:nil=未知(暂不填)
	SuccessBy string  // 判定来源:model|verify|none(暂固定 none)
	// FinalMessage 是模型 finish 动作的公开答复，可作为成果正文；不代表独立业务验收。
	FinalMessage string
	// Notes 是模型用 Note 动作记下的条目（"我做了什么/跳过了什么"）。
	//
	// 它本来就有、而且模型一直在用，但只活在运行内部的 State 里，跑完就丢 ——
	// 于是"帮我把结果记到笔记里"这类需求，用户永远看不到产物。带出来之后，
	// 调用方（ai.task / 控制台）才能把它当成结果展示或落库。
	Notes []string
}

// Human 把结果翻成给人看的一句话(日志/通知用)。
//
// 保持和改造前一致的用词:finished→"执行完成"、canceled→"已停止"
// (canceled 特判在前:它的 Err 是底层 context.Canceled,不该甩给用户);
// 其余失败类直接用原始错误——它本就是人话(如"需要人工接管: 登录")。
func (r RunResult) Human() string {
	switch r.Outcome {
	case OutcomeFinished:
		return "执行完成"
	case OutcomeCanceled:
		return "已停止"
	}
	if r.Err != nil {
		return r.Err.Error()
	}
	return string(r.Outcome)
}

// Message 返回对外展示的实际结果，状态提示仍由 Human 单独提供。
// 收尾失败时保留已有答复，但调用方必须同时检查 outcome/ok，不能据此误报成功。
func (r RunResult) Message() string {
	if r.FinalMessage != "" {
		return r.FinalMessage
	}
	return r.Human()
}

// OK 是给旧布尔通道的兼容视图:只有真正判定完成才算成功。
// 被停止 / 打转 / 超步数 / 各类失败都不是"成功"。
func (r RunResult) OK() bool { return r.Outcome == OutcomeFinished }
