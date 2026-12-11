package transport

import (
	"context"
	"io"

	"autogov.dev/agov-cloud/desktop/internal/transport/adb"
	"autogov.dev/agov-cloud/shared/protocol"
)

// androidDriver adapts *adb.Service to the duck-typed transport capability interfaces.
// androidDriver 将 *adb.Service 适配为鸭子类型设备驱动，隐式满足全部可选能力接口。
type androidDriver struct {
	svc *adb.Service
}

func newAndroidDriver(svc *adb.Service) *androidDriver {
	return &androidDriver{svc: svc}
}

func (d *androidDriver) Platform() protocol.Platform { return protocol.PlatformAndroid }

func (d *androidDriver) Screenshot(ctx context.Context, dev *protocol.Device, displayID int) ([]byte, string, error) {
	return d.svc.Screenshot(ctx, dev.Endpoint, displayID)
}

func (d *androidDriver) SendInput(ctx context.Context, dev *protocol.Device, in protocol.NormalizedInput) error {
	return d.svc.SendInput(ctx, dev.Endpoint, dev.Width, dev.Height, in)
}

func (d *androidDriver) QuickAction(ctx context.Context, dev *protocol.Device, action string, params map[string]any) error {
	return d.svc.QuickAction(ctx, dev.Endpoint, action, params)
}

func (d *androidDriver) RunShell(ctx context.Context, dev *protocol.Device, command string) (string, error) {
	return d.svc.RunShell(ctx, dev.Endpoint, command)
}

func (d *androidDriver) ListPackages(ctx context.Context, dev *protocol.Device, includeSystem bool) ([]protocol.AppPackage, error) {
	return d.svc.ListPackages(ctx, dev.Endpoint, includeSystem)
}

func (d *androidDriver) AppAction(ctx context.Context, dev *protocol.Device, action, pkg string) (string, error) {
	return d.svc.AppAction(ctx, dev.Endpoint, action, pkg)
}

func (d *androidDriver) ListFiles(ctx context.Context, dev *protocol.Device, dir string) ([]protocol.FileEntry, error) {
	return d.svc.ListFiles(ctx, dev.Endpoint, dir)
}

func (d *androidDriver) PushFile(ctx context.Context, dev *protocol.Device, localPath, remotePath string) error {
	return d.svc.PushFile(ctx, dev.Endpoint, localPath, remotePath)
}

func (d *androidDriver) PullFile(ctx context.Context, dev *protocol.Device, remotePath, localPath string) error {
	return d.svc.PullFile(ctx, dev.Endpoint, remotePath, localPath)
}

func (d *androidDriver) RemoteFileSHA256(ctx context.Context, dev *protocol.Device, remotePath string) (int64, string, bool) {
	return d.svc.RemoteFileSHA256(ctx, dev.Endpoint, remotePath)
}

func (d *androidDriver) StreamFrames(ctx context.Context, dev *protocol.Device, displayID, maxWidth, quality, fps int, onFrame func([]byte)) error {
	return d.svc.StreamAgentFrames(ctx, dev.Endpoint, displayID, maxWidth, quality, fps, onFrame)
}

func (d *androidDriver) OpenH264Stream(ctx context.Context, dev *protocol.Device, displayID, maxSide, bitrate, fps int) (io.ReadCloser, error) {
	return d.svc.OpenAgentH264Stream(ctx, dev.Endpoint, displayID, maxSide, bitrate, fps)
}

func (d *androidDriver) OpenAudioStream(ctx context.Context, dev *protocol.Device) (io.ReadCloser, error) {
	return d.svc.OpenAgentAudioStream(ctx, dev.Endpoint)
}

func (d *androidDriver) DeployAndRun(ctx context.Context, dev *protocol.Device, pkgPath, scriptID string, params map[string]any, onLog func(level, line string)) (int, error) {
	return d.svc.DeployAndRun(ctx, dev.Endpoint, pkgPath, scriptID, params, onLog)
}

func (d *androidDriver) StopScript(ctx context.Context, dev *protocol.Device) error {
	return d.svc.StopScript(ctx, dev.Endpoint)
}

func (d *androidDriver) CreateVDisplay(ctx context.Context, dev *protocol.Device, width, height, dpi int, appBundle string) (*protocol.DisplayInfo, error) {
	return d.svc.AgentCreateVDisplay(ctx, dev.Endpoint, width, height, dpi, appBundle)
}

func (d *androidDriver) DestroyVDisplay(ctx context.Context, dev *protocol.Device, displayID int) error {
	return d.svc.AgentDestroyVDisplay(ctx, dev.Endpoint, displayID)
}

func (d *androidDriver) BindCloud(ctx context.Context, dev *protocol.Device, serverURL, deviceToken, name string) error {
	return d.svc.BindPhoneCloud(ctx, dev.Endpoint, serverURL, deviceToken, dev.ID, name)
}

func (d *androidDriver) AgentHostPort(dev *protocol.Device) (string, int) {
	base := d.svc.AgentBaseURL(dev.Endpoint)
	if base == "" {
		base = dev.LanIP
	}
	return base, 18821
}

func (d *androidDriver) WriteRemoteText(ctx context.Context, dev *protocol.Device, remotePath, content string) error {
	return d.svc.WriteRemoteTextFile(ctx, dev.Endpoint, remotePath, content)
}

func (d *androidDriver) Provision(ctx context.Context, dev *protocol.Device, opts adb.ProvisionOptions) adb.ProvisionResult {
	return d.svc.Provision(ctx, dev.Endpoint, opts)
}

func (d *androidDriver) RequestH264Keyframe(ctx context.Context, dev *protocol.Device, displayID int) error {
	return d.svc.AgentRequestKeyframe(ctx, dev.Endpoint, displayID)
}

func (d *androidDriver) AdjustH264Bitrate(ctx context.Context, dev *protocol.Device, displayID, size, bitrate, fps int) error {
	return d.svc.AgentSetH264Bitrate(ctx, dev.Endpoint, displayID, size, bitrate, fps)
}

func (d *androidDriver) SendBinaryTouch(ctx context.Context, dev *protocol.Device, pkt []byte) error {
	return d.svc.SendBinaryTouch(ctx, dev.Endpoint, dev.Width, dev.Height, pkt)
}
