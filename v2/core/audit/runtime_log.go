package audit

// RuntimeLog 是诊断日志，独立于必须先落库才能执行的操作审计。
// TenantID 及事件标识由可信服务端赋值，设备不能自行选择所属租户。
type RuntimeLog struct {
	TenantID string `json:"-"`
	ID       string `json:"id"`
	ActorID  string `json:"actorId,omitempty"`
	DeviceID string `json:"deviceId,omitempty"`
	At       int64  `json:"at"`
	Level    string `json:"level"`
	Text     string `json:"text"`
}
type RuntimeLogPage struct {
	Items    []RuntimeLog `json:"items"`
	BeforeAt int64        `json:"beforeAt,omitempty"`
	BeforeID string       `json:"beforeId,omitempty"`
}
