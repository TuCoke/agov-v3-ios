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
	sleep(random(10, 20))
	TouchUp(x, y, fingerID, displayId)
}

func LongClick(x, y, duration, fingerID, displayId int) {
	if duration < 0 || duration > 60_000 {
		core.LogE("AutoGoTouch", "LongClick: duration must be between 0 and 60000 milliseconds")
		return
	}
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

func Recents(displayId int) {
	KeyAction(KEYCODE_HOME, displayId)
	sleep(random(10, 20))
	KeyAction(KEYCODE_HOME, displayId)
}

func VolumeUp(displayId int) {
	KeyAction(KEYCODE_VOLUME_UP, displayId)
}

func VolumeDown(displayId int) {
	KeyAction(KEYCODE_VOLUME_DOWN, displayId)
}

func KeyAction(code, displayId int) {
	core.MotionKeyAction(code, displayId)
}

func random(min, max int) int {
	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	return r.Intn(max-min+1) + min
}

func sleep(i int) {
	time.Sleep(time.Duration(i) * time.Millisecond)
}
