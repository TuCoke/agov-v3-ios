package execution

// EventPage 使用序号游标和固定上界，翻页期间新增事件不会挤掉正在读取的历史。
type EventPage struct {
	Items           []Event `json:"items"`
	NextSequence    int64   `json:"nextSequence"`
	ThroughSequence int64   `json:"throughSequence"`
	HasMore         bool    `json:"hasMore"`
}

type RunPage struct {
	Items    []Run  `json:"items"`
	BeforeAt int64  `json:"beforeAt"`
	BeforeID string `json:"beforeId"`
	HasMore  bool   `json:"hasMore"`
}
