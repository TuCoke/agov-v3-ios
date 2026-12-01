package opencv

import (
	"gomaton.dev/sdk/images"
)

// FindImage searches the selected display and returns a template's top-left pixel.
func FindImage(x1, y1, x2, y2 int, template *[]byte, isGray, isTransparent bool, sim float32, displayId int) (int, int) {
	var r0 int
	var r1 int
	return r0, r1
}

func FindImageAll(x1, y1, x2, y2 int, template *[]byte, isGray, isTransparent bool, sim float32, displayId int) []images.Point {
	var r0 []images.Point
	return r0
}

func FindImageFromResource(x1, y1, x2, y2 int, name string, isGray, isTransparent bool, sim float32, displayId int) (int, int) {
	var r0 int
	var r1 int
	return r0, r1
}

type sample struct{ x, y, r, g, b int }

// Compare active pixels only. A color key is evaluated on original RGB before grayscale conversion.
