//go:build android

// Package motion 触控与按键。坐标为屏幕像素。
// 实现是【胶水】:命令发给 utils.dex 框架桥(injectInputEvent,低延迟、多指、跨 ROM);
// 桥不可用时回退 input 命令。拟人滑动曲线在 dex(二进制)里做。
package motion

import (
	"encoding/base64"
	"fmt"
	"gomaton.dev/sdk/internal/displayid"
	"log"
	"os"
	"strings"
	"time"

	"gomaton.dev/sdk/internal/bridge"
	"gomaton.dev/sdk/internal/dev"
	"gomaton.dev/sdk/internal/frame"
	"gomaton.dev/sdk/internal/inputdevice"
)

func b64(s string) string { return base64.StdEncoding.EncodeToString([]byte(s)) }

// Init 探测桥是否就绪(不调也会在首次操作时自动连接/拉起)。返回是否拿到低延迟注入(桥)。
func Init() bool { return bridge.Available() }

// HasInjector 当前是否有低延迟注入(桥可用)。
func HasInjector() bool { return bridge.Available() }

// Tap 点击像素坐标 (x, y)。
func Tap(x, y int) {
	defer frame.Invalidate(0)
	if handled, _ := inputdevice.Swipe(0, x, y, x, y, 20, 0, false); handled {
		return
	}
	if reply, ok := bridge.Exec(fmt.Sprintf("t %d %d", x, y)); ok || reply == bridge.UnknownReply {
		return
	}
	_ = dev.Run(fmt.Sprintf("input tap %d %d", x, y))
}

// LongPress 长按;durMs<=0 取 600ms。
func LongPress(x, y, durMs int) {
	defer frame.Invalidate(0)
	if durMs <= 0 {
		durMs = 600
	}
	if handled, _ := inputdevice.Swipe(0, x, y, x, y, durMs, 0, false); handled {
		return
	}
	if reply, ok := bridge.Exec(fmt.Sprintf("d %d %d 0", x, y)); ok {
		time.Sleep(time.Duration(durMs) * time.Millisecond)
		bridge.Exec(fmt.Sprintf("u %d %d 0", x, y))
		return
	} else if reply == bridge.UnknownReply {
		return
	}
	_ = dev.Run(fmt.Sprintf("input swipe %d %d %d %d %d", x, y, x, y, durMs))
}

// Swipe slides between two points in duration milliseconds. Display 0 is the main screen.
func Swipe(x1, y1, x2, y2, duration, fingerID int, displayIDs ...int) {
	displayId := displayid.First(displayIDs)
	_ = swipe(x1, y1, x2, y2, duration, fingerID, displayId)
}

// TouchDown starts a pointer on displayId. Display 0 selects the main screen.
func TouchDown(x, y, fingerID int, displayIDs ...int) {
	displayId := displayid.First(displayIDs)
	touch("d", x, y, fingerID, displayId)
}

// TouchMove moves an active pointer on the selected display.
func TouchMove(x, y, fingerID int, displayIDs ...int) {
	displayId := displayid.First(displayIDs)
	touch("m", x, y, fingerID, displayId)
}

// TouchUp releases an active pointer on the selected display.
func TouchUp(x, y, fingerID int, displayIDs ...int) {
	displayId := displayid.First(displayIDs)
	touch("u", x, y, fingerID, displayId)
}

func touch(action string, x, y, fingerID, displayId int) bool {
	defer frame.Invalidate(displayId)
	if x < 0 || y < 0 || fingerID < 0 || fingerID > 9 || displayId < 0 {
		return false
	}
	args := fmt.Sprintf("%s %d %d %d", action, x, y, fingerID)
	if handled, ok := inputdevice.Touch(displayId, action, x, y, fingerID); handled {
		return ok
	}
	if displayId == 0 {
		_, ok := bridge.Exec(args)
		inputdevice.FallbackResult(displayId, action, fingerID, ok)
		return ok
	}
	_, ok := bridge.LookupDisplay(displayId).Command("touch", " "+args)
	inputdevice.FallbackResult(displayId, action, fingerID, ok)
	return ok
}

// fingerGesture preserves the selected pointer throughout a composite gesture.
func fingerGesture(x, y, endX, endY, duration, finger, id int, eased bool) error {
	if !touch("d", x, y, finger, id) {
		return fmt.Errorf("motion: display %d rejected finger %d down", id, finger)
	}
	start := time.Now()
	steps := max(1, duration/16)
	lastX, lastY := x, y
	for i := 1; i <= steps; i++ {
		time.Sleep(time.Until(start.Add((time.Duration(duration) * time.Millisecond / time.Duration(steps)) * time.Duration(i))))
		t := float64(i) / float64(steps)
		if eased {
			t = t * t * (3 - 2*t)
		}
		px, py := x+int(float64(endX-x)*t), y+int(float64(endY-y)*t)
		if px != lastX || py != lastY {
			if !touch("m", px, py, finger, id) {
				touch("u", lastX, lastY, finger, id)
				return fmt.Errorf("motion: display %d rejected move", id)
			}
			lastX, lastY = px, py
		}
	}
	if !touch("u", endX, endY, finger, id) {
		return fmt.Errorf("motion: display %d rejected up", id)
	}
	return nil
}

// Pinch 双指缩放:两指沿水平轴从 中心±fromR 到 中心±toR(像素半径),分 steps 步。仅桥可用。
func Pinch(cx, cy, fromR, toR, durMs int) bool {
	if !bridge.Available() {
		return false
	}
	if fromR < 0 || toR < 0 || cy < 0 || cx < max(fromR, toR) {
		return false
	}
	if durMs <= 0 {
		durMs = 300
	}
	left, right := cx-fromR, cx+fromR
	if !touch("d", left, cy, 0, 0) {
		return false
	}
	if !touch("d", right, cy, 1, 0) {
		touch("u", left, cy, 0, 0)
		return false
	}
	ok := true
	for i := 1; i <= 10; i++ {
		time.Sleep(time.Duration(durMs) * time.Millisecond / 10)
		r := fromR + (toR-fromR)*i/10
		if !touch("m", cx-r, cy, 0, 0) {
			ok = false
			break
		}
		left = cx - r
		if !touch("m", cx+r, cy, 1, 0) {
			ok = false
			break
		}
		right = cx + r
	}
	upRight := touch("u", right, cy, 1, 0)
	upLeft := touch("u", left, cy, 0, 0)
	return ok && upRight && upLeft
}

// Key 发送按键(Android KeyEvent 键码,见 Key* 常量)。
func Key(code int) {
	if code == KeyHome {
		// Showing the launcher is an activity launch. Some devices allow it
		// while rejecting cross-app key injection from the shell UID.
		home, err := dev.ShellTimeout("exec am start -W -a android.intent.action.MAIN -c android.intent.category.HOME", 5*time.Second)
		if err == nil && strings.Contains(home, "Status: ok") {
			return
		}
		fallback, keyErr := dev.ShellTimeout("exec input keyevent 3", 5*time.Second)
		if keyErr != nil {
			log.Printf("motion.Home: launcher failed (%v): %s; keyevent failed (%v): %s",
				err, strings.TrimSpace(home), keyErr, strings.TrimSpace(fallback))
		}
		return
	}
	if reply, ok := bridge.Exec(fmt.Sprintf("k %d", code)); ok || reply == bridge.UnknownReply {
		return
	}
	if err := dev.Run(fmt.Sprintf("input keyevent %d", code)); err != nil {
		// 安卓上常见原因：小米/红米没开「USB 调试（安全设置）」→ shell 没有 INJECT_EVENTS 权限
		fmt.Fprintf(os.Stderr, "motion.Key(%d) 失败: %v\n", code, err)
	}
}

// Text 往当前焦点输入框输入文字(中文可用)。须先点中输入框;失败返回 false。
func Text(s string) bool {
	if reply, ok := bridge.Exec("ui.input " + b64(s)); ok || reply == bridge.UnknownReply {
		return ok
	}
	return dev.Run("input text "+shellQuote(s)) == nil
}

// Paste 写系统剪贴板再粘贴(桥不可用时输中文的兜底)。
func Paste(s string) bool {
	if _, ok := bridge.Exec("dev.clipset " + b64(s)); !ok {
		return false
	}
	_, ok := bridge.Exec("ui.paste")
	return ok
}

func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

func Camera() {
	KeyAction(KEYCODE_CAMERA, 0)
}

func QuickSettings() {
	_ = dev.Run("cmd statusbar expand-settings")
}

func PowerDialog() {
	_ = dev.Run("input keyevent --longpress KEYCODE_POWER")
}
