package images

import (
	"image"
)

// SetCallback samples the main screen and this script's virtual displays.
// Callbacks run serially and receive owned full-frame images. Passing nil
// stops sampling after the current capture or callback returns.
func SetCallback(callback func(img *image.NRGBA, displayId int)) {}

// CaptureScreen captures a region of the selected display. Zero is the main
// screen. Unknown or destroyed virtual displays return nil.
func CaptureScreen(x1, y1, x2, y2, displayId int) *image.NRGBA { var r0 *image.NRGBA; return r0 }
