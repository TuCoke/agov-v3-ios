package device

var (
	Model   string // 设备机型标识
	Release string // 系统版本，如 "16.5"
	Serial  string // 设备序列号
)

// GetDisplayInfo returns source-pixel width and height, iOS scale, and rotation.
// displayId is required: 0 selects the main screen; positive IDs select virtual displays.
// Dimensions describe the source display, independently of preview window size.
func GetDisplayInfo(displayId int) (width, height int, scale float64, rotation int) {
	return 0, 0, 0, 0
}

// GetBattery 返回当前电量百分比。
// 返回:
//
//	int: 当前的电量百分比。
func GetBattery() int {
	return 0
}

// GetBatteryStatus 返回电池状态。0: 未知, 1: 未充电, 2: 充电中, 3: 已充满。
// 返回:
//
//	int: 当前的电池状态。
func GetBatteryStatus() int {
	return 0
}

// IsScreenOn 返回设备屏幕是否是亮着的。
// 返回:
//
//	bool: 屏幕是否亮着。
func IsScreenOn() bool {
	return false
}

// IsScreenUnlock 返回屏幕锁是否已经解开。
// 返回:
//
//	bool: 屏幕锁是否已经解开。
func IsScreenUnlock() bool {
	return false
}

// GetBrightness 返回屏幕亮度，范围为0~255。
// 返回:
//
//	int: 当前的亮度值。
func GetBrightness() int {
	return 0
}

// GetTotalMem 返回设备内存总量，单位(KB)。1MB = 1024KB。
// 返回:
//
//	int: 设备的内存总量。
func GetTotalMem() int {
	return 0
}

// GetAvailMem 返回设备当前可用的内存，单位(KB)。
// 返回:
//
//	int: 设备当前可用的内存。
func GetAvailMem() int {
	return 0
}

// VpnStatus 查询VPN状态
func VpnStatus() bool {
	return false
}

// SetVPNEnabled 设置VPN开关状态
func SetVPNEnabled(enabled bool) bool {
	return false
}

// SetWiFiEnabled 设置WiFi开关状态
func SetWiFiEnabled(enabled bool) bool {
	return false
}

// WakeUp 唤醒设备，包括唤醒设备CPU、屏幕等，可以用来点亮屏幕。
func WakeUp() {

}

// KeepScreenOn 保持屏幕常亮。
func KeepScreenOn() {

}

// GetIp 获取设备局域网IP地址。
// 返回:
//
//	string: 设备的局域网IP地址。
func GetIp() string {
	return ""
}

// GetWifiMac 获取设备WIFI-MAC地址。
// 返回:
//
//	string: 设备的WIFI MAC地址。
func GetWifiMac() string {
	return ""
}

// Reboot 重启设备。
func Reboot() {

}
