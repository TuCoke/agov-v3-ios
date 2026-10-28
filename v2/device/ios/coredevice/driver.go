// driver.go:CoreDevice HID 后端,实现 driver.Driver。
//
// 【不用证书】后端:iOS 17+,不装任何 app、无横幅。点击/滑动/键盘经 CoreDevice UniversalHID 注入,
// 截图/起 App 经 CoreDevice 对应服务。控件树没有(走视觉),DumpTree 返回 ErrNotSupported。
//
// 触摸/按键的字节报文见 hid.go(已自研);与设备的 RemoteXPC 传输见 conn.go(Conn 接口,待真机联调实现)。
package coredevice

import (
	"context"
	"fmt"
	"time"

	"autogov1/v2/device/ios/driver"
)

var _ driver.Driver = (*Driver)(nil)

// 虚拟键盘表面的 _ServiceID(需传输层先 create_keyboard_service 注册,见 hid_service.py)。
const keyboardServiceID uint64 = 0x100002001

// Driver 是 CoreDevice HID 后端。
type Driver struct {
	conn Conn
}

// New 用给定传输创建后端。真机未接通时可传 Unconnected{Info: ...},调用会返回 ErrNotImplemented。
func New(conn Conn) *Driver { return &Driver{conn: conn} }

func (d *Driver) Name() string { return "coredevice" }

// sleep 支持被 ctx 取消。
func sleep(ctx context.Context, dur time.Duration) error {
	if dur <= 0 {
		return nil
	}
	t := time.NewTimer(dur)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}

func (d *Driver) Tap(ctx context.Context, x, y int) error {
	gate, err := d.conn.OpenTouchGate(ctx)
	if err != nil {
		return err
	}
	defer gate.Close()
	if err := d.conn.SendHIDReport(ctx, ServiceIDMainTouchscreen,
		buildTouchscreenReport(touchStateContact, x, y, hidTimestamp())); err != nil {
		return err
	}
	return d.conn.SendHIDReport(ctx, ServiceIDMainTouchscreen,
		buildTouchscreenReport(touchStateRelease, x, y, hidTimestamp()))
}

func (d *Driver) Swipe(ctx context.Context, x1, y1, x2, y2 int, dur time.Duration) error {
	gate, err := d.conn.OpenTouchGate(ctx)
	if err != nil {
		return err
	}
	defer gate.Close()
	// 把整段滑动切成若干帧:每帧一个 CONTACT,末尾一个 RELEASE。帧数按时长定,至少 2 帧。
	steps := int(dur / (10 * time.Millisecond))
	if steps < 2 {
		steps = 2
	}
	interval := dur / time.Duration(steps)
	for i := 0; i <= steps; i++ {
		f := float64(i) / float64(steps)
		x := x1 + int(float64(x2-x1)*f)
		y := y1 + int(float64(y2-y1)*f)
		if err := d.conn.SendHIDReport(ctx, ServiceIDMainTouchscreen,
			buildTouchscreenReport(touchStateContact, x, y, hidTimestamp())); err != nil {
			return err
		}
		if err := sleep(ctx, interval); err != nil {
			return err
		}
	}
	return d.conn.SendHIDReport(ctx, ServiceIDMainTouchscreen,
		buildTouchscreenReport(touchStateRelease, x2, y2, hidTimestamp()))
}

func (d *Driver) LongPress(ctx context.Context, x, y int, dur time.Duration) error {
	gate, err := d.conn.OpenTouchGate(ctx)
	if err != nil {
		return err
	}
	defer gate.Close()
	// 保持接触:每 20ms 补一个 CONTACT,直到时长到,再 RELEASE。
	deadline := time.Now().Add(dur)
	for time.Now().Before(deadline) {
		if err := d.conn.SendHIDReport(ctx, ServiceIDMainTouchscreen,
			buildTouchscreenReport(touchStateContact, x, y, hidTimestamp())); err != nil {
			return err
		}
		if err := sleep(ctx, 20*time.Millisecond); err != nil {
			return err
		}
	}
	return d.conn.SendHIDReport(ctx, ServiceIDMainTouchscreen,
		buildTouchscreenReport(touchStateRelease, x, y, hidTimestamp()))
}

func (d *Driver) InputText(ctx context.Context, text string) error {
	// HID 键盘只能打 ASCII;含非 ASCII 时明确报错(后续走 pasteboard 粘贴)。
	for _, r := range text {
		if r > 127 {
			return fmt.Errorf("coredevice: HID 键盘仅支持 ASCII,遇到非 ASCII %q,需接剪贴板粘贴: %w", r, driver.ErrNotImplemented)
		}
	}
	for _, r := range text {
		k, ok := asciiToHID[r]
		if !ok {
			continue
		}
		usages := []int{k.usage}
		if k.shift {
			usages = append(usages, keyLeftShift)
		}
		if err := d.conn.SendHIDReport(ctx, keyboardServiceID, buildKeyboardReport(usages, hidTimestamp())); err != nil {
			return err
		}
		// 松开所有键。
		if err := d.conn.SendHIDReport(ctx, keyboardServiceID, buildKeyboardReport(nil, hidTimestamp())); err != nil {
			return err
		}
	}
	return nil
}

// HID consumer/system 用途码(近似,真机可能需微调)。
var buttonUsage = map[driver.Button][2]int{
	driver.ButtonHome:       {0x0C, 0x0223}, // Consumer AC Home
	driver.ButtonVolumeUp:   {0x0C, 0x00E9},
	driver.ButtonVolumeDown: {0x0C, 0x00EA},
	driver.ButtonLock:       {0x0C, 0x0030}, // Consumer Power
	driver.ButtonPower:      {0x0C, 0x0030},
}

func (d *Driver) PressButton(ctx context.Context, b driver.Button) error {
	u, ok := buttonUsage[b]
	if !ok {
		return fmt.Errorf("coredevice: unsupported button %q", b)
	}
	if err := d.conn.SendButton(ctx, u[0], u[1], true); err != nil {
		return err
	}
	return d.conn.SendButton(ctx, u[0], u[1], false)
}

func (d *Driver) LaunchApp(ctx context.Context, bundleID string) error {
	return d.conn.LaunchApp(ctx, bundleID)
}

func (d *Driver) Screenshot(ctx context.Context) (driver.Screenshot, error) {
	data, mime, err := d.conn.CaptureScreenshot(ctx)
	if err != nil {
		return driver.Screenshot{}, err
	}
	return driver.Screenshot{Data: data, MIME: mime}, nil
}

// DumpTree:CoreDevice 没有控件树能力(它只管注入),走视觉。
func (d *Driver) DumpTree(ctx context.Context) (*driver.Node, error) {
	return nil, driver.ErrNotSupported
}

func (d *Driver) Info(ctx context.Context) (driver.DeviceInfo, error) {
	return d.conn.DeviceInfo(ctx)
}

func (d *Driver) Close() error { return d.conn.Close() }
