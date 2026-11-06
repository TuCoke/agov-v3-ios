package brain

import "autogov1/v2/core/workflow/engine"

// Task 一次任务:目标 + 目标设备。
type Task struct {
	Goal     string
	DeviceID string
}

// Observation 一次感知快照:截图(JPEG)+ 控件树(原始 JSON 文本)+ 当前前台应用。
type Observation struct {
	JPEG   []byte
	UITree string
	FgApp  string // 当前前台应用包名(每步实时查):判断"在哪个 App",并客观验收"打开 X"类目标
	// Elems 是本步的可操作元素清单(带编号,Set-of-Mark)。
	//
	// 它是【感知】而不是模型要主动调的工具 —— 对标 Mobile-Agent-v2 的 visual perception
	// module、UI-TARS 的每步重新感知。当成工具会有两笔代价:白占一步,以及清单产出与使用
	// 之间隔着一整轮模型思考(实测 114 秒)从而失效。每步随感知一起给,这两个问题都不存在。
	Elems string
}

// Action 决策 Agent 选出的一步动作。Done=true 表示判定任务完成。
type Action struct {
	Tool   string
	Args   map[string]any
	Reason string
	Done   bool
	// FinalMessage 只接收 finish(message=...) 的公开答复，不使用思考内容兜底。
	FinalMessage string
	// Takeover:遇到登录/验证码/支付这类只能由人来做的事,交还给用户而不是硬闯。
	// 对标 Open-AutoGLM 的 Take_over —— 成熟方案都留了这条退路,
	// 没有它模型只会在登录页上反复空转到步数耗尽。
	Takeover bool
}

// State 跨步骤的记忆/进度。
type State struct {
	Task Task
	// History 是已执行动作的紧凑记录,记的是【执行结果】而不是模型的打算 ——
	// tap_element 的返回带着被点元素的标题,模型的想法只会说"我要点第一个"。
	// 这就是它的记忆:没有它,"浏览几个视频"会退化成反复进出同一个。
	History []string
	Step    int
	// LastEffect 上一步动作之后界面变没变(确定性判定,见 describeEffect)。
	// 顶替了原来独立反思 Agent 的产物 —— 那一问要传两张截图、实测 14~182 秒,
	// 而"变没变"本就是代码能确定的事实。
	LastEffect string

	// 上一步工具的名字与返回内容。查询类工具(list_apps/ocr/find_image…)的返回【就是】决策依据,
	// 结果不回流给模型,它只能反复"查一次→试一次→再查一次"空转(实测踩过)。
	// 动作类工具的失败原因同理:不给它看,它无从纠正。
	LastAction string
	LastResult string

	// Notes 是模型用 Note 动作自己记下的进度条目(做完的、跳过的都记),
	// 每轮原样拼回 user 消息末尾(见 phoneturn.go / agents.go)。
	//
	// 【是模型写的,不是程序判的】。"这算不算完成一个"要看懂屏幕,那是模型的事;
	// 程序只负责三件:存下来、每轮放回上下文末端、数一下几行。
	// 反过来让程序去猜(按坐标反查点了什么、文字够长才算一条),就得写一堆
	// 只对某个 App 成立的启发式,换个 App 就废。
	//
	// 和 History 的分工:History 是"我做过哪些动作"(含滑动、返回、失败),是过程;
	// Notes 是"我完成了哪些条目",是结果。混在一起模型还得自己筛一遍。
	Notes []string

	// Trace 是这一趟【成功执行】过的动作实录(Note 除外),供任务跑通后编译成语义 flow
	// (B:AI 学一遍→自动写成可复用流程,见 flows.Compile)。每步带动作前的控件树,用来
	// 把坐标点反查成控件。只在成功那一步追加;失败步不进(学出来的不该带走不通的路)。
	Trace []flows.TraceStep
}
