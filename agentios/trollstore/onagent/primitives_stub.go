//go:build !(ios && cgo)

// primitives_stub.go:非 iOS(或未开 cgo)平台的桩实现,保证仓库在 Windows/Linux 上可编译。
// 真实现见 primitives_ios.go。
package onagent

// InjectTouch 注入一次触摸(phase = PhaseDown/PhaseMove/PhaseUp)。桩:返回 ErrNotOnDevice。
func InjectTouch(phase, x, y int) error { return ErrNotOnDevice }

// CaptureScreen 抓一帧屏幕并编码为 PNG。桩:返回 ErrNotOnDevice。
func CaptureScreen() ([]byte, error) { return nil, ErrNotOnDevice }

// LaunchApp 按 bundleId 拉起 App。桩:返回 ErrNotOnDevice。
func LaunchApp(bundleID string) error { return ErrNotOnDevice }
