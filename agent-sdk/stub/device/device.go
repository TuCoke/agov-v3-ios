// Package device 设备信息与状态(胶水:shell + 框架桥)。
package device

// firstIntAfter 在 out 里找含 key 的行,取该行第一个整数。

// Size 屏幕物理分辨率(宽, 高),不随旋转变化。
func Size() (int, int) { var r0 int; var r1 int; return r0, r1 }

// CurrentSize 当前朝向下的分辨率(横屏交换)。
func CurrentSize() (int, int) { var r0 int; var r1 int; return r0, r1 }

// Density 屏幕 DPI。
func Density() int { var r0 int; return r0 }

// Rotation 屏幕旋转 0/1/2/3。
func Rotation() int { var r0 int; return r0 }

func Model() string          { var r0 string; return r0 }
func Serial() string         { var r0 string; return r0 }
func AndroidVersion() string { var r0 string; return r0 }

// Battery 电量百分比。
func Battery() int { var r0 int; return r0 }

// BatteryStatus 电池状态:1 未知 2 充电 3 放电 4 不充 5 满。
func BatteryStatus() int { var r0 int; return r0 }

// IsScreenOn 屏幕是否亮着。
func IsScreenOn() bool { var r0 bool; return r0 }

// ScreenUnlocked 是否已解锁(粗判)。
func ScreenUnlocked() bool { var r0 bool; return r0 }

// Wake 亮屏并保持常亮。
func Wake() {}

// Sleep 取消常亮。
func Sleep() {}

// SetDisplayPower 亮/灭屏。
func SetDisplayPower(on bool) {}

// GetBrightness 当前亮度 0..255。
func GetBrightness() int { var r0 int; return r0 }

// GetBrightnessMode 亮度模式:0 手动 1 自动。
func GetBrightnessMode() int { var r0 int; return r0 }

// SetBrightness 设亮度 0..255(切手动)。
func SetBrightness(v int) {}

// SetBrightnessMode 设自动/手动。
func SetBrightnessMode(auto bool) {}

// GetVolume 某音量流的 (当前, 最大);走框架桥。
func GetVolume(stream int) (int, int) { var r0 int; var r1 int; return r0, r1 }

// "ok cur max"

// SetVolume 设某音量流。
func SetVolume(stream, v int) {}

// Vibrate 震动 ms 毫秒(走框架桥)。
func Vibrate(ms int) error { var r0 error; return r0 }

// CancelVibration 停止震动。
func CancelVibration() error { var r0 error; return r0 }

// GetIp 局域网 IP。
func GetIp() string { var r0 string; return r0 }

// GetWifiMac WiFi MAC。
func GetWifiMac() string { var r0 string; return r0 }

// GetAndroidId ANDROID_ID。
func GetAndroidId() string { var r0 string; return r0 }

// Imei IMEI(Android 10+ 非 root 取不到,返回空)。
func Imei() string { var r0 string; return r0 }

// MemInfo 内存 (总量 KB, 可用 KB)。
func MemInfo() (int, int) { var r0 int; var r1 int; return r0, r1 }

// Foreground 当前前台窗口(pkg/Activity)。
func Foreground() string { var r0 string; return r0 }

// Reboot 重启设备(需 root)。
func Reboot() error { var r0 error; return r0 }

// Notifications 读当前通知栏(best-effort)。
func Notifications() []Notification { var r0 []Notification; return r0 }
