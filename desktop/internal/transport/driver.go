package transport

import (
	"context"
	"io"

	"autogov.dev/agov-cloud/desktop/internal/transport/adb"
	"autogov.dev/agov-cloud/shared/protocol"
)

// DeviceDriver is the minimal duck-typed contract every platform driver must satisfy.
// DeviceDriver 是所有平台驱动必须满足的最小鸭子类型基础接口。
// Adding a new platform (e.g. HarmonyOS, CloudPhone) only requires implementing this
// interface plus any optional capability interfaces below and calling RegisterDriver().
// 新增平台（如鸿蒙、云手机）只需实现此接口及下方按需可选的能力接口，并调用 RegisterDriver() 注册即可。
type DeviceDriver interface {
	Platform() protocol.Platform
	Screenshot(ctx context.Context, dev *protocol.Device, displayID int) ([]byte, string, error)
	SendInput(ctx context.Context, dev *protocol.Device, in protocol.NormalizedInput) error
	QuickAction(ctx context.Context, dev *protocol.Device, action string, params map[string]any) error
	RunShell(ctx context.Context, dev *protocol.Device, command string) (string, error)
}

// AppDriver is an optional capability for listing and controlling installed apps.
// AppDriver 为可选能力接口：应用列表查询与启停/清数据/卸载控制。
type AppDriver interface {
	ListPackages(ctx context.Context, dev *protocol.Device, includeSystem bool) ([]protocol.AppPackage, error)
	AppAction(ctx context.Context, dev *protocol.Device, action, pkg string) (string, error)
}

// FileDriver is an optional capability for remote file browsing, transfer and SHA-256 skip checks.
// FileDriver 为可选能力接口：设备文件浏览、上传下载以及 SHA-256 秒传校验。
type FileDriver interface {
	ListFiles(ctx context.Context, dev *protocol.Device, dir string) ([]protocol.FileEntry, error)
	PushFile(ctx context.Context, dev *protocol.Device, localPath, remotePath string) error
	PullFile(ctx context.Context, dev *protocol.Device, remotePath, localPath string) error
	RemoteFileSHA256(ctx context.Context, dev *protocol.Device, remotePath string) (size int64, sha string, ok bool)
}

// StreamDriver is an optional capability for MJPEG wall frames, H.264 control video and AAC audio.
// StreamDriver 为可选能力接口：小屏墙帧流、大屏 H.264 硬编视频流与 AAC 音频流。
type StreamDriver interface {
	StreamFrames(ctx context.Context, dev *protocol.Device, displayID, maxWidth, quality, fps int, onFrame func([]byte)) error
	OpenH264Stream(ctx context.Context, dev *protocol.Device, displayID, maxSide, bitrate, fps int) (io.ReadCloser, error)
	OpenAudioStream(ctx context.Context, dev *protocol.Device) (io.ReadCloser, error)
}

// ScriptDriver is an optional capability for deploying and stopping .agpkg scripts.
// ScriptDriver 为可选能力接口：.agpkg 脚本下发运行与停止。
type ScriptDriver interface {
	DeployAndRun(ctx context.Context, dev *protocol.Device, pkgPath, scriptID string, params map[string]any, onLog func(level, line string)) (int, error)
	StopScript(ctx context.Context, dev *protocol.Device) error
}

// VDisplayDriver is an optional capability for creating and destroying virtual displays.
// VDisplayDriver 为可选能力接口：虚拟屏创建与销毁。
type VDisplayDriver interface {
	CreateVDisplay(ctx context.Context, dev *protocol.Device, width, height, dpi int, appBundle string) (*protocol.DisplayInfo, error)
	DestroyVDisplay(ctx context.Context, dev *protocol.Device, displayID int) error
}

// CloudBindDriver is an optional capability for binding standalone remote devices and exposing FRP endpoints.
// CloudBindDriver 为可选能力接口：异地设备云端绑定、FRP 端点发现与远程文本写入。
type CloudBindDriver interface {
	BindCloud(ctx context.Context, dev *protocol.Device, serverURL, deviceToken, name string) error
	AgentHostPort(dev *protocol.Device) (baseURL string, defaultPort int)
	WriteRemoteText(ctx context.Context, dev *protocol.Device, remotePath, content string) error
}

// ProvisionDriver is an optional capability for one-click agent provisioning / host verification.
// ProvisionDriver 为可选能力接口：一键烧录 agov-agent 或校验宿主环境。
type ProvisionDriver interface {
	Provision(ctx context.Context, dev *protocol.Device, opts adb.ProvisionOptions) adb.ProvisionResult
}

// H264ControlDriver is an optional capability for live H.264 encoder feedback (PLI keyframe request & ABR bitrate control).
// H264ControlDriver 为可选能力接口：向手机端 H.264 编码器实时下发关键帧请求（PLI）与动态码率（ABR）调节。
type H264ControlDriver interface {
	RequestH264Keyframe(ctx context.Context, dev *protocol.Device, displayID int) error
	AdjustH264Bitrate(ctx context.Context, dev *protocol.Device, displayID, size, bitrate, fps int) error
}

// RealtimeTouchDriver is an optional capability for persistent binary WebSocket touch streaming (<20ms).
// RealtimeTouchDriver 为可选能力接口：基于持久化二进制 WebSocket 的 16 字节定长帧极速触控通道（<20ms）。
type RealtimeTouchDriver interface {
	SendBinaryTouch(ctx context.Context, dev *protocol.Device, pkt []byte) error
}
