//go:build android

package core

import (
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

func DeviceReadProperties() DeviceProperties {
	values := make(map[string]string)
	for _, line := range strings.Split(Shell("getprop"), "\n") {
		parts := strings.SplitN(line, "]: [", 2)
		if len(parts) == 2 {
			values[strings.TrimPrefix(parts[0], "[")] = strings.TrimSuffix(parts[1], "]")
		}
	}
	api, _ := strconv.Atoi(values["ro.build.version.sdk"])
	return DeviceProperties{
		CpuAbi: values["ro.product.cpu.abi"], BuildId: values["ro.build.id"], Broad: values["ro.product.board"],
		Brand: values["ro.product.brand"], Device: values["ro.product.device"], Model: values["ro.product.model"],
		Product: values["ro.product.name"], Bootloader: values["ro.bootloader"], Hardware: values["ro.hardware"],
		Fingerprint: values["ro.build.fingerprint"], Serial: values["ro.serialno"], SdkInt: api,
		Incremental: values["ro.build.version.incremental"], Release: values["ro.build.version.release"],
		BaseOS: values["ro.build.version.base_os"], SecurityPatch: values["ro.build.version.security_patch"], Codename: values["ro.build.version.codename"],
	}
}
func DeviceMainDisplayInfo() (width, height, density, rotation int) { return DeviceGetDisplayInfo(0) }
func DeviceIMEI() string {
	arr := strings.Split(Shell("service call iphonesubinfo 1"), "\n")
	if len(arr) < 4 {
		return ""
	}
	var imei strings.Builder
	for i := 1; i < 4; i++ {
		if len(arr[i]) < 51 {
			return ""
		}
		imei.WriteString(arr[i][51:])
	}
	return strings.NewReplacer(".", "", "'", "", " ", "", ")", "").Replace(imei.String())
}
func DeviceAndroidID() string { return strings.TrimSpace(Shell("settings get secure android_id")) }
func DeviceWifiMAC() string {
	return deviceInterfaceMAC("wlan0", "wlan1", "p2p0", "eth0", "bond0", "dummy0")
}
func DeviceEthernetMAC() string {
	mac := strings.TrimSpace(Shell("cat /sys/class/net/eth0/address"))
	if len(mac) == 17 {
		return mac
	}
	return ""
}
func DeviceBrightnessPercent() int {
	value, err := strconv.Atoi(strings.TrimSpace(Shell("settings get system screen_brightness")))
	if err != nil || value < 0 {
		return -1
	}
	// Settings.System.SCREEN_BRIGHTNESS 的系统设置单位为 0～255，不是硬件背光档位。
	return deviceRangePercent(float64(value), 0, 255)
}
func DeviceBrightnessMode() string {
	value := strings.TrimSpace(Shell("settings get system screen_brightness_mode"))
	if value == "0" || value == "1" {
		return value
	}
	return ""
}

var deviceVolumePattern = regexp.MustCompile(`(?i)volume is\s+(-?\d+).*?range\s*\[\s*(-?\d+)\s*\.\.\s*(-?\d+)\s*\]`)

func deviceVolumeRange(stream int) (current, minimum, maximum int, ok bool) {
	m := deviceVolumePattern.FindStringSubmatch(Shell("cmd media_session volume --stream " + strconv.Itoa(stream) + " --get"))
	if len(m) != 4 {
		return
	}
	var err error
	if current, err = strconv.Atoi(m[1]); err != nil {
		return
	}
	if minimum, err = strconv.Atoi(m[2]); err != nil {
		return
	}
	if maximum, err = strconv.Atoi(m[3]); err != nil {
		return
	}
	ok = maximum > minimum && current >= minimum && current <= maximum
	return
}
func deviceVolumePercent(stream int) int {
	value, minimum, maximum, ok := deviceVolumeRange(stream)
	if !ok {
		return -1
	}
	return deviceRangePercent(float64(value), float64(minimum), float64(maximum))
}
func deviceSetVolumePercent(stream, percent int) {
	_, minimum, maximum, ok := deviceVolumeRange(stream)
	if !ok {
		return
	}
	value := devicePercentRange(percent, minimum, maximum)
	Shell("cmd media_session volume --show --stream " + strconv.Itoa(stream) + " --set " + strconv.Itoa(value))
}
func DeviceMusicVolume() int            { return deviceVolumePercent(3) }
func DeviceNotificationVolume() int     { return deviceVolumePercent(5) }
func DeviceAlarmVolume() int            { return deviceVolumePercent(4) }
func DeviceSetMusicVolume(v int)        { deviceSetVolumePercent(3, v) }
func DeviceSetNotificationVolume(v int) { deviceSetVolumePercent(5, v) }
func DeviceSetAlarmVolume(v int)        { deviceSetVolumePercent(4, v) }
func deviceBatteryValue(key string) int {
	for _, line := range strings.Split(Shell("dumpsys battery"), "\n") {
		parts := strings.SplitN(strings.TrimSpace(line), ":", 2)
		if len(parts) == 2 && parts[0] == key {
			value, err := strconv.Atoi(strings.TrimSpace(parts[1]))
			if err == nil {
				return value
			}
		}
	}
	return -1
}
func DeviceBatteryPercent() int {
	v := deviceBatteryValue("level")
	if v < 0 || v > 100 {
		return -1
	}
	return v
}
func DeviceBatteryStatus() int {
	v := deviceBatteryValue("status")
	if v < 1 || v > 5 {
		return 1
	}
	return v
}
func DeviceSetBatteryStatus(v int) { Shell("dumpsys battery set status " + strconv.Itoa(v)) }
func DeviceSetBatteryLevel(v int) {
	Shell("dumpsys battery set level " + strconv.Itoa(deviceClampPercent(v)))
}
func deviceMemoryKB(key string) int {
	for _, line := range strings.Split(Shell("cat /proc/meminfo"), "\n") {
		fields := strings.Fields(line)
		if len(fields) >= 2 && fields[0] == key+":" {
			n, err := strconv.Atoi(fields[1])
			if err == nil {
				return n
			}
		}
	}
	return 0
}
func DeviceTotalMemoryKB() int     { return deviceMemoryKB("MemTotal") }
func DeviceAvailableMemoryKB() int { return deviceMemoryKB("MemAvailable") }
func DeviceScreenOn() bool {
	state := regexp.MustCompile(`=(.*)`).FindStringSubmatch(Shell("dumpsys window policy | grep screenState="))
	if len(state) >= 2 && (state[1] == "SCREEN_STATE_OFF" || state[1] == "0") {
		return false
	}
	return Shell("dumpsys power | grep mWakefulness=Dozing") == ""
}
func DeviceScreenUnlocked() bool { return Shell("dumpsys window policy | grep showing=true") == "" }
func DeviceScreenPower(on bool)  { DeviceSetDisplayPower(on) }
func DeviceWakeUp()              { Shell("input keyevent KEYCODE_WAKEUP") }
func DeviceReboot()              { Shell("reboot") }
func DeviceKeepScreenOn() {
	Shell("settings put system screen_off_timeout 2147483647;svc power stayon true")
}
func DeviceVibrate(ms int) {
	if ms < 0 {
		ms = 0
	}
	Shell("echo " + strconv.Itoa(ms) + ">/sys/devices/virtual/timed_output/vibrator/enable")
}
func DeviceCancelVibration() { DeviceVibrate(0) }
func DeviceNotifications() []DeviceNotification {
	values := GetNotification()
	out := make([]DeviceNotification, len(values))
	for i, v := range values {
		out[i] = DeviceNotification{PackageName: v.PackageName, Id: v.ID, Tag: v.Tag, Title: v.Title, Text: v.Text}
	}
	return out
}

var deviceVpnMu sync.Mutex

func DeviceVpnStatus() bool {
	WaitIfPaused()
	deviceVpnMu.Lock()
	defer deviceVpnMu.Unlock()
	RhinoPrepare()
	// 用系统网络能力判断，避免把残留 tun 网卡或请求日志误认成已连接 VPN。
	result := RhingEval("_autogo_device", `(function () {
  try {
   var service = android.net.IConnectivityManager.Stub.asInterface(android.os.ServiceManager.getService("connectivity"));
   if (service == null) return false;
   var networks = service.getAllNetworks();
   for (var i = 0; i < networks.length; i++) {
    var caps;
    try { caps = service.getNetworkCapabilities(networks[i], "com.android.shell", null); }
    catch (e) { try { caps = service.getNetworkCapabilities(networks[i], "com.android.shell"); }
                catch (e2) { caps = service.getNetworkCapabilities(networks[i]); } }
    if (caps != null && caps.hasTransport(4)) return true;
   }
  } catch (e) {}
  return false;
 })()`)
	return strings.TrimSpace(result) == "true"
}

var deviceWifiMu sync.Mutex

func deviceWifiStateText(text string) (enabled, known bool) {
	for _, line := range strings.Split(text, "\n") {
		switch strings.TrimSpace(line) {
		case "Wifi is enabled", "Wi-Fi is enabled":
			return true, true
		case "Wifi is disabled", "Wi-Fi is disabled":
			return false, true
		}
	}
	return false, false
}
func deviceWifiState() (enabled, known bool) {
	if on, ok := deviceWifiStateText(shellUnpaused("cmd wifi status 2>/dev/null")); ok {
		return on, true
	}
	return deviceWifiStateText(shellUnpaused("dumpsys wifi"))
}
func DeviceSetWiFiEnabled(enabled bool) bool {
	WaitIfPaused()
	deviceWifiMu.Lock()
	defer deviceWifiMu.Unlock()
	if on, known := deviceWifiState(); known && on == enabled {
		return true
	}
	action := "disable"
	if enabled {
		action = "enable"
	}
	shellUnpaused("svc wifi " + action)
	// shell 命令无输出不代表成功，必须读回实际开关状态。
	for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline); {
		if on, known := deviceWifiState(); known && on == enabled {
			return true
		}
		time.Sleep(100 * time.Millisecond)
	}
	return false
}
