//go:build ios

package core

/*
#include "device_api_ios.h"
#include <stdlib.h>
#cgo ios LDFLAGS: -framework Foundation -framework SystemConfiguration -framework UserNotifications
*/
import "C"
import (
	"encoding/json"
	"math"
	"runtime"
	"unsafe"
)

func DeviceReadProperties() DeviceProperties {
	return DeviceProperties{Model: DeviceModel(), Release: SystemVersion(), Serial: SerialNumber(), Brand: "Apple", CpuAbi: runtime.GOARCH}
}
func DeviceMainDisplayInfo() (width, height, density, rotation int) {
	width, height, scale, rotation := DeviceGetDisplayInfo(0)
	return width, height, int(math.Round(scale)), rotation
}
func deviceNativeString(s *C.char) string {
	if s == nil {
		return ""
	}
	defer C.free(unsafe.Pointer(s))
	return C.GoString(s)
}
func DeviceIMEI() string        { return deviceNativeString(C.BridgeDeviceIMEI()) }
func DeviceAndroidID() string   { return "" }
func DeviceWifiMAC() string     { return deviceInterfaceMAC("en0") }
func DeviceEthernetMAC() string { return deviceNativeString(C.BridgeDeviceEthernetMAC()) }
func DeviceBrightnessPercent() int {
	brightness := float64(ScreenBrightness())
	if brightness < 0 {
		return -1
	}
	return deviceRangePercent(brightness, 0, 1)
}
func DeviceBrightnessMode() string {
	switch int(C.BridgeDeviceBrightnessMode()) {
	case 0:
		return "0"
	case 1:
		return "1"
	}
	return ""
}
func DeviceMusicVolume() int            { return int(C.BridgeDeviceMusicVolume()) }
func DeviceSetMusicVolume(v int)        { C.BridgeDeviceSetMusicVolume(C.int(deviceClampPercent(v))) }
func DeviceNotificationVolume() int     { return -1 }
func DeviceAlarmVolume() int            { return -1 }
func DeviceSetNotificationVolume(v int) {}
func DeviceSetAlarmVolume(v int)        {}
func DeviceBatteryPercent() int {
	v := BatteryLevel()
	if v < 0 || v > 100 {
		return -1
	}
	return v
}
func DeviceBatteryStatus() int {
	switch BatteryState() {
	case 1:
		return 3
	case 2:
		return 2
	case 3:
		return 5
	default:
		return 1
	}
}
func DeviceSetBatteryStatus(v int)           {}
func DeviceSetBatteryLevel(v int)            {}
func DeviceTotalMemoryKB() int               { return int(TotalMemory() / 1024) }
func DeviceAvailableMemoryKB() int           { return int(AvailableMemory() / 1024) }
func DeviceScreenOn() bool                   { return IsScreenOn() }
func DeviceScreenUnlocked() bool             { return !IsScreenLocked() }
func DeviceScreenPower(on bool)              {}
func DeviceWakeUp()                          { WakeUp() }
func DeviceReboot()                          { Reboot() }
func DeviceKeepScreenOn()                    { KeepScreenOn() }
func DeviceVibrate(ms int)                   {}
func DeviceCancelVibration()                 {}
func DeviceVpnStatus() bool                  { return VpnStatus() }
func DeviceSetVPNEnabled(enabled bool) bool  { return SetVPNEnabled(enabled) }
func DeviceSetWiFiEnabled(enabled bool) bool { return SetWiFiEnabled(enabled) }
func DeviceNotifications() []DeviceNotification {
	text := deviceNativeString(C.BridgeDeviceNotificationsJSON())
	result := make([]DeviceNotification, 0)
	if json.Unmarshal([]byte(text), &result) != nil || result == nil {
		return []DeviceNotification{}
	}
	return result
}
