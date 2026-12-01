package images

import (
	"image"

	"gomaton.dev/sdk/internal/frame"
)

// SetCallback samples the main screen and this script's virtual displays.
// Callbacks run serially and receive owned full-frame images. Passing nil
// stops sampling after the current capture or callback returns.
func SetCallback(callback func(img *image.NRGBA, displayId int)) {
	frame.SetCallback(callback)
}

// CaptureScreen captures a region of the selected display. Zero is the main
// screen. Unknown or destroyed virtual displays return nil.
func CaptureScreen(x1, y1, x2, y2, displayId int) *image.NRGBA {
	img := frame.Screen(displayId)
	if img == nil {
		return nil
	}
	bounds := img.Bounds()
	if x2 <= 0 {
		x2 = bounds.Max.X
	}
	if y2 <= 0 {
		y2 = bounds.Max.Y
	}
	area := (image.Rectangle{Min: image.Pt(x1, y1), Max: image.Pt(x2, y2)}).Intersect(bounds)
	if area.Empty() {
		return nil
	}
	if area == bounds {
		return img
	}
	cropped := img.SubImage(area).(*image.NRGBA)
	out := image.NewNRGBA(image.Rect(0, 0, area.Dx(), area.Dy()))
	for y := 0; y < area.Dy(); y++ {
		copy(out.Pix[y*out.Stride:(y+1)*out.Stride], cropped.Pix[y*cropped.Stride:])
	}
	return out
}
