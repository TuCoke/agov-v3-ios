// Package device 提供设备信息与电源控制(仿 AutoGo device 包)。
package device

import (
	"strconv"
	"strings"

	"autogov1/agent/shell"
)

// Size 返回物理屏幕分辨率(优先 Override,否则 Physical)。
func Size() (int, int) {
	s, _ := shell.Out("wm size")
	w, h := 1080, 1920
	for _, line := range strings.Split(s, "\n") {
		if i := strings.Index(line, "size:"); i >= 0 {
			if x := strings.Split(strings.TrimSpace(line[i+5:]), "x"); len(x) == 2 {
				if pw, e1 := strconv.Atoi(strings.TrimSpace(x[0])); e1 == nil {
					if ph, e2 := strconv.Atoi(strings.TrimSpace(x[1])); e2 == nil {
						w, h = pw, ph
					}
				}
			}
		}
	}
	return w, h
}

// Serial 返回设备序列号。
func Serial() string {
	if v := prop("ro.serialno"); v != "" {
		return v
	}
	return "device"
}

// Model 返回机型。
func Model() string {
	if v := prop("ro.product.model"); v != "" {
		return v
	}
	return "Android"
}

// AndroidVersion 返回系统版本号(如 "14")。
func AndroidVersion() string { return prop("ro.build.version.release") }

func prop(key string) string {
	s, _ := shell.Out("getprop " + key)
	return strings.TrimSpace(s)
}

// Battery 返回电量百分比(取不到返回 0)。
func Battery() int {
	s, _ := shell.Out("dumpsys battery")
	for _, line := range strings.Split(s, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "level:") {
			if v, err := strconv.Atoi(strings.TrimSpace(strings.TrimPrefix(line, "level:"))); err == nil {
				return v
			}
		}
	}
	return 0
}

// Wake 亮屏并常亮(svc power 免 INJECT_EVENTS,无 root 也能唤醒;插 USB 时保持常亮)。
func Wake() { _ = shell.Run("svc power stayon true") }

// Sleep 取消常亮(让其按超时自然熄屏)。
func Sleep() { _ = shell.Run("svc power stayon false") }

// Foreground 返回当前前台应用(包名/Activity,简单解析)。
func Foreground() string {
	s, _ := shell.Out("dumpsys window | grep mCurrentFocus")
	return strings.TrimSpace(s)
}
