package device

import "C"
import (
	"net"

	"github.com/Dasongzi1366/AutoGo/core"
)

var (
	Model   string // 设备机型标识"
	Release string // 系统版本，如 "16.5"
	Serial  string // 设备序列号
)

func init() {
	Model = core.DeviceModel()
	Release = core.SystemVersion()
	Serial = core.SerialNumber()
}

// GetDisplayInfo returns source pixel dimensions; iOS retains its content scale
// as the third value. Main display is 0; virtual display IDs are mandatory.
func GetDisplayInfo(displayId int) (width, height int, scale float64, rotation int) {
	return core.DeviceGetDisplayInfo(displayId)
}

func GetBattery() int {
	return core.BatteryLevel()
}

// GetBatteryStatus 返回电池状态。
// 0: 未知, 1: 未充电, 2: 充电中, 3: 已充满
func GetBatteryStatus() int {
	return core.BatteryState()
}

func IsScreenOn() bool {
	return core.IsScreenOn()
}

func IsScreenUnlock() bool {
	return !core.IsScreenLocked()
}

// GetBrightness 返回屏幕亮度 0~255
func GetBrightness() int {
	return int(core.ScreenBrightness() * 255)
}

// GetTotalMem 返回设备总内存，单位 KB
func GetTotalMem() int {
	return int(core.TotalMemory() / 1024)
}

// GetAvailMem 返回设备可用内存，单位 KB
func GetAvailMem() int {
	return int(core.AvailableMemory() / 1024)
}

func WakeUp() {
	core.WakeUp()
}

func KeepScreenOn() {
	core.KeepScreenOn()
}

func VpnStatus() bool {
	return core.VpnStatus()
}

func SetVPNEnabled(enabled bool) bool {
	return core.SetVPNEnabled(enabled)
}

func SetWiFiEnabled(enabled bool) bool {
	return core.SetWiFiEnabled(enabled)
}

func GetIp() string {
	interfaces, err := net.Interfaces()
	if err != nil {
		return ""
	}
	for _, iface := range interfaces {
		if iface.Flags&net.FlagUp != 0 && iface.Flags&net.FlagLoopback == 0 {
			addrs, err := iface.Addrs()
			if err != nil {
				continue
			}
			for _, addr := range addrs {
				ipNet, ok := addr.(*net.IPNet)
				if ok && ipNet.IP.To4() != nil && isPrivateIP(ipNet.IP) {
					return ipNet.IP.String()
				}
			}
		}
	}
	return ""
}

func GetWifiMac() string {
	interfaces, err := net.Interfaces()
	if err != nil {
		return ""
	}
	for _, inter := range interfaces {
		if inter.Name == "en0" {
			mac := inter.HardwareAddr.String()
			if len(mac) == 17 && mac != "00:00:00:00:00:00" {
				return mac
			}
		}
	}
	return ""
}

func Reboot() {
	core.Reboot()
}

func isPrivateIP(ip net.IP) bool {
	privateIPBlocks := []*net.IPNet{
		{IP: net.IPv4(10, 0, 0, 0), Mask: net.CIDRMask(8, 32)},
		{IP: net.IPv4(172, 16, 0, 0), Mask: net.CIDRMask(12, 32)},
		{IP: net.IPv4(192, 168, 0, 0), Mask: net.CIDRMask(16, 32)},
	}
	for _, block := range privateIPBlocks {
		if block.Contains(ip) {
			return true
		}
	}
	return false
}
