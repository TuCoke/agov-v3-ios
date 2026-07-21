package brain

// Task 一次任务:目标 + 目标设备。
type Task struct {
	Goal     string
	DeviceID string
}

// Observation 一次感知快照:截图(JPEG)+ 控件树(原始 JSON 文本)。
type Observation struct {
	JPEG   []byte
	UITree string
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
}
