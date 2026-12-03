package motion

// TouchDown simulates a touch press.
// Parameters:
//
//	x: X coordinate in target display source pixels.
//	y: Y coordinate in target display source pixels.
//	fingerID: Touch pointer ID (0-9).
//	displayId: Target display ID; 0 selects the main display.
func TouchDown(x, y, fingerID, displayId int) {

}

// TouchMove simulates a touch move.
// Parameters:
//
//	x: Destination X coordinate in target display source pixels.
//	y: Destination Y coordinate in target display source pixels.
//	fingerID: Touch pointer ID (0-9).
//	displayId: Target display ID; 0 selects the main display.
func TouchMove(x, y, fingerID, displayId int) {

}

// TouchUp simulates a touch release.
// Parameters:
//
//	x: Release X coordinate in target display source pixels.
//	y: Release Y coordinate in target display source pixels.
//	fingerID: Touch pointer ID (0-9).
//	displayId: Target display ID; 0 selects the main display.
func TouchUp(x, y, fingerID, displayId int) {

}

// Click simulates a tap.
// Parameters:
//
//	x: Tap X coordinate in target display source pixels.
//	y: Tap Y coordinate in target display source pixels.
//	fingerID: Touch pointer ID (0-9).
//	displayId: Target display ID; 0 selects the main display.
func Click(x, y, fingerID, displayId int) {

}

// LongClick simulates a long press.
// Parameters:
//
//	x: Press X coordinate in target display source pixels.
//	y: Press Y coordinate in target display source pixels.
//	duration: Press duration in milliseconds.
//	fingerID: Touch pointer ID (0-9).
//	displayId: Target display ID; 0 selects the main display.
func LongClick(x, y, duration, fingerID, displayId int) {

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
//	displayId: Target display ID; 0 selects the main display.
func Swipe(x1, y1, x2, y2, duration, fingerID, displayId int) {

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
//	displayId: Target display ID; 0 selects the main display.
func Swipe2(x1, y1, x2, y2, duration, fingerID, displayId int) {

}

// Home simulates pressing the Home key.
// Parameters:
//
//	displayId: Target display ID; 0 selects the main display.
func Home(displayId int) {

}

// Recents shows recent tasks.
// Parameters:
//
//	displayId: Target display ID; 0 selects the main display.
func Recents(displayId int) {

}

// VolumeUp simulates pressing the volume-up key.
// Parameters:
//
//	displayId: Target display ID; 0 selects the main display.
func VolumeUp(displayId int) {

}

// VolumeDown simulates pressing the volume-down key.
// Parameters:
//
//	displayId: Target display ID; 0 selects the main display.
func VolumeDown(displayId int) {

}

// KeyAction simulates a key press using a KEYCODE_ constant.
// Parameters:
//
//	code: Key code.
//	displayId: Target display ID; 0 selects the main display.
func KeyAction(code, displayId int) {

}
