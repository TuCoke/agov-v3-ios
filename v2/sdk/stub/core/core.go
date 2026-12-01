// Package core 设备底层能力（对标 AutoGo 2.x 的 core 包：把截图/shell/输入/应用/UI 树
// 收到一处，尽量不经过 utils.dex 桥）。
//
// 当前实现基于 shell 命令（screencap / input / pm / am / uiautomator），
// 在 adb 可执行文件与 APK 壳两种形态下都能用；后续接 JNI 时只换本包内部实现。
package core

// Size 屏幕像素宽高。
func Size() (int, int) { var r0 int; var r1 int; return r0, r1 }

// Shell 执行一条 shell 命令，返回 stdout（已 TrimSpace）。
func Shell(cmd string) (string, error) { var r0 string; var r1 error; return r0, r1 }

// Screenshot 截屏成 PNG 字节（targetW<=0 用原宽，quality 1..100）。
func Screenshot(targetW, quality int) []byte { var r0 []byte; return r0 }

// Gray 抓一帧灰度图（与 images.CaptureGray 同一链路）。
func Gray() ([]byte, int, int, error) {
	var r0 []byte
	var r1 int
	var r2 int
	var r3 error
	return r0, r1, r2, r3
}

// Tap 点击像素坐标。
func Tap(x, y int) error { var r0 error; return r0 }

// Swipe 滑动；durMs<=0 取 300ms。
func Swipe(x1, y1, x2, y2, durMs int) error { var r0 error; return r0 }

// LongPress 长按；durMs<=0 取 600ms。
func LongPress(x, y, durMs int) error { var r0 error; return r0 }

// Key 发一个按键码（如 3=Home, 4=Back, 26=Power）。
func Key(code int) error { var r0 error; return r0 }

// Text 输入文本（空格与特殊字符做转义）。
func Text(s string) error { var r0 error; return r0 }

// AppList 列出第三方应用包名。
func AppList() []string { var r0 []string; return r0 }

// Installed 应用是否已安装。
func Installed(pkg string) bool { var r0 bool; return r0 }

// Launch 启动应用（monkey，不依赖具体 Activity）。
func Launch(pkg string) error { var r0 error; return r0 }

// Stop 强制停止应用。
func Stop(pkg string) error { var r0 error; return r0 }

// Foreground 当前前台包名（dumpsys 解析；拿不到返回空串）。
func Foreground() string { var r0 string; return r0 }

// 形如：mResumedActivity: ActivityRecord{... u0 com.xxx/.MainActivity t123}

// UiDump 导出 UI 树 XML。uiautomator 在部分机型上不往 /dev/tty 打，
// 统一落文件再读，兼容性最好。
func UiDump() (string, error) { var r0 string; var r1 error; return r0, r1 }

// UiTap 按文本找节点并点击其中心（找不到返回错误）。
func UiTap(text string) error { var r0 error; return r0 }

// 粗解析：找 text="..." 且带 bounds="[x1,y1][x2,y2]" 的节点

// Sleep 毫秒级等待（脚本里比 time.Sleep 好读）。
func Sleep(ms int) {}

// Battery 电量百分比（-1 表示取不到）。
func Battery() int { var r0 int; return r0 }

// KeepAlive 1px 悬浮窗保活（对标 AutoGo 的 autoRefresh.js）：
// 加一个 1x1 透明、不可点、不可聚焦的 overlay，并每 500ms 抖动一次尺寸，
// 让系统认为进程仍可见，从而不回收 UiAutomation / 无障碍连接。
func KeepAlive(on bool) bool { var r0 bool; return r0 }
