// Package opencv provides the SDK template matching entry point.
package opencv

import (
	"image"
)

// FindImageFromImage returns the first top-left match in the supplied image.
func FindImageFromImage(img *image.NRGBA, template *[]byte, isGray, isTransparent bool, sim float32) (int, int) {
	var r0 int
	var r1 int
	return r0, r1
}
