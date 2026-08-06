package brain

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
}

// Action 决策 Agent 选出的一步动作。Done=true 表示判定任务完成。
type Action struct {
	Tool   string
	Args   map[string]any
	Reason string
	Done   bool
}

// Verdict 反思 Agent 的判断。
type Verdict struct {
	Status string // correct | ineffective | erroneous
	Note   string
}

// State 跨步骤的记忆/进度。
type State struct {
	Task           Task
	Progress       string   // 规划 Agent 维护的紧凑纯文本任务进度
	History        []string // 已执行动作的紧凑记录
	Memory         []string // 备注/教训
	Step           int
	LastReflection string // 上一步反思(供决策纠正)

	// 上一步工具的名字与返回内容。查询类工具(list_apps/ocr/find_image…)的返回【就是】决策依据,
	// 结果不回流给模型,它只能反复"查一次→试一次→再查一次"空转(实测踩过)。
	// 动作类工具的失败原因同理:不给它看,它无从纠正。
	LastAction string
	LastResult string
}
