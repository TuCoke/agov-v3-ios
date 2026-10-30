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

// KernelUpgradeState 是一台设备"当前内核 vs 全局目标版本"的状态。
//
// 【为什么单独存一张表】设备注册帧里本来就带内核身份(Version/SHA256),但那只在
// 连接的 Device 对象里、重连就没了,查不到历史。目标版本是全局配置,要把两者比对结果
// 留住(尤其失败次数),才能在服务端决定"该不该自动升、是不是已经升不动了"。
type KernelUpgradeState struct {
	TenantID string `json:"-"`
	DeviceID string `json:"deviceId"`
	Arch     string `json:"arch"`
	Version  string `json:"version"` // 设备当前跑的版本
	SHA256   string `json:"sha256"`
	// State 取值:
	//   up_to_date  与目标版本一致
	//   outdated    与目标版本不一致,等待自动升级
	//   blocked     连续失败达到上限,停止自动升级,等人工介入
	//   unknown     还没配目标版本,或设备没上报内核身份
	State     string `json:"state"`
	FailCount int    `json:"failCount"`
	UpdatedAt int64  `json:"updatedAt"`
}

// 内核升级状态取值(与上面的字段注释对应)。
const (
	KernelStateUpToDate = "up_to_date"
	KernelStateOutdated = "outdated"
	KernelStateBlocked  = "blocked"
	KernelStateUnknown  = "unknown"
)

// MaxKernelAutoFailures 自动升级连续失败上限。达到后转 blocked,不再自动推 ——
// 免得一台有问题的设备被反复升级、反复进隔离,把运维淹没在告警里。
const MaxKernelAutoFailures = 3
