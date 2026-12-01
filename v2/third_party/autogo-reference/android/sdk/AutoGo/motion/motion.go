package motion

import (
	"math/rand"
	"time"

	"github.com/Dasongzi1366/AutoGo/core"
)

func TouchDown(x, y, fingerID, displayId int) {
	core.MotionTouchDown(x, y, fingerID, displayId)
}

func TouchMove(x, y, fingerID, displayId int) {
	core.MotionTouchMove(x, y, fingerID, displayId)
}

func TouchUp(x, y, fingerID, displayId int) {
	core.MotionTouchUp(x, y, fingerID, displayId)
}

func Click(x, y, fingerID, displayId int) {
	TouchDown(x, y, fingerID, displayId)
	sleep(random(20, 30))
	TouchUp(x, y, fingerID, displayId)
}

func LongClick(x, y, duration, fingerID, displayId int) {
	TouchDown(x, y, fingerID, displayId)
	sleep(duration + random(1, 20))
	TouchUp(x, y, fingerID, displayId)
}

func Swipe(x1, y1, x2, y2, duration, fingerID, displayId int) {
	core.MotionSwipe(x1, y1, x2, y2, duration, fingerID, displayId)
}

func Swipe2(x1, y1, x2, y2, duration, fingerID, displayId int) {
	core.MotionSwipe2(x1, y1, x2, y2, duration, fingerID, displayId)
}

func Home(displayId int) {
	KeyAction(KEYCODE_HOME, displayId)
}

func Back(displayId int) {
	KeyAction(KEYCODE_BACK, displayId)
}

func Recents(displayId int) {
	KeyAction(KEYCODE_APP_SWITCH, displayId)
}

func VolumeUp(displayId int) {
	KeyAction(KEYCODE_VOLUME_UP, displayId)
}

func VolumeDown(displayId int) {
	KeyAction(KEYCODE_VOLUME_DOWN, displayId)
}

func PowerDialog() {
	core.Shell("input keyevent --longpress KEYCODE_POWER")
}

func Notifications() {
	KeyAction(KEYCODE_NOTIFICATION, 0)
}

func QuickSettings() {
	core.Shell("cmd statusbar expand-settings")
}

func Camera() {
	KeyAction(KEYCODE_CAMERA, 0)
}

func KeyAction(code int, displayId int) {
	core.MotionKeyAction(code, displayId)
}

func KeyActionDown(code int, displayId int) {
	core.MotionKeyActionDown(code, displayId)
}

func KeyActionUp(code int, displayId int) {
	core.MotionKeyActionUp(code, displayId)
}

func random(min, max int) int {
	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	return r.Intn(max-min+1) + min
}

func sleep(i int) {
	time.Sleep(time.Duration(i) * time.Millisecond)
}
