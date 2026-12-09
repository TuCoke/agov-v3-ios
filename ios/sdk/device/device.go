//go:build ios

package device

import "gomaton.dev/sdk/core"

var (
	CpuAbi        string // CPU 架构
	BuildId       string // 系统构建号
	Broad         string // 主板型号
	Brand         string // 设备品牌
	Device        string // 设备代号
	Model         string // 设备型号
	Product       string // 产品名称
	Bootloader    string // Bootloader 版本
	Hardware      string // 硬件名称
	Fingerprint   string // 系统构建指纹
	Serial        string // 设备序列号
	SdkInt        int    // 安卓 API 等级，iOS 为 0
	Incremental   string // 系统增量版本
	Release       string // 系统版本
	BaseOS        string // 基础系统版本
	SecurityPatch string // 安全补丁级别
	Codename      string // 系统开发代号
)

// Notification 通知信息。
type Notification struct {
	PackageName string
	Id          string
	Tag         string
	Title       string
	Text        string
}

func init() {
	p := core.DeviceReadProperties()
	CpuAbi = p.CpuAbi
	BuildId = p.BuildId
	Broad = p.Broad
	Brand = p.Brand
	Device = p.Device
	Model = p.Model
	Product = p.Product
	Bootloader = p.Bootloader
	Hardware = p.Hardware
	Fingerprint = p.Fingerprint
	Serial = p.Serial
	SdkInt = p.SdkInt
	Incremental = p.Incremental
	Release = p.Release
	BaseOS = p.BaseOS
	SecurityPatch = p.SecurityPatch
	Codename = p.Codename
}

// GetDisplayInfo 获取主屏信息；第三项安卓为 DPI，iOS 为缩放倍率。
func GetDisplayInfo() (width, height, density, rotation int) { return core.DeviceMainDisplayInfo() }

// GetImei 获取设备 IMEI，失败返回空字符串。
func GetImei() string { return core.DeviceIMEI() }

// GetAndroidId 获取 Android ID，仅支持安卓。
func GetAndroidId() string { return core.DeviceAndroidID() }

// GetWifiMac 获取 Wi-Fi 网卡 MAC 地址。
func GetWifiMac() string { return core.DeviceWifiMAC() }

// GetWlanMac 获取以太网网卡 MAC 地址。
func GetWlanMac() string { return core.DeviceEthernetMAC() }

// GetIp 获取局域网 IPv4 地址。
func GetIp() string { return core.DeviceIP() }

// GetBrightness 获取亮度 0～100，读取失败返回 -1。
func GetBrightness() int { return core.DeviceBrightnessPercent() }

// GetBrightnessMode 获取亮度模式，0 为手动，1 为自动，失败返回空字符串。
func GetBrightnessMode() string { return core.DeviceBrightnessMode() }

// GetMusicVolume 获取媒体音量 0～100，读取失败返回 -1。
func GetMusicVolume() int { return core.DeviceMusicVolume() }

// GetNotificationVolume 获取通知音量 0～100；仅支持安卓，iOS 返回 -1。
func GetNotificationVolume() int { return core.DeviceNotificationVolume() }

// GetAlarmVolume 获取闹钟音量 0～100；仅支持安卓，iOS 返回 -1。
func GetAlarmVolume() int { return core.DeviceAlarmVolume() }

// GetMusicMaxVolume 返回归一化后的最大媒体音量 100。
func GetMusicMaxVolume() int { return 100 }

// GetNotificationMaxVolume 返回归一化后的最大通知音量 100，不代表平台支持该通道。
func GetNotificationMaxVolume() int { return 100 }

// GetAlarmMaxVolume 返回归一化后的最大闹钟音量 100，不代表平台支持该通道。
func GetAlarmMaxVolume() int { return 100 }

// SetMusicVolume 设置媒体音量，范围 0～100。
func SetMusicVolume(volume int) { core.DeviceSetMusicVolume(volume) }

// SetNotificationVolume 设置通知音量，范围 0～100，仅支持安卓。
func SetNotificationVolume(volume int) { core.DeviceSetNotificationVolume(volume) }

// SetAlarmVolume 设置闹钟音量，范围 0～100，仅支持安卓。
func SetAlarmVolume(volume int) { core.DeviceSetAlarmVolume(volume) }

// GetBattery 获取电量 0～100，读取失败返回 -1。
func GetBattery() int { return core.DeviceBatteryPercent() }

// GetBatteryStatus 获取电池状态：1 未知、2 充电、3 放电、4 未充电、5 已充满。
func GetBatteryStatus() int { return core.DeviceBatteryStatus() }

// SetBatteryStatus 模拟电池状态，仅支持安卓。
func SetBatteryStatus(value int) { core.DeviceSetBatteryStatus(value) }

// SetBatteryLevel 模拟电量 0～100，仅支持安卓。
func SetBatteryLevel(value int) { core.DeviceSetBatteryLevel(value) }

// GetTotalMem 获取总内存，单位 KB。
func GetTotalMem() int { return core.DeviceTotalMemoryKB() }

// GetAvailMem 获取可用内存，单位 KB。
func GetAvailMem() int { return core.DeviceAvailableMemoryKB() }

// IsScreenOn 判断屏幕是否亮着。
func IsScreenOn() bool { return core.DeviceScreenOn() }

// IsScreenUnlock 判断屏幕是否已解锁。
func IsScreenUnlock() bool { return core.DeviceScreenUnlocked() }

// SetDisplayPower 设置屏幕电源状态，仅支持安卓。
func SetDisplayPower(on bool) { core.DeviceScreenPower(on) }

// WakeUp 唤醒设备。
func WakeUp() { core.DeviceWakeUp() }

// Reboot 重启设备，需要相应权限。
func Reboot() { core.DeviceReboot() }

// KeepScreenOn 保持屏幕常亮。
func KeepScreenOn() { core.DeviceKeepScreenOn() }

// Vibrate 震动指定毫秒，仅支持安卓，需要设备和权限支持。
func Vibrate(ms int) { core.DeviceVibrate(ms) }

// CancelVibration 取消震动，仅支持安卓。
func CancelVibration() { core.DeviceCancelVibration() }

// VpnStatus 获取 VPN 活动状态。
func VpnStatus() bool { return core.DeviceVpnStatus() }

// SetVPNEnabled 连接或断开已有 VPN，返回请求是否成功；安卓支持系统配置和已授权且支持系统启动的 VPN 应用，通常需要 root，不改始终开启设置。
func SetVPNEnabled(enabled bool) bool { return core.DeviceSetVPNEnabled(enabled) }

// SetWiFiEnabled 打开或关闭 Wi-Fi。
func SetWiFiEnabled(enabled bool) bool { return core.DeviceSetWiFiEnabled(enabled) }

// GetNotification 获取通知列表，失败返回空列表。
func GetNotification() []Notification {
	values := core.DeviceNotifications()
	result := make([]Notification, len(values))
	for i, v := range values {
		result[i] = Notification{PackageName: v.PackageName, Id: v.Id, Tag: v.Tag, Title: v.Title, Text: v.Text}
	}
	return result
}
