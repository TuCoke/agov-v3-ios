//go:build android

// Package device 读写设备信息与状态(胶水:shell + 框架桥)。
//
// 能力总览:
//   - 屏幕/显示:Size / CurrentSize 分辨率、Density DPI、Rotation 朝向、
//     IsScreenOn / ScreenUnlocked 亮屏与锁屏、Wake / Sleep 常亮开关、SetDisplayPower 亮灭屏。
//   - 亮度:GetBrightness / SetBrightness(0..255)、GetBrightnessMode / SetBrightnessMode 自动手动。
//   - 音量/震动:GetVolume / SetVolume 按音量流、Vibrate / CancelVibration 震动(走框架桥,破部分 ROM 的音量拦截)。
//   - 设备标识:Model 型号、Serial 序列号、AndroidVersion 系统版本、GetAndroidId、GetWifiMac、Imei(A10+ 非 root 取不到)。
//   - 电量/内存:Battery 电量、BatteryStatus 充电状态、MemInfo 总量/可用。
//   - 网络:GetIp 局域网 IP、GetWifiMac。
//   - 前台/通知:Foreground 当前前台窗口、Notifications 读通知栏。
//   - 电源:Reboot 重启(需 root)。
package device

import (
	"os"
	"os/exec"
	"strconv"
	"strings"

	"gomaton.dev/sdk/internal/bridge"
	"gomaton.dev/sdk/internal/dev"
)

func getprop(k string) string {
	out, _ := dev.Shell("getprop " + k)
	return strings.TrimSpace(out)
}

func settingGet(ns, k string) string {
	out, _ := dev.Shell("settings get " + ns + " " + k)
	return strings.TrimSpace(out)
}

func atoi(s string) int { n, _ := strconv.Atoi(strings.TrimSpace(s)); return n }

// firstIntAfter 在 out 里找含 key 的行,取该行第一个整数。
func firstIntAfter(out, key string) int {
	for _, ln := range strings.Split(out, "\n") {
		if strings.Contains(ln, key) {
			for _, tok := range strings.FieldsFunc(ln, func(r rune) bool { return r < '0' || r > '9' }) {
				if tok != "" {
					return atoi(tok)
				}
			}
		}
	}
	return 0
}

// GetDisplayInfo returns pixel dimensions, density DPI and Android rotation for displayId.

// Size 屏幕物理分辨率(宽, 高),不随旋转变化。
func Size() (int, int) { return dev.Size() }

// CurrentSize 当前朝向下的分辨率(横屏交换)。
func CurrentSize() (int, int) {
	w, h := dev.Size()
	if Rotation()%2 == 1 {
		return h, w
	}
	return w, h
}

// Density 屏幕 DPI。
func Density() int {
	out, _ := dev.Shell("wm density")
	return firstIntAfter(out, "ensity")
}

// Rotation 屏幕旋转 0/1/2/3。
func Rotation() int {
	out, _ := dev.Shell("dumpsys input | grep -m1 SurfaceOrientation")
	return firstIntAfter(out, "Orientation")
}

// AndroidVersion 系统版本号(ro.build.version.release,如 "14")。
func AndroidVersion() string { return getprop("ro.build.version.release") }

// Battery 电量百分比。
func Battery() int {
	out, _ := dev.Shell("dumpsys battery")
	return firstIntAfter(out, "level:")
}

// BatteryStatus 电池状态:1 未知 2 充电 3 放电 4 不充 5 满。
func BatteryStatus() int {
	out, _ := dev.Shell("dumpsys battery")
	return firstIntAfter(out, "status:")
}

// IsScreenOn 屏幕是否亮着。
func IsScreenOn() bool {
	out, _ := dev.Shell("dumpsys power | grep -m1 'Display Power'")
	if strings.Contains(out, "state=ON") {
		return true
	}
	out, _ = dev.Shell("dumpsys power | grep -m1 mWakefulness=")
	return strings.Contains(out, "Awake")
}

// ScreenUnlocked 是否已解锁(粗判)。
func ScreenUnlocked() bool {
	out, _ := dev.Shell("dumpsys window | grep -m1 mDreamingLockscreen")
	return strings.Contains(out, "false")
}

// Wake 亮屏并保持常亮。
func Wake() { _ = dev.Run("input keyevent 224; svc power stayon true") }

// Sleep 取消常亮。
func Sleep() { _ = dev.Run("svc power stayon false") }

// SetDisplayPower 亮/灭屏。
func SetDisplayPower(on bool) {
	if strings.EqualFold(getprop("ro.product.brand"), "honor") {
		mode := "0"
		if on {
			mode = "1"
		}
		if reply, ok := bridge.Exec("dev.honorPower " + mode); ok && reply == "ok" {
			return
		}
	}
	if on {
		_ = dev.Run("input keyevent 224")
	} else {
		_ = dev.Run("input keyevent 223")
	}
}

// GetBrightness 当前亮度 0..255。
func GetBrightnessInt() int { return atoi(settingGet("system", "screen_brightness")) }

// GetBrightnessMode 亮度模式:0 手动 1 自动。
func GetBrightnessModeInt() int { return atoi(settingGet("system", "screen_brightness_mode")) }

// SetBrightness 设亮度 0..255(切手动)。
func SetBrightness(v int) {
	_ = dev.Run("settings put system screen_brightness_mode 0; settings put system screen_brightness " + strconv.Itoa(v))
}

// SetBrightnessMode 设自动/手动。
func SetBrightnessMode(auto bool) {
	m := "0"
	if auto {
		m = "1"
	}
	_ = dev.Run("settings put system screen_brightness_mode " + m)
}

// GetVolume 某音量流的 (当前, 最大);走框架桥。
func GetVolume(stream int) (int, int) {
	reply, ok := bridge.Exec("dev.volget " + strconv.Itoa(stream))
	if !ok {
		return 0, 0
	}
	f := strings.Fields(reply) // "ok cur max"
	if len(f) >= 3 {
		return atoi(f[1]), atoi(f[2])
	}
	return 0, 0
}

// SetVolume 设某音量流。
func SetVolume(stream, v int) {
	bridge.Exec("dev.volset " + strconv.Itoa(stream) + " " + strconv.Itoa(v))
}

// Vibrate 震动 ms 毫秒(走框架桥)。
func VibrateWithError(ms int) error { bridge.Exec("dev.vibrate " + strconv.Itoa(ms)); return nil }

// CancelVibration 停止震动。
func CancelVibrationWithError() error { bridge.Exec("dev.vibcancel"); return nil }

// GetIp 局域网 IP。
func GetIp() string {
	out, _ := dev.Shell("ip -f inet addr show wlan0 2>/dev/null | grep -m1 inet")
	for _, tok := range strings.Fields(out) {
		if strings.Contains(tok, ".") && strings.Contains(tok, "/") {
			return strings.Split(tok, "/")[0]
		}
	}
	return ""
}

// GetWifiMac WiFi MAC。
func GetWifiMac() string {
	b, err := os.ReadFile("/sys/class/net/wlan0/address")
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(b))
}

// GetAndroidId ANDROID_ID。
func GetAndroidId() string { return settingGet("secure", "android_id") }

// Imei IMEI(Android 10+ 非 root 取不到,返回空)。
func Imei() string { return GetImei() }

// MemInfo 内存 (总量 KB, 可用 KB)。
func MemInfo() (int, int) {
	b, _ := os.ReadFile("/proc/meminfo")
	total, avail := 0, 0
	for _, ln := range strings.Split(string(b), "\n") {
		if strings.HasPrefix(ln, "MemTotal:") {
			total = firstIntAfter(ln, ":")
		} else if strings.HasPrefix(ln, "MemAvailable:") {
			avail = firstIntAfter(ln, ":")
		}
	}
	return total, avail
}

// Foreground 当前前台窗口(pkg/Activity)。
func Foreground() string {
	out, _ := dev.Shell("dumpsys window | grep -m1 mCurrentFocus")
	f := strings.Fields(strings.TrimRight(out, "}\r\n"))
	if len(f) > 0 {
		return f[len(f)-1]
	}
	return ""
}

// Reboot 重启设备(需 root)。
func RebootWithError() error { return dev.Run("su -c reboot || reboot") }

// Notifications 读当前通知栏(best-effort)。
func Notifications() []Notification {
	out, _ := dev.Shell("dumpsys notification --noredact 2>/dev/null")
	var res []Notification
	var cur Notification
	for _, ln := range strings.Split(out, "\n") {
		ln = strings.TrimSpace(ln)
		switch {
		case strings.Contains(ln, "NotificationRecord(") || strings.HasPrefix(ln, "pkg="):
			if cur.Pkg != "" {
				res = append(res, cur)
			}
			cur = Notification{}
			for _, field := range strings.Fields(ln) {
				k, v, _ := strings.Cut(field, "=")
				switch k {
				case "pkg":
					cur.Pkg = v
					cur.PackageName = v
				case "id":
					cur.Id = v
				case "tag":
					if v != "null" {
						cur.Tag = v
					}
				}
			}
		case strings.Contains(ln, "android.title="):
			cur.Title = after(ln, "android.title=")
		case strings.Contains(ln, "android.text="):
			cur.Text = after(ln, "android.text=")
		}
	}
	if cur.Pkg != "" {
		res = append(res, cur)
	}
	return res
}

func after(s, key string) string {
	i := strings.Index(s, key)
	if i < 0 {
		return ""
	}
	return strings.TrimSpace(s[i+len(key):])
}

func CancelVibration() {
	CancelVibrationWithError()
}

func GetBrightness() string {
	return settingGet("system", "screen_brightness")
}

func GetBrightnessMode() string {
	return settingGet("system", "screen_brightness_mode")
}

func Reboot() {
	RebootWithError()
}

func Vibrate(ms int) {
	VibrateWithError(ms)
}

func GetBattery() int { return Battery() }

func GetBatteryStatus() int { return BatteryStatus() }

func GetNotification() []Notification { return Notifications() }
func IsScreenUnlock() bool            { return ScreenUnlocked() }

func WakeUp() {
	_ = dev.Run("input keyevent KEYCODE_WAKEUP")
}

func KeepScreenOn() {
	_ = dev.Run("settings put system screen_off_timeout 2147483647;svc power stayon true")
}

func SetBatteryStatus(value int) {
	_ = dev.Run("dumpsys battery set status " + strconv.Itoa(value))
}

func SetBatteryLevel(value int) {
	_ = dev.Run("dumpsys battery set level " + strconv.Itoa(value))
}

func GetWlanMac() string {
	b, err := os.ReadFile("/sys/class/net/eth0/address")
	if err != nil {
		return ""
	}
	mac := strings.TrimSpace(string(b))
	if len(mac) != 17 {
		return ""
	}
	return mac
}

var (
	SdkInt        int    // 安卓系统API版本。例如安卓4.4的sdkInt为19
	CpuAbi        string // 设备的CPU架构，如"arm64-v8a", "x86", "x86_64"
	BuildId       string // 修订版本号，或者诸如"M4-rc20"的标识
	Broad         string // 设备的主板型号
	Brand         string // 与产品或硬件相关的厂商品牌，如"Xiaomi", "Huawei"等
	Device        string // 设备在工业设计中的名称
	Model         string // 设备型号
	Product       string // 整个产品的名称
	Bootloader    string // 设备Bootloader的版本
	Hardware      string // 设备的硬件名称
	Fingerprint   string // 构建(build)的唯一标识码
	Serial        string // 硬件序列号
	Incremental   string // 设备构建的内部版本号
	Release       string // Android系统版本号。例如"5.0", "7.1.1"
	BaseOS        string // 设备的基础操作系统版本
	SecurityPatch string // 安全补丁程序级别
	Codename      string // 开发代号，例如发行版是"REL"
)

func init() {
	raw, _ := exec.Command("/system/bin/getprop").Output()
	props := map[string]string{}
	for _, line := range strings.Split(string(raw), "\n") {
		k, v, ok := strings.Cut(line, "]: [")
		if ok {
			props[strings.TrimPrefix(k, "[")] = strings.TrimSuffix(strings.TrimSpace(v), "]")
		}
	}
	CpuAbi = props["ro.product.cpu.abi"]
	BuildId = props["ro.build.id"]
	Broad = props["ro.product.board"]
	Brand = props["ro.product.brand"]
	Device = props["ro.product.device"]
	Model = props["ro.product.model"]
	Product = props["ro.product.name"]
	Bootloader = props["ro.bootloader"]
	Hardware = props["ro.hardware"]
	Fingerprint = props["ro.build.fingerprint"]
	Serial = props["ro.serialno"]
	SdkInt, _ = strconv.Atoi(props["ro.build.version.sdk"])
	Incremental = props["ro.build.version.incremental"]
	Release = props["ro.build.version.release"]
	BaseOS = props["ro.build.version.base_os"]
	SecurityPatch = props["ro.build.version.security_patch"]
	Codename = props["ro.build.version.codename"]
}

func GetImei() string {
	reply, ok := bridge.Exec("dev.imei")
	if ok {
		return strings.TrimSpace(strings.TrimPrefix(reply, "ok "))
	}
	return ""
}
