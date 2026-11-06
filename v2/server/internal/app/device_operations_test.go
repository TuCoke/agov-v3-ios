package app

import (
	"autogov1/v2/adapters/agentws"
	"testing"

	"autogov1/v2/capability"
	"autogov1/v2/core/identity/access"
	"autogov1/v2/core/operation"
)

// 观察失败不能转成未知写入，否则一次读控件树超时也会挡住后续设备操作。
func TestRegisteredDeviceObservationsAreReadOnly(t *testing.T) {
	previousService, previousHub := operations, h
	operations = operation.New(nil, 1)
	h = hub.New()
	t.Cleanup(func() { operations, h = previousService, previousHub })
	if err := registerDeviceOperations(); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"device.ui_dump", "device.screenshot", "device.current_app", "device.device_info"} {
		d, ok := operations.Registry.Get(name)
		if !ok || !d.ReadOnly || d.Class != capability.ClassObservation {
			t.Fatalf("只读能力定义不正确: %s", name)
		}
	}
	if d, _ := operations.Registry.Get("device.tap"); d.ReadOnly {
		t.Fatal("点击被错误标记成只读")
	}
}

// TestDeviceCommandClass 固定"命令 → 执行通道"的判定。
//
// 这四条是本次修复的核心契约:触摸帧不再是业务动作,只读命令不再区分权限点与观察,
// 业务动作仍然走统一操作。改错任何一条,现象都是"点击没反应/变长按"这种
// 和原因完全对不上的故障,所以必须由测试守住。
func TestDeviceCommandClass(t *testing.T) {
	cases := []struct {
		command string
		point   perm.Point
		want    capability.Class
	}{
		{"touch", perm.DeviceControl, capability.ClassInput},
		{"screenshot", perm.DeviceView, capability.ClassObservation},
		{"ui_dump", perm.DeviceView, capability.ClassObservation},
		{"tap", perm.DeviceControl, capability.ClassAction},
		{"swipe", perm.DeviceControl, capability.ClassAction},
		{"text", perm.DeviceControl, capability.ClassAction},
		{"file_write", perm.DeviceEdit, capability.ClassAction},
		{"shell", perm.DeviceAdmin, capability.ClassAction},
	}
	for _, c := range cases {
		if got := deviceCommandClass(c.command, c.point); got != c.want {
			t.Errorf("deviceCommandClass(%q, %v) = %q, 期望 %q", c.command, c.point, got, c.want)
		}
	}
}

// TestEveryDeviceCommandHasClass 保证命令表里没有漏分类的命令。
//
// 漏分类会静默落成业务动作 —— 正是本次故障的形态(触摸帧落进动作通道),
// 所以在编译期之外再兜一道:每条命令都必须能给出一个合法类别。
func TestEveryDeviceCommandHasClass(t *testing.T) {
	for command, point := range perm.DeviceCommand {
		class := deviceCommandClass(command, point)
		if !class.Valid() {
			t.Errorf("%s 没有合法类别: %q", command, class)
		}
		if point == perm.DeviceView && class != capability.ClassObservation {
			t.Errorf("%s 是只读命令,却被分到 %q", command, class)
		}
		if point != perm.DeviceView && class == capability.ClassObservation {
			t.Errorf("%s 是写命令,却被分到只读类别", command)
		}
	}
}
