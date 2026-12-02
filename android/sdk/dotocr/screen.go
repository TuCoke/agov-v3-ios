//go:build android

package dotocr

import "gomaton.dev/sdk/images"

// FindStr finds a template labeled text in a screen region. It returns (-1,-1)
// on a miss. Use zero for x2/y2 to extend the region to the screen edge.
func (d *Dictionary) FindStr(x1, y1, x2, y2 int, text string, similarity float64) (int, int) {
	img := images.Capture(x1, y1, x2, y2)
	x, y := d.FindStrFromImage(img, text, similarity)
	if x < 0 {
		return -1, -1
	}
	return max(0, x1) + x, max(0, y1) + y
}
