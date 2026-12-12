package protocol

import "time"

type Platform string

const (
	PlatformAndroid Platform = "android"
	PlatformIOS     Platform = "ios"
)

type TransportMode string

const (
	TransportUSB   TransportMode = "usb"
	TransportLAN   TransportMode = "lan"
	TransportRelay TransportMode = "relay"
	TransportIPv4  TransportMode = "ipv4"
	TransportIPv6  TransportMode = "ipv6"
	TransportFRP   TransportMode = "frp"
	TransportCloud TransportMode = "cloud"
)

type DisplayInfo struct {
	DisplayID int    `json:"displayId"`
	Name      string `json:"name"`
	Width     int    `json:"width"`
	Height    int    `json:"height"`
	Virtual   bool   `json:"virtual"`
	AppBundle string `json:"appBundle,omitempty"`
}

type Device struct {
	ID            string        `json:"id"`
	Platform      Platform      `json:"platform"`
	Transport     TransportMode `json:"transport"`
	Endpoint      string        `json:"endpoint"`
	Token         string        `json:"token,omitempty"`
	Model         string        `json:"model"`
	OSVersion     string        `json:"osVersion,omitempty"`
	Alias         string        `json:"alias,omitempty"`
	DeviceNo      int           `json:"deviceNo,omitempty"`
	LanIP         string        `json:"lanIp,omitempty"`
	BootScript    string        `json:"bootScript,omitempty"`
	GroupID       string        `json:"groupId"`
	Tags          []string      `json:"tags,omitempty"`
	Online        bool          `json:"online"`
	Battery       int           `json:"battery"`
	Width         int           `json:"width"`
	Height        int           `json:"height"`
	Displays      []DisplayInfo `json:"displays"`
	RunningTaskID string        `json:"runningTaskId,omitempty"`
	RunningScript string        `json:"runningScript,omitempty"`
	LastSeen      time.Time     `json:"lastSeen"`
	LastError     string        `json:"lastError,omitempty"`
	// TransportMode 当前 FRP 穿透模式：xtcp（P2P 直连）/ stcp（服务器中继）。
	// 由隧道层状态回调写入，仅用于界面展示，不参与路由决策。
	TransportMode string `json:"transportMode,omitempty"`
	// TransportState 通道状态：ready / switching / reconnecting / offline。
	// 切换或重连期间前端应显示遮罩并暂停输入，避免"看起来能点、实际没反应"。
	TransportState string `json:"transportState,omitempty"`
	// InputReady 触控通道是否就绪。false 时前端禁止向该设备发送输入事件。
	InputReady bool `json:"inputReady"`
	// EndpointEpoch 端点版本号，每次实际端点变化（USB/LAN/FRP 切换）递增，
	// 供输入层识别"端点已变、需要重建触控连接"。
	EndpointEpoch int64 `json:"endpointEpoch"`
}

type DeviceGroup struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	SortOrder int    `json:"sortOrder"`
}

type WindowGeometry struct {
	DeviceID string `json:"deviceId"`
	X        int    `json:"x"`
	Y        int    `json:"y"`
	Width    int    `json:"width"`
	Height   int    `json:"height"`
	Pinned   bool   `json:"pinned"`
}

type NormalizedInput struct {
	Action    string  `json:"action"` // tap, swipe, key, text
	DisplayID int     `json:"displayId"`
	X         float64 `json:"x"`
	Y         float64 `json:"y"`
	X2        float64 `json:"x2,omitempty"`
	Y2        float64 `json:"y2,omitempty"`
	Duration  int     `json:"durationMs,omitempty"`
	Key       string  `json:"key,omitempty"` // home, back, recent, power, vol_up, vol_down, enter
	Text      string  `json:"text,omitempty"`
	JitterMs  int     `json:"jitterMs,omitempty"`
	OffsetPct float64 `json:"offsetPct,omitempty"` // e.g. 0.005 for +-0.5%
}

type SyncInputRequest struct {
	DeviceIDs []string        `json:"deviceIds"`
	Input     NormalizedInput `json:"input"`
}

type QuickActionRequest struct {
	DeviceIDs []string       `json:"deviceIds"`
	Action    string         `json:"action"` // screen_off, screen_on, clear_bg, reboot, reset_res, set_res, wifi_adb, open_url, open_dev, open_acc, proxy_set, proxy_clear
	Params    map[string]any `json:"params,omitempty"`
}

type ScriptManifest struct {
	ID          string            `json:"id"`
	Name        string            `json:"name"`
	Version     string            `json:"version"`
	Description string            `json:"description,omitempty"`
	Platforms   []string          `json:"platforms"` // android-arm64, ios-arm64
	SHA256      string            `json:"sha256"`
	Files       map[string]string `json:"files,omitempty"` // relpath -> sha256
	CreatedAt   string            `json:"createdAt"`
}

type ScriptRecord struct {
	ID           string         `json:"id"`
	Name         string         `json:"name"`
	Version      string         `json:"version"`
	Description  string         `json:"description,omitempty"`
	Platforms    []string       `json:"platforms"`
	SHA256       string         `json:"sha256"`
	FilePath     string         `json:"filePath"`
	SizeBytes    int64          `json:"sizeBytes"`
	ParamsSchema map[string]any `json:"paramsSchema,omitempty"`
	UpdatedAt    time.Time      `json:"updatedAt"`
}

type TaskRun struct {
	ID         string         `json:"id"`
	ScriptID   string         `json:"scriptId"`
	ScriptName string         `json:"scriptName"`
	Version    string         `json:"version"`
	DeviceID   string         `json:"deviceId"`
	DisplayID  int            `json:"displayId"`
	Status     string         `json:"status"` // pending, deploying, running, stopped, completed, failed
	Params     map[string]any `json:"params,omitempty"`
	ExitCode   int            `json:"exitCode"`
	Error      string         `json:"error,omitempty"`
	StartedAt  time.Time      `json:"startedAt"`
	EndedAt    *time.Time     `json:"endedAt,omitempty"`
}

type BatchTaskRequest struct {
	ScriptID     string                    `json:"scriptId"`
	DeviceIDs    []string                  `json:"deviceIds"`
	DisplayID    int                       `json:"displayId"`
	GlobalParams map[string]any            `json:"globalParams,omitempty"`
	DeviceParams map[string]map[string]any `json:"deviceParams,omitempty"`
}

type RecordStep struct {
	DelayMs int             `json:"delayMs"`
	Input   NormalizedInput `json:"input"`
}

type RecordedScript struct {
	ID        string       `json:"id"`
	Name      string       `json:"name"`
	Steps     []RecordStep `json:"steps"`
	CreatedAt time.Time    `json:"createdAt"`
}

type FileEntry struct {
	Name  string `json:"name"`
	Path  string `json:"path"`
	IsDir bool   `json:"isDir"`
	Size  int64  `json:"size"`
}

type BatchFileAssignItem struct {
	DeviceID   string `json:"deviceId"`
	LocalPath  string `json:"localPath"`
	RemotePath string `json:"remotePath"`
}

type LogEntry struct {
	Timestamp time.Time `json:"ts"`
	DeviceID  string    `json:"deviceId"`
	TaskRunID string    `json:"taskRunId,omitempty"`
	Level     string    `json:"level"` // info, warn, error
	Message   string    `json:"message"`
}

type AddIOSDeviceRequest struct {
	Host  string `json:"host"`
	Token string `json:"token,omitempty"`
	Alias string `json:"alias,omitempty"`
}

type UpdateDeviceRequest struct {
	Alias      *string  `json:"alias,omitempty"`
	GroupID    *string  `json:"groupId,omitempty"`
	DeviceNo   *int     `json:"deviceNo,omitempty"`
	LanIP      *string  `json:"lanIp,omitempty"`
	BootScript *string  `json:"bootScript,omitempty"`
	Tags       []string `json:"tags,omitempty"`
}

type SavedCommand struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Command   string `json:"command"`
	Builtin   bool   `json:"builtin,omitempty"`
	SortOrder int    `json:"sortOrder"`
}

type AppPackage struct {
	PackageName string `json:"packageName"`
	Label       string `json:"label"`
	System      bool   `json:"system"`
}

type TextDistributeItem struct {
	DeviceID string `json:"deviceId"`
	Text     string `json:"text"`
}

type ScanDeviceResult struct {
	IP       string `json:"ip"`
	Port     int    `json:"port"`
	Platform string `json:"platform"` // android | ios | adb
	Model    string `json:"model"`
	Online   bool   `json:"online"`
}

type EventEnvelope struct {
	Type    string `json:"type"` // devices.updated, log.append, task.updated, recorder.updated
	Payload any    `json:"payload"`
}
