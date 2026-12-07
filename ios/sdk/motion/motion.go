package motion

import (
	"math/rand"
	"time"

	"gomaton.dev/sdk/core"
	"gomaton.dev/sdk/internal/displayid"
)

func TouchDown(x, y, fingerID int, displayId ...int) {
	core.MotionTouchDownWithPause(x, y, fingerID, displayid.First(displayId))
}

func TouchMove(x, y, fingerID int, displayId ...int) {
	core.MotionTouchMove(x, y, fingerID, displayid.First(displayId))
}

func TouchUp(x, y, fingerID int, displayId ...int) {
	core.MotionTouchUpWithPause(x, y, fingerID, displayid.First(displayId))
}

func Click(x, y, fingerID int, displayId ...int) {
	TouchDown(x, y, fingerID, displayId...)
	sleep(random(20, 30))
	TouchUp(x, y, fingerID, displayId...)
}

func LongClick(x, y, duration, fingerID int, displayId ...int) {
	TouchDown(x, y, fingerID, displayId...)
	sleep(duration + random(1, 20))
	TouchUp(x, y, fingerID, displayId...)
}

func Swipe(x1, y1, x2, y2, duration, fingerID int, displayId ...int) {
	core.WaitIfPaused()
	core.MotionSwipe(x1, y1, x2, y2, duration, fingerID, displayid.First(displayId))
}

func Swipe2(x1, y1, x2, y2, duration, fingerID int, displayId ...int) {
	core.WaitIfPaused()
	core.MotionSwipe2(x1, y1, x2, y2, duration, fingerID, displayid.First(displayId))
}

func Home() {
	KeyAction(KEYCODE_HOME, 0)
}

func Back(displayId ...int) {
	core.WaitIfPaused()
	core.MotionBack(displayid.First(displayId))
}

func Recents() {
	core.WaitIfPaused()
	core.MotionRecents()
}

func VolumeUp() {
	KeyAction(KEYCODE_VOLUME_UP, 0)
}

func VolumeDown() {
	KeyAction(KEYCODE_VOLUME_DOWN, 0)
}

func PowerDialog() {
	core.WaitIfPaused()
	core.MotionPowerDialog()
}

func Notifications() {
	core.WaitIfPaused()
	core.MotionNotifications()
}

func QuickSettings() {
	core.WaitIfPaused()
	core.MotionQuickSettings()
}

func Camera() {
	core.WaitIfPaused()
	core.MotionCamera()
}

func KeyAction(code int, displayId ...int) {
	core.WaitIfPaused()
	core.MotionKeyAction(code, displayid.First(displayId))
}

func KeyActionDown(code int, displayId ...int) {
	core.WaitIfPaused()
	core.MotionKeyActionDown(code, displayid.First(displayId))
}

func KeyActionUp(code int, displayId ...int) {
	core.MotionKeyActionUp(code, displayid.First(displayId))
}

func random(min, max int) int {
	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	return r.Intn(max-min+1) + min
}

func sleep(i int) {
	time.Sleep(time.Duration(i) * time.Millisecond)
}
