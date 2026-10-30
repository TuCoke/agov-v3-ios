// Package device 提供设备信息与电源控制(仿 AutoGo device 包)。
package device

// GetClip 读系统剪贴板文本(对标 AutoGo ime.GetClipText;走 utils.dex 的 ClipboardManager)。
// 返回 (文本, 是否成功)。桥不可用/无权限返回 ("", false)。
func GetClip() (string, bool) { var r0 string; var r1 bool; return r0, r1 }

// "ok" 无内容 = 剪贴板为空

// SetClip 写系统剪贴板文本(对标 AutoGo ime.SetClipText)。
func SetClip(text string) bool { var r0 bool; return r0 }

// 桥不可用时退到 shell —— 见 SetClipShell 的注释:两条路不能都挂在桥上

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
func SetClipShell(text string) error { var r0 error; return r0 }

// shq 单引号包裹,防止文本里的特殊字符被 shell 解释。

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
func CurrentSize() (int, int) { var r0 int; var r1 int; return r0, r1 }

// 90° / 270° → 宽高对调

// Size 返回物理屏幕分辨率(优先 Override,否则 Physical)。
//
// 注意:它【不随旋转变化】。要当前朝向下的尺寸(坐标换算/投屏编码都该用那个),
// 用 CurrentSize()。
func Size() (int, int) { var r0 int; var r1 int; return r0, r1 }

// Serial 返回设备序列号。
func Serial() string { var r0 string; return r0 }

// Model 返回机型。
func Model() string { var r0 string; return r0 }

// AndroidVersion 返回系统版本号(如 "14")。
func AndroidVersion() string { var r0 string; return r0 }

// Battery 返回电量百分比(取不到返回 0)。
func Battery() int { var r0 int; return r0 }

// Wake 亮屏并常亮(svc power 免 INJECT_EVENTS,无 root 也能唤醒;插 USB 时保持常亮)。
func Wake() {}

// 真·点亮:KEYCODE_WAKEUP(224)灭屏时唤醒(不像 POWER 26 会来回切),再置充电常亮。
// 控制台"亮屏"按钮走这:原来只 svc stayon 不能把灭的屏点亮。

// Sleep 取消常亮(让其按超时自然熄屏)。
func Sleep() {}

// Foreground 返回当前前台应用(包名/Activity,简单解析)。
func Foreground() string { var r0 string; return r0 }

// --- 亮度(对标 AutoGo device 亮度族;settings 命令,agent 为 shell uid 可写)---

// GetBrightness 当前手动亮度(0~255)。
func GetBrightness() int { var r0 int; return r0 }

// GetBrightnessMode 亮度模式:0=手动,1=自动。
func GetBrightnessMode() int { var r0 int; return r0 }

// SetBrightness 设置手动亮度(0~255),先关自动亮度以免被系统改回。
func SetBrightness(v int) {}

// SetBrightnessMode 切自动/手动亮度。
func SetBrightnessMode(auto bool) {}

// --- 音量(对标 AutoGo 音量族)。stream: 3=媒体 5=通知 4=闹钟 2=铃声 ---
// 首选 utils.dex 的框架方案(scrcpy 式:AudioManager,伪装 com.android.shell 身份)——跨 ROM 稳、且 set
// 在 MIUI/HyperOS 也能用(shell 命令会被 AppOps 拦)。桥不可用则回退 `cmd media_session volume`(AOSP 通用,
// 新系统已移除 `media` 二进制;再回退老 `media volume`)。

// GetVolume 返回某音量流的 (当前值, 最大值)。
func GetVolume(stream int) (cur, max int) { return }

// "ok <cur> <max>"

// 个别老 ROM:回退老 media 命令

// 典型输出:"[V] volume is 52 in range [0..150]"

// SetVolume 设置某音量流的当前值。优先框架(MIUI 也生效);回退 shell(MIUI 无 root 会被静默拦)。
func SetVolume(stream, v int) {}

// 老 ROM 回退

// --- 电源 / 重启 / 震动 / 屏幕(对标 AutoGo device 电源族)---

// Reboot 重启设备(对标 AutoGo device.Reboot;需 root 或 REBOOT 权限,无权限则原样返回错误)。
func Reboot() error { var r0 error; return r0 }

// Vibrate 震动 ms 毫秒(对标 AutoGo device.Vibrate)。
// 首选 utils.dex 框架(Vibrator/VibratorManager,跨 ROM 稳);回退 shell:安卓12+ 服务改名 vibrator_manager
// (旧 `cmd vibrator` 已不存在,实测 HyperOS/A14),老系统再回退 `cmd vibrator`。
func Vibrate(ms int) error { var r0 error; return r0 }

// CancelVibration 取消震动(对标 AutoGo device.CancelVibration)。
// AutoGo 原做法是 Vibrate(0) 写 /sys/.../timed_output/vibrator/enable —— 该 sysfs 节点 Android 8+ 已废弃、多数机没有;
// 我们走 utils.dex 的框架 Vibrator.cancel(和本包 Vibrate 一致,更现代跨 ROM),回退 cmd。
func CancelVibration() error { var r0 error; return r0 }

// BatteryStatus 电池状态码(对标 AutoGo device.GetBatteryStatus:dumpsys battery|grep status 取码)。
// 码义:1未知 2充电 3放电 4不充 5满;取不到返回 0。
func BatteryStatus() int { var r0 int; return r0 }

// IMEList 已安装输入法 id 列表(对标 AutoGo ime.GetIMEList:ime list -a 解析 mId=)。
func IMEList() []string { var r0 []string; return r0 }

// SetIME 切换当前输入法(对标 AutoGo ime.SetCurrentIME:ime enable + ime set)。
func SetIME(id string) error { var r0 error; return r0 }

// SetDisplayPower 点亮/熄灭屏幕(对标 AutoGo device.SetDisplayPower;走 keyevent 唤醒/休眠)。
func SetDisplayPower(on bool) {}

// WAKEUP

// SLEEP

// IsScreenOn 屏幕是否亮着(对标 AutoGo device.IsScreenOn)。
// 首选 utils.dex 框架(PowerManager.isInteractive,跨 ROM 稳);回退 deviceidle 的 mScreenOn,再兜底 power Display state。
func IsScreenOn() bool { var r0 bool; return r0 }

// --- 网络 / 标识(对标 AutoGo device 标识族)---

// GetIp 局域网 IP(对标 AutoGo device.GetIp)。
func GetIp() string { var r0 string; return r0 }

// GetWifiMac WIFI-MAC(对标 AutoGo device.GetWifiMac)。
func GetWifiMac() string { var r0 string; return r0 }

// GetAndroidId 设备 Android ID(对标 AutoGo device.GetAndroidId)。
func GetAndroidId() string { var r0 string; return r0 }

// --- 内存 / 显示 / 标识 / 电池模拟 / 锁屏(对标 AutoGo device 其余族)---

// MemInfo 返回 (总内存KB, 可用内存KB),读 /proc/meminfo(对标 GetTotalMem/GetAvailMem)。
func MemInfo() (total, avail int) { return }

// Density 屏幕 DPI(wm density 的 Physical/Override)。
func Density() int { var r0 int; return r0 }

// "Physical density: 440" / "Override density: 400"

// Override 在后,覆盖 Physical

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
func Rotation() int { var r0 int; return r0 }

// "ROTATION_90" → "90"

// normRotation 把 0/90/180/270 和 0/1/2/3 两种写法统一成 0..3。
// 不同 ROM 给的形式不一样,而调用方只关心"转了几个直角"。

// Imei 设备 IMEI(对标 GetImei)。安卓10+ 对普通/shell 身份基本封禁,多半取不到,best-effort。
func Imei() string { var r0 string; return r0 }

// iphonesubinfo 在部分 ROM 会卡住(binder 等待 telephony 服务),必须带超时,
// 否则聚合查询(device_info)被它一个拖死。取不到就算了(安卓10+ 本就多半封禁)。

// SetBattery 模拟电量/状态(对标 SetBatteryLevel/SetBatteryStatus)。level 0-100(<0 不改);
// status:1没充电 2充电中 3没插 4不充 5充满(<=0 不改)。shell 可 `dumpsys battery set`。
func SetBattery(level, status int) {}

// ResetBattery 取消电池模拟,恢复真实值。
func ResetBattery() {}

// ScreenUnlocked 屏幕是否已解锁(!锁屏显示)。走 utils.dex 的 KeyguardManager;桥不可用回退 dumpsys。
func ScreenUnlocked() bool { var r0 bool; return r0 }

// locked=true → 未解锁

// ...=false → 没锁 = 已解锁

// Notification 一条通知(对标 AutoGo device.Notification)。
type Notification struct {
	Pkg   string `json:"pkg"`
	Title string `json:"title"`
	Text  string `json:"text"`
}

// Notifications 读当前通知(对标 GetNotification)。shell 用 `dumpsys notification --noredact` 解析,
// best-effort(格式随 ROM/版本变;要更全需 NotificationListenerService 授权,待做)。
func Notifications() []Notification { var r0 []Notification; return r0 }

// extractAfter 取 key 后到下一个空格的 token(如 pkg=com.x)。

// stringField 解析 dumpsys 的 `key=String (值)` 或 `key=值`,取括号内/等号后内容。

// parseServiceCallString 从 `service call` 的 Parcel 十六进制输出里拼出字符串(粗解,取可见 ASCII)。

// 行形如: 0x00000000: 00000000 0038002e ... '.....8.9.8...'

// settingGet 读一条系统设置(settings get <ns> <key>)。

// firstInt 取字符串开头(跳过空白)的第一段整数文本。
