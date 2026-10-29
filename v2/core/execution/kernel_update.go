package execution

// KernelUpdate 保存升级的独立核对结果；收到下载/安装 ACK 不能直接标记 verified。
type KernelUpdate struct {
	TenantID         string `json:"-"`
	RunID            string `json:"runId"`
	DeviceID         string `json:"deviceId"`
	OldSession       string `json:"oldSession"`
	Version          string `json:"version"`
	Arch             string `json:"arch"`
	SHA256           string `json:"sha256"`
	State            string `json:"state"`
	ConfirmedSession string `json:"confirmedSession,omitempty"`
	StartedAt        int64  `json:"startedAt"`
	UpdatedAt        int64  `json:"updatedAt"`
}
