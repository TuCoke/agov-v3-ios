// Package device 提供设备信息与电源控制(仿 AutoGo device 包)。
package device

import (
	"encoding/base64"
	"fmt"
	"strconv"
	"strings"
	"time"

	"autogov1/v2/device/android/input"
	"autogov1/v2/device/android/system/shell"
)

// GetClip 读系统剪贴板文本(对标 AutoGo ime.GetClipText;走 utils.dex 的 ClipboardManager)。
// 返回 (文本, 是否成功)。桥不可用/无权限返回 ("", false)。
func GetClip() (string, bool) {
	reply, ok := motion.UtilsExec("dev.clipget")
	if !ok {
		return "", false
	}
	sp := strings.IndexByte(reply, ' ')
	if sp < 0 {
		return "", true // "ok" 无内容 = 剪贴板为空
	}
	raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(reply[sp+1:]))
	if err != nil {
		return "", false
	}
	return string(raw), true
}

// SetClip 写系统剪贴板文本(对标 AutoGo ime.SetClipText)。
func SetClip(text string) bool {
	if _, ok := motion.UtilsExec("dev.clipset " + base64.StdEncoding.EncodeToString([]byte(text))); ok {
		return true
	}
	// 桥不可用时退到 shell —— 见 SetClipShell 的注释:两条路不能都挂在桥上
	return SetClipShell(text) == nil
}

// SetClipShell 尝试用纯 shell 设系统剪贴板。
//
// ⚠️ 实测结论:这条路在【任何】Android 版本上都走不通,保留它只为如实报错。
//
// 2026-08-10 在 Android 14(2206122SC / HyperOS)和 Android 9(雷电)上都验证过:
//
//	service list  → 74 clipboard: [android.content.IClipboard]   服务存在
//	cmd -l        → clipboard                                     命令已注册
//	cmd clipboard → No shell command implementation               但【没有实现】
//
// 也就是说 ClipboardManagerService 注册了 shell 命令入口却没实现 onShellCommand。
// 网上流传的"Android 10+ 支持 cmd clipboard"是误传,我照着写过一版,白写。
//
// 真正能设系统剪贴板的只有两条:① Java ClipboardManager(需 app 上下文或 app_process
// —— 就是我们的 utils 桥,AutoGo 也走这条);② root 下 service call 塞序列化 ClipData。
// 所以桥不可用时,中文输入的独立出路只剩输入法方案(ADBKeyboard),见 memory。
func SetClipShell(text string) error {
	out, err := shell.Out("cmd clipboard set-text " + shq(text))
	if err != nil || strings.Contains(out, "No shell command implementation") {
		return fmt.Errorf("系统不支持用 shell 设剪贴板(cmd clipboard 未实现)—— 需要 utils 桥或输入法方案: %v %s",
			err, strings.TrimSpace(out))
	}
	if o := strings.TrimSpace(out); o != "" && strings.Contains(strings.ToLower(o), "exception") {
		return fmt.Errorf("cmd clipboard 被系统拒绝: %s", o)
	}
	return nil
}

// shq 单引号包裹,防止文本里的特殊字符被 shell 解释。
func shq(s string) string { return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'" }

// CurrentSize 返回【当前朝向】下的屏幕尺寸 —— 横屏时宽高是调过来的。
//
// 这才是坐标换算和投屏编码该用的值。Size() 给的是【物理】尺寸,永远是
// "1440x3200" 这一组,屏幕转了它一动不动:
//
//	物理(wm size):  1440x3200      ← 不变
//	当前(dumpsys):  cur=3200x1440  ← 横屏时是这个
//
// 用物理尺寸的后果:
//   - 点击:归一化 (0.5,0.1) 按竖屏算,横屏 App 里落到完全不同的像素上,点不中
//   - 投屏:screenrecord 拿到竖的 --size 去编码横屏画面,等比塞进去再补黑边,
//     表现就是"打开某些 App 后画面成了中间一条,上下大片黑"
//
// 实现上不去解析 `dumpsys window displays` 里的 cur=WxH:那行格式在各 ROM 上
// 差异大(还夹着 app=/rng= 等一堆字段),而"物理尺寸 + 旋转角度"两个都简单稳定,
// 交换一下就得到答案。
func CurrentSize() (int, int) {
	w, h := Size()
	if r := Rotation(); r == 1 || r == 3 { // 90° / 270° → 宽高对调
		w, h = h, w
	}
	return w, h
}

// Size 返回物理屏幕分辨率(优先 Override,否则 Physical)。
//
// 注意:它【不随旋转变化】。要当前朝向下的尺寸(坐标换算/投屏编码都该用那个),
// 用 CurrentSize()。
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
func Wake() {
	// 真·点亮:KEYCODE_WAKEUP(224)灭屏时唤醒(不像 POWER 26 会来回切),再置充电常亮。
	// 控制台"亮屏"按钮走这:原来只 svc stayon 不能把灭的屏点亮。
	_ = shell.Run("input keyevent 224")
	_ = shell.Run("svc power stayon true")
}

// Sleep 取消常亮(让其按超时自然熄屏)。
func Sleep() { _ = shell.Run("svc power stayon false") }

// Foreground 返回当前前台应用(包名/Activity,简单解析)。
func Foreground() string {
	s, _ := shell.Out("dumpsys window | grep mCurrentFocus")
	return strings.TrimSpace(s)
}

// --- 亮度(对标 AutoGo device 亮度族;settings 命令,agent 为 shell uid 可写)---

// GetBrightness 当前手动亮度(0~255)。
func GetBrightness() int { return atoiSafe(settingGet("system", "screen_brightness")) }

// GetBrightnessMode 亮度模式:0=手动,1=自动。
func GetBrightnessMode() int { return atoiSafe(settingGet("system", "screen_brightness_mode")) }

// SetBrightness 设置手动亮度(0~255),先关自动亮度以免被系统改回。
func SetBrightness(v int) {
	_ = shell.Run("settings put system screen_brightness_mode 0")
	_ = shell.Run("settings put system screen_brightness " + strconv.Itoa(clampInt(v, 0, 255)))
}

// SetBrightnessMode 切自动/手动亮度。
func SetBrightnessMode(auto bool) {
	m := "0"
	if auto {
		m = "1"
	}
	_ = shell.Run("settings put system screen_brightness_mode " + m)
}

// --- 音量(对标 AutoGo 音量族)。stream: 3=媒体 5=通知 4=闹钟 2=铃声 ---
// 首选 utils.dex 的框架方案(scrcpy 式:AudioManager,伪装 com.android.shell 身份)——跨 ROM 稳、且 set
// 在 MIUI/HyperOS 也能用(shell 命令会被 AppOps 拦)。桥不可用则回退 `cmd media_session volume`(AOSP 通用,
// 新系统已移除 `media` 二进制;再回退老 `media volume`)。

// GetVolume 返回某音量流的 (当前值, 最大值)。
func GetVolume(stream int) (cur, max int) {
	if reply, ok := motion.UtilsExec(fmt.Sprintf("dev.volget %d", stream)); ok {
		f := strings.Fields(reply) // "ok <cur> <max>"
		if len(f) >= 3 {
			return atoiSafe(f[1]), atoiSafe(f[2])
		}
	}
	s, _ := shell.Out(fmt.Sprintf("cmd media_session volume --stream %d --get 2>&1", stream))
	if !strings.Contains(s, "volume is") { // 个别老 ROM:回退老 media 命令
		s, _ = shell.Out(fmt.Sprintf("media volume --stream %d --get 2>&1", stream))
	}
	// 典型输出:"[V] volume is 52 in range [0..150]"
	if i := strings.Index(s, "volume is "); i >= 0 {
		cur = atoiSafe(firstInt(s[i+len("volume is "):]))
	}
	if i := strings.LastIndex(s, ".."); i >= 0 {
		max = atoiSafe(firstInt(s[i+2:]))
	}
	return
}

// SetVolume 设置某音量流的当前值。优先框架(MIUI 也生效);回退 shell(MIUI 无 root 会被静默拦)。
func SetVolume(stream, v int) {
	if _, ok := motion.UtilsExec(fmt.Sprintf("dev.volset %d %d", stream, v)); ok {
		return
	}
	if err := shell.Run(fmt.Sprintf("cmd media_session volume --stream %d --set %d 2>/dev/null", stream, v)); err != nil {
		_ = shell.Run(fmt.Sprintf("media volume --stream %d --set %d 2>/dev/null", stream, v)) // 老 ROM 回退
	}
}

// --- 电源 / 重启 / 震动 / 屏幕(对标 AutoGo device 电源族)---

// Reboot 重启设备(对标 AutoGo device.Reboot;需 root 或 REBOOT 权限,无权限则原样返回错误)。
func Reboot() error { return shell.Run("svc power reboot 2>/dev/null || reboot") }

// Vibrate 震动 ms 毫秒(对标 AutoGo device.Vibrate)。
// 首选 utils.dex 框架(Vibrator/VibratorManager,跨 ROM 稳);回退 shell:安卓12+ 服务改名 vibrator_manager
// (旧 `cmd vibrator` 已不存在,实测 HyperOS/A14),老系统再回退 `cmd vibrator`。
func Vibrate(ms int) error {
	if _, ok := motion.UtilsExec(fmt.Sprintf("dev.vibrate %d", ms)); ok {
		return nil
	}
	return shell.Run(fmt.Sprintf(
		"cmd vibrator_manager synced oneshot %d 2>/dev/null || cmd vibrator vibrate %d 2>/dev/null", ms, ms))
}

// CancelVibration 取消震动(对标 AutoGo device.CancelVibration)。
// AutoGo 原做法是 Vibrate(0) 写 /sys/.../timed_output/vibrator/enable —— 该 sysfs 节点 Android 8+ 已废弃、多数机没有;
// 我们走 utils.dex 的框架 Vibrator.cancel(和本包 Vibrate 一致,更现代跨 ROM),回退 cmd。
func CancelVibration() error {
	if _, ok := motion.UtilsExec("dev.vibcancel"); ok {
		return nil
	}
	return shell.Run("cmd vibrator_manager cancel 2>/dev/null || cmd vibrator cancel 2>/dev/null")
}

// BatteryStatus 电池状态码(对标 AutoGo device.GetBatteryStatus:dumpsys battery|grep status 取码)。
// 码义:1未知 2充电 3放电 4不充 5满;取不到返回 0。
func BatteryStatus() int {
	s, _ := shell.Out("dumpsys battery 2>/dev/null | grep status")
	for _, line := range strings.Split(s, "\n") {
		if i := strings.Index(line, "status:"); i >= 0 {
			return atoiSafe(firstInt(line[i+len("status:"):]))
		}
	}
	return 0
}

// IMEList 已安装输入法 id 列表(对标 AutoGo ime.GetIMEList:ime list -a 解析 mId=)。
func IMEList() []string {
	s, _ := shell.Out("ime list -a 2>/dev/null | grep mId")
	var out []string
	for _, line := range strings.Split(s, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "mId=") {
			out = append(out, strings.SplitN(strings.TrimPrefix(line, "mId="), " ", 2)[0])
		}
	}
	return out
}

// SetIME 切换当前输入法(对标 AutoGo ime.SetCurrentIME:ime enable + ime set)。
func SetIME(id string) error {
	_ = shell.Run("ime enable " + id + " 2>/dev/null")
	return shell.Run("ime set " + id + " 2>/dev/null")
}

// SetDisplayPower 点亮/熄灭屏幕(对标 AutoGo device.SetDisplayPower;走 keyevent 唤醒/休眠)。
func SetDisplayPower(on bool) {
	if on {
		_ = shell.Run("input keyevent 224") // WAKEUP
	} else {
		_ = shell.Run("input keyevent 223") // SLEEP
	}
}

// IsScreenOn 屏幕是否亮着(对标 AutoGo device.IsScreenOn)。
// 首选 utils.dex 框架(PowerManager.isInteractive,跨 ROM 稳);回退 deviceidle 的 mScreenOn,再兜底 power Display state。
func IsScreenOn() bool {
	if reply, ok := motion.UtilsExec("dev.screen"); ok {
		return strings.Contains(reply, "true")
	}
	if s, _ := shell.Out("dumpsys deviceidle | grep -m1 mScreenOn"); strings.Contains(s, "mScreenOn=true") {
		return true
	}
	s, _ := shell.Out("dumpsys power | grep -m1 'Display Power'")
	return strings.Contains(s, "state=ON")
}

// --- 网络 / 标识(对标 AutoGo device 标识族)---

// GetIp 局域网 IP(对标 AutoGo device.GetIp)。
func GetIp() string {
	s, _ := shell.Out("ip -f inet addr show wlan0 2>/dev/null")
	for _, line := range strings.Split(s, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "inet ") {
			f := strings.Fields(line)
			if len(f) >= 2 {
				return strings.SplitN(f[1], "/", 2)[0]
			}
		}
	}
	return ""
}

// GetWifiMac WIFI-MAC(对标 AutoGo device.GetWifiMac)。
func GetWifiMac() string {
	s, _ := shell.Out("cat /sys/class/net/wlan0/address 2>/dev/null")
	return strings.TrimSpace(s)
}

// GetAndroidId 设备 Android ID(对标 AutoGo device.GetAndroidId)。
func GetAndroidId() string { return settingGet("secure", "android_id") }

// --- 内存 / 显示 / 标识 / 电池模拟 / 锁屏(对标 AutoGo device 其余族)---

// MemInfo 返回 (总内存KB, 可用内存KB),读 /proc/meminfo(对标 GetTotalMem/GetAvailMem)。
func MemInfo() (total, avail int) {
	s, _ := shell.Out("cat /proc/meminfo")
	for _, line := range strings.Split(s, "\n") {
		f := strings.Fields(line)
		if len(f) >= 2 {
			switch f[0] {
			case "MemTotal:":
				total = atoiSafe(f[1])
			case "MemAvailable:":
				avail = atoiSafe(f[1])
			}
		}
	}
	return
}

// Density 屏幕 DPI(wm density 的 Physical/Override)。
func Density() int {
	s, _ := shell.Out("wm density")
	// "Physical density: 440" / "Override density: 400"
	d := 0
	for _, line := range strings.Split(s, "\n") {
		if i := strings.Index(line, "density:"); i >= 0 {
			if v := atoiSafe(firstInt(strings.TrimSpace(line[i+8:]))); v > 0 {
				d = v // Override 在后,覆盖 Physical
			}
		}
	}
	return d
}

// Rotation 屏幕旋转,返回 0/1/2/3(0=竖 1=右横90° 2=倒竖180° 3=左横270°)。读不到按 0。
//
// 先读 `dumpsys display` 的 mCurrentOrientation —— 它单独成行、值就是 0..3,最好解析。
// HyperOS/A14 上实测干净:"    mCurrentOrientation=1"。
//
// 退回 `dumpsys window` 时要格外小心,原来那版在这台机器上是【坏的】:
// 它 grep 到的是一整行 overrideConfig={...},里面塞着 mBounds=Rect(0, 0 - 3200, 1440)、
// 1.0、560dpi 等一堆数字,而 mRotation 的值还是 "ROTATION_90" 这种【字符串】——
// 从中 firstInt 出来的数根本不是旋转角。所以这里改成:既认 "ROTATION_90" 文字形式,
// 也认裸数字;拿到 90/180/270 再折算成 1/2/3。
func Rotation() int {
	if s, _ := shell.Out("dumpsys display 2>/dev/null | grep -m1 mCurrentOrientation"); s != "" {
		if i := strings.Index(s, "mCurrentOrientation="); i >= 0 {
			if n, err := strconv.Atoi(strings.Fields(strings.TrimSpace(s[i+len("mCurrentOrientation="):]))[0]); err == nil {
				return normRotation(n)
			}
		}
	}
	s, _ := shell.Out("dumpsys window 2>/dev/null | grep -m1 -oE '(mRotation|mCurrentRotation)=[A-Z_0-9]+'")
	if i := strings.Index(s, "="); i >= 0 {
		v := strings.TrimSpace(s[i+1:])
		v = strings.TrimPrefix(v, "ROTATION_") // "ROTATION_90" → "90"
		if n, err := strconv.Atoi(firstInt(v)); err == nil {
			return normRotation(n)
		}
	}
	return 0
}

// normRotation 把 0/90/180/270 和 0/1/2/3 两种写法统一成 0..3。
// 不同 ROM 给的形式不一样,而调用方只关心"转了几个直角"。
func normRotation(n int) int {
	switch n {
	case 0, 1, 2, 3:
		return n
	case 90:
		return 1
	case 180:
		return 2
	case 270:
		return 3
	}
	return 0
}

// Imei 设备 IMEI(对标 GetImei)。安卓10+ 对普通/shell 身份基本封禁,多半取不到,best-effort。
func Imei() string {
	// iphonesubinfo 在部分 ROM 会卡住(binder 等待 telephony 服务),必须带超时,
	// 否则聚合查询(device_info)被它一个拖死。取不到就算了(安卓10+ 本就多半封禁)。
	s, _ := shell.OutCtx("service call iphonesubinfo 1 s16 com.android.shell 2>/dev/null", 1500*time.Millisecond)
	return parseServiceCallString(s)
}

// SetBattery 模拟电量/状态(对标 SetBatteryLevel/SetBatteryStatus)。level 0-100(<0 不改);
// status:1没充电 2充电中 3没插 4不充 5充满(<=0 不改)。shell 可 `dumpsys battery set`。
func SetBattery(level, status int) {
	if level >= 0 {
		_ = shell.Run("dumpsys battery set level " + strconv.Itoa(level))
	}
	if status > 0 {
		_ = shell.Run("dumpsys battery set status " + strconv.Itoa(status))
	}
}

// ResetBattery 取消电池模拟,恢复真实值。
func ResetBattery() { _ = shell.Run("dumpsys battery reset") }

// ScreenUnlocked 屏幕是否已解锁(!锁屏显示)。走 utils.dex 的 KeyguardManager;桥不可用回退 dumpsys。
func ScreenUnlocked() bool {
	if reply, ok := motion.UtilsExec("dev.locked"); ok {
		return !strings.Contains(reply, "true") // locked=true → 未解锁
	}
	s, _ := shell.Out("dumpsys window 2>/dev/null | grep -m1 -iE 'mDreamingLockscreen|keyguardShowing|mKeyguardShowing'")
	return strings.Contains(strings.ToLower(s), "false") // ...=false → 没锁 = 已解锁
}

// Notification 一条通知(对标 AutoGo device.Notification)。
type Notification struct {
	Pkg   string `json:"pkg"`
	Title string `json:"title"`
	Text  string `json:"text"`
}

// Notifications 读当前通知(对标 GetNotification)。shell 用 `dumpsys notification --noredact` 解析,
// best-effort(格式随 ROM/版本变;要更全需 NotificationListenerService 授权,待做)。
func Notifications() []Notification {
	s, _ := shell.Out("dumpsys notification --noredact 2>/dev/null")
	var out []Notification
	var cur *Notification
	for _, line := range strings.Split(s, "\n") {
		t := strings.TrimSpace(line)
		if strings.HasPrefix(t, "NotificationRecord(") {
			if cur != nil && (cur.Title != "" || cur.Text != "") {
				out = append(out, *cur)
			}
			cur = &Notification{Pkg: extractAfter(t, "pkg=")}
		} else if cur != nil {
			if v := stringField(t, "android.title="); v != "" {
				cur.Title = v
			} else if v := stringField(t, "android.text="); v != "" {
				cur.Text = v
			}
		}
	}
	if cur != nil && (cur.Title != "" || cur.Text != "") {
		out = append(out, *cur)
	}
	return out
}

// extractAfter 取 key 后到下一个空格的 token(如 pkg=com.x)。
func extractAfter(s, key string) string {
	if i := strings.Index(s, key); i >= 0 {
		rest := s[i+len(key):]
		if j := strings.IndexByte(rest, ' '); j >= 0 {
			return rest[:j]
		}
		return rest
	}
	return ""
}

// stringField 解析 dumpsys 的 `key=String (值)` 或 `key=值`,取括号内/等号后内容。
func stringField(s, key string) string {
	i := strings.Index(s, key)
	if i < 0 {
		return ""
	}
	rest := strings.TrimSpace(s[i+len(key):])
	if strings.HasPrefix(rest, "String (") {
		rest = rest[len("String ("):]
		if j := strings.LastIndexByte(rest, ')'); j >= 0 {
			return strings.TrimSpace(rest[:j])
		}
	}
	return rest
}

// parseServiceCallString 从 `service call` 的 Parcel 十六进制输出里拼出字符串(粗解,取可见 ASCII)。
func parseServiceCallString(s string) string {
	var b strings.Builder
	for _, line := range strings.Split(s, "\n") {
		// 行形如: 0x00000000: 00000000 0038002e ... '.....8.9.8...'
		if i := strings.LastIndex(line, "'"); i > 0 {
			if j := strings.Index(line, "'"); j >= 0 && j < i {
				seg := line[j+1 : i]
				for _, r := range seg {
					if r >= '0' && r <= '9' || r >= 'A' && r <= 'F' || r >= 'a' && r <= 'f' {
						b.WriteRune(r)
					}
				}
			}
		}
	}
	return strings.TrimSpace(b.String())
}

// settingGet 读一条系统设置(settings get <ns> <key>)。
func settingGet(ns, key string) string {
	s, _ := shell.Out("settings get " + ns + " " + key)
	s = strings.TrimSpace(s)
	if s == "null" {
		return ""
	}
	return s
}

func atoiSafe(s string) int {
	n, _ := strconv.Atoi(strings.TrimSpace(s))
	return n
}

// firstInt 取字符串开头(跳过空白)的第一段整数文本。
func firstInt(s string) string {
	s = strings.TrimSpace(s)
	i := 0
	for i < len(s) && s[i] >= '0' && s[i] <= '9' {
		i++
	}
	return s[:i]
}

func clampInt(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
