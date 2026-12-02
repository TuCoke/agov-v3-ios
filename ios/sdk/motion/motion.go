//go:build ios

package motion

import (
	"math/rand"
	"time"

	"gomaton.dev/sdk/core"
)

func TouchDown(x, y, fingerID int) {
	core.MotionTouchDown(x, y, fingerID)
}

func TouchMove(x, y, fingerID int) {
	core.MotionTouchMove(x, y, fingerID)
}

func TouchUp(x, y, fingerID int) {
	core.MotionTouchUp(x, y, fingerID)
}

func Click(x, y, fingerID int) {
	TouchDown(x, y, fingerID)
	sleep(random(10, 20))
	TouchUp(x, y, fingerID)
}

func LongClick(x, y, duration, fingerID int) {
	TouchDown(x, y, fingerID)
	sleep(duration + random(1, 20))
	TouchUp(x, y, fingerID)
}

func Swipe(x1, y1, x2, y2, duration, fingerID int) {
	core.MotionSwipe(x1, y1, x2, y2, duration, fingerID)
}

func Swipe2(x1, y1, x2, y2, duration, fingerID int) {
	core.MotionSwipe2(x1, y1, x2, y2, duration, fingerID)
}

func Home() {
	KeyAction(KEYCODE_HOME)
}

func Recents() {
	KeyAction(KEYCODE_HOME)
	sleep(random(10, 20))
	KeyAction(KEYCODE_HOME)
}

func VolumeUp() {
	KeyAction(KEYCODE_VOLUME_UP)
}

func VolumeDown() {
	KeyAction(KEYCODE_VOLUME_DOWN)
}

func KeyAction(code int) {
	core.MotionKeyAction(code)
}

func random(min, max int) int {
	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	return r.Intn(max-min+1) + min
}

func sleep(i int) {
	time.Sleep(time.Duration(i) * time.Millisecond)
}
