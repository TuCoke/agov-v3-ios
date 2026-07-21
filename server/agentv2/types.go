// Package agentv2 是服务端编排的多智能体 GUI Agent(仿 Mobile-Agent-v2:规划/决策/反思/记忆)。
// 手机只当眼睛+手:服务端要它 截图 + 控件树 → 服务端调 LLM 出动作 → 手机执行。
package agentv2

// Element 一个可交互控件(来自手机 uiacc,坐标已归一化 0..1)。
type Element struct {
	Text      string  `json:"text"`
	Desc      string  `json:"desc"`
	ID        string  `json:"id"`
	Class     string  `json:"class"`
	Clickable bool    `json:"clickable"`
	X         float64 `json:"x"`
	Y         float64 `json:"y"`
	W         float64 `json:"w"`
	H         float64 `json:"h"`
	CX        float64 `json:"cx"`
	CY        float64 `json:"cy"`
}

// Observation 一次感知:截图 + 控件列表(已编号 = 下标)。
type Observation struct {
	JPEG     []byte
	Elements []Element
}

// Action 决策出的一个动作。
type Action struct {
	Type   string  `json:"type"`   // tap|text|key|back|swipe|open_url|wait|done
	Target int     `json:"target"` // tap: 元素编号;-1 表示用下面的坐标
	X      float64 `json:"x"`
	Y      float64 `json:"y"`
	X2     float64 `json:"x2"`
	Y2     float64 `json:"y2"`
	Text   string  `json:"text"`
	Key    int     `json:"key"`
	URL    string  `json:"url"`
	Reason string  `json:"reason"`
}

// State 任务运行态(记忆/进度)。
type State struct {
	Task       string
	Plan       []string // 子目标列表
	Progress   string   // 纯文本进度(压缩历史)
	Memory     []string // 关键观察项
	Correction string   // 上轮反思给的纠错提示(空=上轮 OK)
	Step       int
}
