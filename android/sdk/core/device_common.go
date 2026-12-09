package core

import (
	"math"
	"net"
)

// DeviceProperties 供公共 device 包读取平台设备信息。
type DeviceProperties struct {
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
}

type DeviceNotification struct {
	PackageName string
	Id          string
	Tag         string
	Title       string
	Text        string
}

func deviceClampPercent(value int) int {
	if value < 0 {
		return 0
	}
	if value > 100 {
		return 100
	}
	return value
}
func deviceRangePercent(value, minimum, maximum float64) int {
	if math.IsNaN(value) || math.IsInf(value, 0) || math.IsNaN(minimum) || math.IsInf(minimum, 0) || math.IsNaN(maximum) || math.IsInf(maximum, 0) || maximum <= minimum {
		return -1
	}
	if value <= minimum {
		return 0
	}
	if value >= maximum {
		return 100
	}
	return int(math.Round((value - minimum) * 100 / (maximum - minimum)))
}
func devicePercentRange(value, minimum, maximum int) int {
	return minimum + int(math.Round(float64(deviceClampPercent(value))*(float64(maximum)-float64(minimum))/100))
}
func deviceInterfaceMAC(names ...string) string {
	interfaces, err := net.Interfaces()
	if err != nil {
		return ""
	}
	for _, name := range names {
		for _, iface := range interfaces {
			if iface.Name == name {
				mac := iface.HardwareAddr.String()
				if len(mac) == 17 && mac != "00:00:00:00:00:00" {
					return mac
				}
			}
		}
	}
	return ""
}
func DeviceIP() string {
	interfaces, err := net.Interfaces()
	if err != nil {
		return ""
	}
	for _, iface := range interfaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}
		for _, addr := range addrs {
			n, ok := addr.(*net.IPNet)
			if !ok {
				continue
			}
			ip := n.IP.To4()
			if ip != nil && (ip[0] == 10 || (ip[0] == 172 && ip[1] >= 16 && ip[1] <= 31) || (ip[0] == 192 && ip[1] == 168)) {
				return ip.String()
			}
		}
	}
	return ""
}
