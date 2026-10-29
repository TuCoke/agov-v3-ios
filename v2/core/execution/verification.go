package execution

// Verification 是执行结束后的独立业务核对，不覆盖原始运行状态或设备未知隔离。
// 修正核对结论时追加版本，原核对人与证据摘要始终保留。
type Verification struct {
	TenantID    string                 `json:"-"`
	RunID       string                 `json:"runId"`
	Version     int64                  `json:"version"`
	RunVersion  int64                  `json:"runVersion"`
	ActorID     string                 `json:"actorId"`
	Verdict     string                 `json:"verdict"`
	Source      string                 `json:"source"`
	RuleID      string                 `json:"ruleId,omitempty"`
	RuleVersion string                 `json:"ruleVersion,omitempty"`
	RuleDigest  string                 `json:"ruleDigest,omitempty"`
	OperationID string                 `json:"operationId,omitempty"`
	CheckID     string                 `json:"checkId,omitempty"`
	Note        string                 `json:"note"`
	Evidence    []VerificationEvidence `json:"evidence"`
	CreatedAt   int64                  `json:"createdAt"`
}

// VerificationEvidence 固定提交时的证据摘要；文件到期后仍能追溯当时引用的内容。
type VerificationEvidence struct {
	ID     string `json:"id"`
	SHA256 string `json:"sha256"`
}
