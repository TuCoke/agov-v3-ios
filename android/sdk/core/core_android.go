//go:build android

// Package core 设备底层能力（对标 AutoGo 2.x 的 core 包：把截图/shell/输入/应用/UI 树
// 收到一处，尽量不经过 utils.dex 桥）。
//
// 当前实现基于 shell 命令（screencap / input / pm / am / uiautomator），
// 在 adb 可执行文件与 APK 壳两种形态下都能用；后续接 JNI 时只换本包内部实现。
package core

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"gomaton.dev/sdk/internal/bridge"
	"gomaton.dev/sdk/internal/dev"
)

// Size 屏幕像素宽高。
func Size() (int, int) { return dev.Size() }

// Shell 执行一条 shell 命令，返回命令输出。
func Shell(cmd string) string { output, _ := dev.Shell(cmd); return output }

// Screenshot 截屏成 PNG 字节（targetW<=0 用原宽，quality 1..100）。
func Screenshot(targetW, quality int) []byte { return dev.Screenshot(targetW, quality) }

// Gray 抓一帧灰度图（与 images.CaptureGray 同一链路）。
func Gray() ([]byte, int, int, error) { return dev.ScreencapGray() }

// Tap 点击像素坐标。
func Tap(x, y int) error {
	_, err := dev.Shell(fmt.Sprintf("input tap %d %d", x, y))
	return err
}

// Swipe 滑动；durMs<=0 取 300ms。
func Swipe(x1, y1, x2, y2, durMs int) error {
	if durMs <= 0 {
		durMs = 300
	}
	_, err := dev.Shell(fmt.Sprintf("input swipe %d %d %d %d %d", x1, y1, x2, y2, durMs))
	return err
}

// LongPress 长按；durMs<=0 取 600ms。
func LongPress(x, y, durMs int) error {
	if durMs <= 0 {
		durMs = 600
	}
	return Swipe(x, y, x, y, durMs)
}

// Key 发一个按键码（如 3=Home, 4=Back, 26=Power）。
func Key(code int) error {
	_, err := dev.Shell(fmt.Sprintf("input keyevent %d", code))
	return err
}

// Text 输入文本（空格与特殊字符做转义）。
func Text(s string) error {
	esc := strings.ReplaceAll(s, " ", "%s")
	esc = strings.ReplaceAll(esc, "'", "'\\''")
	_, err := dev.Shell(fmt.Sprintf("input text '%s'", esc))
	return err
}

// AppList 列出第三方应用包名。
func AppList() []string {
	out, err := dev.Shell("pm list packages -3")
	if err != nil {
		return nil
	}
	var pkgs []string
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "package:") {
			pkgs = append(pkgs, strings.TrimPrefix(line, "package:"))
		}
	}
	return pkgs
}

// Installed 应用是否已安装。
func Installed(pkg string) bool {
	out, err := dev.Shell("pm list packages " + pkg)
	return err == nil && strings.Contains(out, "package:"+pkg)
}

// Launch 启动应用（monkey，不依赖具体 Activity）。
func Launch(pkg string) error {
	_, err := dev.Shell(fmt.Sprintf("monkey -p %s -c android.intent.category.LAUNCHER 1", pkg))
	return err
}

// Stop 强制停止应用。
func Stop(pkg string) error {
	_, err := dev.Shell("am force-stop " + pkg)
	return err
}

// Foreground 当前前台包名（dumpsys 解析；拿不到返回空串）。
func Foreground() string {
	out, err := dev.Shell("dumpsys activity activities | grep -m1 mResumedActivity")
	if err != nil || out == "" {
		return ""
	}
	// 形如：mResumedActivity: ActivityRecord{... u0 com.xxx/.MainActivity t123}
	if i := strings.Index(out, "u0 "); i >= 0 {
		rest := out[i+3:]
		if j := strings.IndexAny(rest, " \t"); j > 0 {
			pkg := rest[:j]
			if k := strings.IndexByte(pkg, '/'); k > 0 {
				return pkg[:k]
			}
			return pkg
		}
	}
	return ""
}

// UiDump 导出 UI 树 XML。uiautomator 在部分机型上不往 /dev/tty 打，
// 统一落文件再读，兼容性最好。
func UiDump() (string, error) {
	path := "/data/local/tmp/agov-ui.xml"
	out, err := dev.Shell("uiautomator dump " + path + " >/dev/null 2>&1; cat " + path)
	if err != nil {
		return "", err
	}
	if i := strings.Index(out, "<?xml"); i >= 0 {
		return out[i:], nil
	}
	return out, nil
}

// UiTap 按文本找节点并点击其中心（找不到返回错误）。
func UiTap(text string) error {
	xml, err := UiDump()
	if err != nil {
		return err
	}
	if xml == "" {
		return fmt.Errorf("UI 树为空")
	}
	// 粗解析：找 text="..." 且带 bounds="[x1,y1][x2,y2]" 的节点
	idx := strings.Index(xml, `text="`+text+`"`)
	if idx < 0 {
		return fmt.Errorf("找不到文本为 %q 的节点", text)
	}
	tail := xml[idx:]
	bi := strings.Index(tail, `bounds="[`)
	if bi < 0 {
		return fmt.Errorf("节点 %q 没有 bounds", text)
	}
	rest := tail[bi+len(`bounds="[`):]
	end := strings.Index(rest, `]"`)
	if end < 0 {
		return fmt.Errorf("bounds 解析失败")
	}
	parts := strings.Split(rest[:end], "][")
	if len(parts) != 2 {
		return fmt.Errorf("bounds 格式异常: %s", rest[:end])
	}
	p1 := strings.Split(parts[0], ",")
	p2 := strings.Split(parts[1], ",")
	if len(p1) != 2 || len(p2) != 2 {
		return fmt.Errorf("bounds 坐标异常: %s", rest[:end])
	}
	x1, e1 := strconv.Atoi(p1[0])
	y1, e2 := strconv.Atoi(p1[1])
	x2, e3 := strconv.Atoi(p2[0])
	y2, e4 := strconv.Atoi(p2[1])
	if e1 != nil || e2 != nil || e3 != nil || e4 != nil {
		return fmt.Errorf("bounds 坐标转换失败: %s", rest[:end])
	}
	return Tap((x1+x2)/2, (y1+y2)/2)
}

// Sleep 毫秒级等待（脚本里比 time.Sleep 好读）。
func Sleep(ms int) { time.Sleep(time.Duration(ms) * time.Millisecond) }

// Battery 电量百分比（-1 表示取不到）。
func Battery() int {
	out, err := dev.Shell("dumpsys battery | grep level")
	if err != nil {
		return -1
	}
	if i := strings.IndexByte(out, ':'); i >= 0 {
		if v, err := strconv.Atoi(strings.TrimSpace(out[i+1:])); err == nil {
			return v
		}
	}
	return -1
}

// KeepAlive 1px 悬浮窗保活（对标 AutoGo 的 autoRefresh.js）：
// 加一个 1x1 透明、不可点、不可聚焦的 overlay，并每 500ms 抖动一次尺寸，
// 让系统认为进程仍可见，从而不回收 UiAutomation / 无障碍连接。
func KeepAlive(on bool) bool {
	cmd := "keepalive.stop"
	if on {
		cmd = "keepalive.start"
	}
	r, ok := bridge.Exec(cmd)
	return ok && strings.HasPrefix(r, "ok")
}
