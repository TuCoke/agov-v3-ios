package device

var (
	CpuAbi        string
	BuildId       string
	Broad         string
	Brand         string
	Device        string
	Model         string
	Product       string
	Bootloader    string
	Hardware      string
	Fingerprint   string
	Serial        string
	SdkInt        int
	Incremental   string
	Release       string
	BaseOS        string
	SecurityPatch string
	Codename      string
)

type Notification struct {
	PackageName string
	Id          string
	Tag         string
	Title       string
	Text        string
}

// GetDisplayInfo 获取主屏信息，四个返回值均为 int。第三项安卓为 DPI，iOS 为屏幕缩放倍率（通常为 2 或 3）。
func GetDisplayInfo() (r0, r1, r2, r3 int) { return }

// GetImei 获取设备 IMEI，读取失败返回空字符串。
func GetImei() (r0 string) { return }

// GetAndroidId 获取 Android ID。仅支持安卓；iOS 返回空字符串。
func GetAndroidId() (r0 string) { return }

// GetWifiMac 获取 Wi-Fi 网卡 MAC 地址，读取失败返回空字符串。
func GetWifiMac() (r0 string) { return }

// GetWlanMac 获取以太网网卡 MAC 地址；iOS 优先选择已启用的以太网接口。
func GetWlanMac() (r0 string) { return }

// GetIp 获取设备局域网 IPv4 地址，读取失败返回空字符串。
func GetIp() (r0 string) { return }

// GetBrightness 获取亮度，返回 int，范围 0～100；读取失败返回 -1。
func GetBrightness() (r0 int) { return }

// GetBrightnessMode 获取亮度模式："0" 手动，"1" 自动；读取失败返回空字符串。
func GetBrightnessMode() (r0 string) { return }

// GetMusicVolume 获取媒体音量，范围 0～100；读取失败返回 -1。
func GetMusicVolume() (r0 int) { return }

// GetNotificationVolume 获取通知音量，范围 0～100；读取失败返回 -1。仅支持安卓；iOS 返回 -1。
func GetNotificationVolume() (r0 int) { return }

// GetAlarmVolume 获取闹钟音量，范围 0～100；读取失败返回 -1。仅支持安卓；iOS 返回 -1。
func GetAlarmVolume() (r0 int) { return }

// GetMusicMaxVolume 返回归一化后的最大媒体音量，固定为 100。
func GetMusicMaxVolume() (r0 int) { return }

// GetNotificationMaxVolume 返回归一化后的最大通知音量，固定为 100。该音量通道仅支持安卓。
func GetNotificationMaxVolume() (r0 int) { return }

// GetAlarmMaxVolume 返回归一化后的最大闹钟音量，固定为 100。该音量通道仅支持安卓。
func GetAlarmMaxVolume() (r0 int) { return }

// SetMusicVolume 设置媒体音量，范围 0～100，超出范围会限制到边界。
//
// 参数：
//   - volume：音量百分比
func SetMusicVolume(volume int) {}

// SetNotificationVolume 设置通知音量，范围 0～100，超出范围会限制到边界。仅支持安卓；iOS 不执行操作。
//
// 参数：
//   - volume：音量百分比
func SetNotificationVolume(volume int) {}

// SetAlarmVolume 设置闹钟音量，范围 0～100，超出范围会限制到边界。仅支持安卓；iOS 不执行操作。
//
// 参数：
//   - volume：音量百分比
func SetAlarmVolume(volume int) {}

// GetBattery 获取电量百分比 0～100；读取失败返回 -1。
func GetBattery() (r0 int) { return }

// GetBatteryStatus 获取电池状态：1 未知、2 充电中、3 放电中、4 未充电、5 已充满。
func GetBatteryStatus() (r0 int) { return }

// SetBatteryStatus 模拟电池状态。仅支持安卓；iOS 不执行操作。
//
// 参数：
//   - value：电池状态编号，与 GetBatteryStatus 相同
func SetBatteryStatus(value int) {}

// SetBatteryLevel 模拟电池电量。仅支持安卓；iOS 不执行操作。
//
// 参数：
//   - value：电量百分比，范围 0～100
func SetBatteryLevel(value int) {}

// GetTotalMem 获取设备总内存，单位 KB。
func GetTotalMem() (r0 int) { return }

// GetAvailMem 获取设备可用内存，单位 KB。
func GetAvailMem() (r0 int) { return }

// IsScreenOn 判断屏幕是否亮着。
func IsScreenOn() (r0 bool) { return }

// IsScreenUnlock 判断屏幕是否已解锁。
func IsScreenUnlock() (r0 bool) { return }

// SetDisplayPower 控制屏幕电源状态，不停止脚本。仅支持安卓；iOS 不执行操作。
//
// 参数：
//   - on：true 开启，false 关闭
func SetDisplayPower(on bool) {}

// WakeUp 唤醒设备、点亮屏幕。
func WakeUp() {}

// Reboot 重启设备，需要相应系统权限。
func Reboot() {}

// KeepScreenOn 保持屏幕常亮。
func KeepScreenOn() {}

// Vibrate 震动指定时间，需要设备接口及权限支持。仅支持安卓；iOS 不执行操作。
//
// 参数：
//   - ms：震动时长，单位毫秒
func Vibrate(ms int) {}

// CancelVibration 取消震动。仅支持安卓；iOS 不执行操作。
func CancelVibration() {}

// VpnStatus 获取 VPN 活动状态。安卓检测已建立的 VPN 网络；iOS 连接中、已连接或重连中返回 true。
func VpnStatus() (r0 bool) { return }

// SetVPNEnabled 连接或断开已有 VPN，返回请求是否成功；安卓支持系统配置和已授权且支持系统启动的 VPN 应用，通常需要 root，不改始终开启设置。
//
// 参数：
//   - enabled：true 连接，false 断开
//
// 仅支持 iOS；安卓返回 false。
func SetVPNEnabled(enabled bool) (r0 bool) { return }

// SetWiFiEnabled 打开或关闭 Wi-Fi，返回是否成功；开启不代表已连接网络。
//
// 参数：
//   - enabled：true 开启，false 关闭
func SetWiFiEnabled(enabled bool) (r0 bool) { return }

// GetNotification 获取当前通知列表，失败返回空列表。iOS 的 Tag 为空字符串。
func GetNotification() (r0 []Notification) { return }
