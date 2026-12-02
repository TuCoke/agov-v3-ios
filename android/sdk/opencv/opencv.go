//go:build android

// Package opencv provides the SDK template matching entry point.
package opencv

import (
	"gomaton.dev/sdk/images"
	"image"
)

// FindImageFromImage returns the first top-left match in the supplied image.
func FindImageFromImage(img *image.NRGBA, template *[]byte, isGray, isTransparent bool, sim float32) (int, int) {
	if img == nil || template == nil {
		return -1, -1
	}
	points := templateMatches(img, images.Decode(*template), isGray, isTransparent, sim, img.Bounds().Min, true)
	if len(points) == 0 {
		return -1, -1
	}
	return points[0].X, points[0].Y
}
