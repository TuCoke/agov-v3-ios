// Package colorcount scans immutable cached frames without copying their pixels.
package colorcount

import (
	"image"
	"image/color"
)

// Count uses the same zero-maximum and clipping rules as CaptureScreen.
// Each pixel contributes once even when several target colors match.
func Count(img *image.NRGBA, x1, y1, x2, y2 int, colors, tolerances []color.NRGBA) int {
	if img == nil || len(colors) != len(tolerances) {
		return 0
	}
	b := img.Bounds()
	if x2 == 0 || x2 > b.Max.X {
		x2 = b.Max.X
	}
	if y2 == 0 || y2 > b.Max.Y {
		y2 = b.Max.Y
	}
	if x1 < b.Min.X || y1 < b.Min.Y || x1 >= x2 || y1 >= y2 {
		return 0
	}
	count := 0
	for y := y1; y < y2; y++ {
		offset := img.PixOffset(x1, y)
		row := img.Pix[offset : offset+(x2-x1)*4]
		for x := 0; x < len(row); x += 4 {
			for i, c := range colors {
				t := tolerances[i]
				if diff(row[x], c.R) <= t.R && diff(row[x+1], c.G) <= t.G && diff(row[x+2], c.B) <= t.B {
					count++
					break
				}
			}
		}
	}
	return count
}

func diff(a, b uint8) uint8 {
	if a > b {
		return a - b
	}
	return b - a
}
