package motion

// Click taps the selected display. Check ClickWithError when the result matters.
func Click(x, y, fingerID, displayId int) {}

// ClickWithError uses display 0 for the main screen and an owned display ID for a virtual screen.
func ClickWithError(x, y, fingerID, displayId int) error { var r0 error; return r0 }

// LongClick holds a single finger on the selected display for duration milliseconds.
func LongClick(x, y, duration, fingerID, displayId int) {}

// Swipe2 uses an eased cubic Bézier trajectory on the selected display.
func Swipe2(x1, y1, x2, y2, duration, fingerID, displayId int) {}

// KeyAction presses and releases a key on the selected display.
func KeyAction(code, displayId int) {}

func KeyActionDown(code, displayId int) {}
func KeyActionUp(code, displayId int)   {}
