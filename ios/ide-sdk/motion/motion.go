package motion

// TouchDown simulates a touch press.
// Parameters:
//
//	x: X coordinate in target display source pixels.
//	y: Y coordinate in target display source pixels.
//	fingerID: Touch pointer ID (0-9).
//	displayId: 可选，默认 0（主屏幕）。
func TouchDown(x, y, fingerID int, displayId ...int) {

}

// TouchMove simulates a touch move.
// Parameters:
//
//	x: Destination X coordinate in target display source pixels.
//	y: Destination Y coordinate in target display source pixels.
//	fingerID: Touch pointer ID (0-9).
//	displayId: 可选，默认 0（主屏幕）。
func TouchMove(x, y, fingerID int, displayId ...int) {

}

// TouchUp simulates a touch release.
// Parameters:
//
//	x: Release X coordinate in target display source pixels.
//	y: Release Y coordinate in target display source pixels.
//	fingerID: Touch pointer ID (0-9).
//	displayId: 可选，默认 0（主屏幕）。
func TouchUp(x, y, fingerID int, displayId ...int) {

}

// Click simulates a tap.
// Parameters:
//
//	x: Tap X coordinate in target display source pixels.
//	y: Tap Y coordinate in target display source pixels.
//	fingerID: Touch pointer ID (0-9).
//	displayId: 可选，默认 0（主屏幕）。
func Click(x, y, fingerID int, displayId ...int) {

}

// LongClick simulates a long press.
// Parameters:
//
//	x: Press X coordinate in target display source pixels.
//	y: Press Y coordinate in target display source pixels.
//	duration: Press duration in milliseconds.
//	fingerID: Touch pointer ID (0-9).
//	displayId: 可选，默认 0（主屏幕）。
func LongClick(x, y, duration, fingerID int, displayId ...int) {

}

// Swipe simulates a swipe.
// Parameters:
//
//	x1: Starting X coordinate in target display source pixels.
//	y1: Starting Y coordinate in target display source pixels.
//	x2: Ending X coordinate in target display source pixels.
//	y2: Ending Y coordinate in target display source pixels.
//	duration: Swipe duration in milliseconds.
//	fingerID: Touch pointer ID (0-9).
//	displayId: 可选，默认 0（主屏幕）。
func Swipe(x1, y1, x2, y2, duration, fingerID int, displayId ...int) {

}

// Swipe2 simulates a swipe along a Bezier curve.
// Parameters:
//
//	x1: Starting X coordinate in target display source pixels.
//	y1: Starting Y coordinate in target display source pixels.
//	x2: Ending X coordinate in target display source pixels.
//	y2: Ending Y coordinate in target display source pixels.
//	duration: Swipe duration in milliseconds.
//	fingerID: Touch pointer ID (0-9).
//	displayId: 可选，默认 0（主屏幕）。
func Swipe2(x1, y1, x2, y2, duration, fingerID int, displayId ...int) {

}

// Home 在主屏幕按下 Home 键。
func Home() {

}

// Recents 在主屏幕连续按两次 Home 键，显示最近任务。
func Recents() {

}

// VolumeUp 在主屏幕按下音量上键。
func VolumeUp() {

}

// VolumeDown 在主屏幕按下音量下键。
func VolumeDown() {

}

// KeyAction 在主屏幕模拟按键。
// 参数:
//
//	code: 按键码，使用 KEYCODE_* 常量。
func KeyAction(code int) {

}
