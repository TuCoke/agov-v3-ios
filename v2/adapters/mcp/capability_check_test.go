package mcp

import (
	"autogov1/v2/protocol"
	"testing"
)

// 混合设备共用工具入口，但安卓既有能力不能因 iOS 的限制被一并禁用。
func TestMixedPlatformCapabilityChecks(t *testing.T) {
	android := protocol.DeviceInfo{Platform: "android"}
	ios := protocol.DeviceInfo{Platform: "ios", Commands: []string{"tap", "open_app", "app_list", "text", "key", "screenshot"}}
	if iosCapabilityError(android, "start_activity", 0) != nil {
		t.Fatal("安卓路径被 iOS 检查影响")
	}
	for _, name := range []string{"tap", "launch_app", "list_apps", "input_text", "screenshot"} {
		if e := iosCapabilityError(ios, name, 0); e != nil {
			t.Fatal(e)
		}
	}
	if iosCapabilityError(ios, "pinch", 0) == nil {
		t.Fatal("未声明多指能力却允许执行")
	}
	if iosCapabilityError(ios, "press_key", 4) == nil {
		t.Fatal("iOS 错误接受全局返回键")
	}
	if iosCapabilityError(ios, "press_key", 3) != nil {
		t.Fatal("iOS 主页键被误禁用")
	}
}
