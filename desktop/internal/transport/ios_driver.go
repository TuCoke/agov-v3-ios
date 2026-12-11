package transport

import (
	"context"
	"io"

	"autogov.dev/agov-cloud/desktop/internal/transport/adb"
	"autogov.dev/agov-cloud/desktop/internal/transport/ios"
	"autogov.dev/agov-cloud/shared/protocol"
)

// iosDriver adapts *ios.Service to the duck-typed transport capability interfaces.
// iosDriver 将 *ios.Service 适配为鸭子类型设备驱动，隐式满足全部可选能力接口。
type iosDriver struct {
	svc *ios.Service
}

func newIOSDriver(svc *ios.Service) *iosDriver {
	return &iosDriver{svc: svc}
}

func (d *iosDriver) Platform() protocol.Platform { return protocol.PlatformIOS }

func (d *iosDriver) Screenshot(ctx context.Context, dev *protocol.Device, displayID int) ([]byte, string, error) {
	return d.svc.Screenshot(ctx, dev.Endpoint, dev.Token, displayID)
}

func (d *iosDriver) SendInput(ctx context.Context, dev *protocol.Device, in protocol.NormalizedInput) error {
	return d.svc.SendInput(ctx, dev.Endpoint, dev.Token, in)
}

func (d *iosDriver) QuickAction(ctx context.Context, dev *protocol.Device, action string, params map[string]any) error {
	return d.svc.SendInput(ctx, dev.Endpoint, dev.Token, protocol.NormalizedInput{Action: "key", Key: action})
}

func (d *iosDriver) RunShell(ctx context.Context, dev *protocol.Device, command string) (string, error) {
	return d.svc.RunShell(ctx, dev.Endpoint, dev.Token, command)
}

func (d *iosDriver) ListPackages(ctx context.Context, dev *protocol.Device, includeSystem bool) ([]protocol.AppPackage, error) {
	return d.svc.ListPackages(ctx, dev.Endpoint, dev.Token, includeSystem)
}

func (d *iosDriver) AppAction(ctx context.Context, dev *protocol.Device, action, pkg string) (string, error) {
	return d.svc.AppAction(ctx, dev.Endpoint, dev.Token, action, pkg, 0)
}

func (d *iosDriver) ListFiles(ctx context.Context, dev *protocol.Device, dir string) ([]protocol.FileEntry, error) {
	return d.svc.ListFiles(ctx, dev.Endpoint, dev.Token, dir)
}

func (d *iosDriver) PushFile(ctx context.Context, dev *protocol.Device, localPath, remotePath string) error {
	return d.svc.UploadFile(ctx, dev.Endpoint, dev.Token, localPath, remotePath)
}

func (d *iosDriver) PullFile(ctx context.Context, dev *protocol.Device, remotePath, localPath string) error {
	return d.svc.DownloadFile(ctx, dev.Endpoint, dev.Token, remotePath, localPath)
}

func (d *iosDriver) RemoteFileSHA256(ctx context.Context, dev *protocol.Device, remotePath string) (int64, string, bool) {
	return d.svc.RemoteFileSHA256(ctx, dev.Endpoint, dev.Token, remotePath)
}

func (d *iosDriver) StreamFrames(ctx context.Context, dev *protocol.Device, displayID, maxWidth, quality, fps int, onFrame func([]byte)) error {
	return d.svc.StreamFrames(ctx, dev.Endpoint, dev.Token, displayID, maxWidth, quality, fps, onFrame)
}

func (d *iosDriver) OpenH264Stream(ctx context.Context, dev *protocol.Device, displayID, maxSide, bitrate, fps int) (io.ReadCloser, error) {
	return d.svc.OpenH264Stream(ctx, dev.Endpoint, dev.Token, displayID, maxSide, bitrate, fps)
}

func (d *iosDriver) OpenAudioStream(ctx context.Context, dev *protocol.Device) (io.ReadCloser, error) {
	return d.svc.OpenAudioStream(ctx, dev.Endpoint, dev.Token)
}

func (d *iosDriver) DeployAndRun(ctx context.Context, dev *protocol.Device, pkgPath, scriptID string, params map[string]any, onLog func(level, line string)) (int, error) {
	return d.svc.DeployAndRun(ctx, dev.Endpoint, dev.Token, pkgPath, params, onLog)
}

func (d *iosDriver) StopScript(ctx context.Context, dev *protocol.Device) error {
	return d.svc.StopScript(ctx, dev.Endpoint, dev.Token)
}

func (d *iosDriver) CreateVDisplay(ctx context.Context, dev *protocol.Device, width, height, dpi int, appBundle string) (*protocol.DisplayInfo, error) {
	return d.svc.CreateVDisplay(ctx, dev.Endpoint, dev.Token, width, height, dpi, appBundle)
}

func (d *iosDriver) DestroyVDisplay(ctx context.Context, dev *protocol.Device, displayID int) error {
	return d.svc.DestroyVDisplay(ctx, dev.Endpoint, dev.Token, displayID)
}

func (d *iosDriver) BindCloud(ctx context.Context, dev *protocol.Device, serverURL, deviceToken, name string) error {
	return d.svc.BindPhoneCloud(ctx, dev.Endpoint, dev.Token, serverURL, deviceToken, dev.ID, name)
}

func (d *iosDriver) AgentHostPort(dev *protocol.Device) (string, int) {
	return dev.Endpoint, 8820
}

func (d *iosDriver) WriteRemoteText(ctx context.Context, dev *protocol.Device, remotePath, content string) error {
	return d.svc.WriteRemoteTextFile(ctx, dev.Endpoint, dev.Token, remotePath, content)
}

func (d *iosDriver) Provision(ctx context.Context, dev *protocol.Device, opts adb.ProvisionOptions) adb.ProvisionResult {
	st, err := d.svc.Probe(ctx, dev.Endpoint, dev.Token)
	step := adb.ProvisionStepResult{Name: "校验 iOS AGScript:8820 宿主", OK: err == nil, Detail: dev.Endpoint}
	if err != nil {
		step.Detail = err.Error()
	} else if st != nil && st.Version != "" {
		step.Detail = "已连接 · 版本 " + st.Version
	}
	return adb.ProvisionResult{DeviceID: dev.ID, ABI: "arm64", OK: err == nil, Steps: []adb.ProvisionStepResult{step}}
}
