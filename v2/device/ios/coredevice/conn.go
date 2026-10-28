// conn.go:CoreDevice 后端与设备之间的传输面(RemoteXPC over iOS17 隧道)。
//
// 这一层是我们要自研的重头(usbmux → lockdown → RSD → QUIC 隧道 → RemoteXPC),参考
// pymobiledevice3 的 remote/ 与 remote/core_device/ 自己实现,不引第三方包。
// 本文件先把 driver 依赖的最小接口 Conn 定死,并给一个明确报错的未连接实现 Unconnected,
// 这样上层可编译、可组装;真机联调时再补 conn 的具体实现(见 transport 说明)。
package coredevice

import (
	"context"
	"io"

	"autogov1/v2/device/ios/driver"
)

// CoreDevice 私有服务名(RemoteXPC service name)。
const (
	svcUniversalHID = "com.apple.coredevice.hid.universalhidservice" // 触摸/键盘 HID
	svcIndigoHID    = "com.apple.coredevice.hid.indigo"              // 硬件按键
	svcScreenshot   = "com.apple.coredevice.screencaptureservice"    // 单帧截图
	svcDisplay      = "com.apple.coredevice.displayservice"          // 视频流(兼作 HID 鉴权门)
	svcAppService   = "com.apple.coredevice.appservice"              // 起/停 App
)

// Conn 是 CoreDevice HID driver 需要的最小传输能力。
// 由自研的 RemoteXPC 传输实现(未连接时用 Unconnected 占位)。
type Conn interface {
	// SendHIDReport 把一段原始 HID 报文投递到某个 HID 表面(serviceID 见 hid.go 的 ServiceID*)。
	// 对应 UniversalHIDService.send_report。
	SendHIDReport(ctx context.Context, serviceID uint64, report []byte) error

	// SendButton 发一个硬件/系统按键事件(home/音量等)。对应 IndigoHIDService.send_button。
	// usagePage/usageCode 为 HID 用途页与用途码;down=true 按下,false 抬起。
	SendButton(ctx context.Context, usagePage, usageCode int, down bool) error

	// OpenTouchGate 打开触摸鉴权门。pymobiledevice3 实测:不开一路 media stream,backboardd 会静默丢弃触摸;
	// 而 MirrorUE 走 usbmux peer 时不需要。故设计成可选:返回的 Closer 用完关闭;若传输判断无需鉴权门,可返回 no-op。
	OpenTouchGate(ctx context.Context) (io.Closer, error)

	// CaptureScreenshot 经 screencaptureservice 抓一帧,返回图片字节与 MIME。
	CaptureScreenshot(ctx context.Context) (data []byte, mime string, err error)

	// LaunchApp 经 appservice 启动 App。
	LaunchApp(ctx context.Context, bundleID string) error

	// DeviceInfo 返回设备信息(版本/尺寸)。
	DeviceInfo(ctx context.Context) (driver.DeviceInfo, error)

	// Close 关闭隧道/连接。
	Close() error
}

// buildCoreDeviceRequest 构造一个 CoreDevice DDI 请求信封。
// 参考 go-ios ios/coredevice/coredevice.go 的 BuildRequest,自己实现;真实传输发 XPC 时会包这层。
func buildCoreDeviceRequest(deviceID, feature string, input map[string]any) map[string]any {
	return map[string]any{
		"CoreDevice.CoreDeviceDDIProtocolVersion": int64(0),
		"CoreDevice.action":                       map[string]any{},
		"CoreDevice.deviceIdentifier":             deviceID,
		"CoreDevice.featureIdentifier":            feature,
		"CoreDevice.input":                        input,
	}
}

// noopCloser 是一个什么都不做的 io.Closer(鉴权门不需要时用)。
type noopCloser struct{}

func (noopCloser) Close() error { return nil }

// Unconnected 是未接通真机时的占位实现:所有能力返回 ErrNotImplemented,
// 让编译通过、组装可行,并在调用点给出清晰错误,而不是假装成功。
type Unconnected struct {
	Info driver.DeviceInfo
}

func (u Unconnected) SendHIDReport(context.Context, uint64, []byte) error {
	return driver.ErrNotImplemented
}
func (u Unconnected) SendButton(context.Context, int, int, bool) error {
	return driver.ErrNotImplemented
}
func (u Unconnected) OpenTouchGate(context.Context) (io.Closer, error) { return noopCloser{}, nil }
func (u Unconnected) CaptureScreenshot(context.Context) ([]byte, string, error) {
	return nil, "", driver.ErrNotImplemented
}
func (u Unconnected) LaunchApp(context.Context, string) error               { return driver.ErrNotImplemented }
func (u Unconnected) DeviceInfo(context.Context) (driver.DeviceInfo, error) { return u.Info, nil }
func (u Unconnected) Close() error                                          { return nil }
