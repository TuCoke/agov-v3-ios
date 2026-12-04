//go:build ios

package motion

import (
	"gomaton.dev/sdk/internal/displayid"
	"math/rand"
	"time"

	"gomaton.dev/sdk/core"
)

func TouchDown(x, y, fingerID int, displayIDs ...int) {
	displayId := displayid.First(displayIDs)
	core.MotionTouchDown(x, y, fingerID, displayId)
}

func TouchMove(x, y, fingerID int, displayIDs ...int) {
	displayId := displayid.First(displayIDs)
	core.MotionTouchMove(x, y, fingerID, displayId)
}

func TouchUp(x, y, fingerID int, displayIDs ...int) {
	displayId := displayid.First(displayIDs)
	core.MotionTouchUp(x, y, fingerID, displayId)
}

func Click(x, y, fingerID int, displayIDs ...int) {
	displayId := displayid.First(displayIDs)
	TouchDown(x, y, fingerID, displayId)
	sleep(random(10, 20))
	TouchUp(x, y, fingerID, displayId)
}

func LongClick(x, y, duration, fingerID int, displayIDs ...int) {
	displayId := displayid.First(displayIDs)
	TouchDown(x, y, fingerID, displayId)
	sleep(duration + random(1, 20))
	TouchUp(x, y, fingerID, displayId)
}

func Swipe(x1, y1, x2, y2, duration, fingerID int, displayIDs ...int) {
	displayId := displayid.First(displayIDs)
	core.MotionSwipe(x1, y1, x2, y2, duration, fingerID, displayId)
}

func Swipe2(x1, y1, x2, y2, duration, fingerID int, displayIDs ...int) {
	displayId := displayid.First(displayIDs)
	core.MotionSwipe2(x1, y1, x2, y2, duration, fingerID, displayId)
}

func Home(displayIDs ...int) {
	displayId := displayid.First(displayIDs)
	KeyAction(KEYCODE_HOME, displayId)
}

func Recents(displayIDs ...int) {
	displayId := displayid.First(displayIDs)
	KeyAction(KEYCODE_HOME, displayId)
	sleep(random(10, 20))
	KeyAction(KEYCODE_HOME, displayId)
}

func VolumeUp(displayIDs ...int) {
	displayId := displayid.First(displayIDs)
	KeyAction(KEYCODE_VOLUME_UP, displayId)
}

func VolumeDown(displayIDs ...int) {
	displayId := displayid.First(displayIDs)
	KeyAction(KEYCODE_VOLUME_DOWN, displayId)
}

func KeyAction(code int, displayIDs ...int) {
	displayId := displayid.First(displayIDs)
	core.MotionKeyAction(code, displayId)
}

func random(min, max int) int {
	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	return r.Intn(max-min+1) + min
}

func sleep(i int) {
	time.Sleep(time.Duration(i) * time.Millisecond)
}
