// Package dotocr is the editor stub for the device-side bitmap matcher.
package dotocr

import "image"

type Dictionary struct{}

func Load(relativePath string) (*Dictionary, error) { return nil, nil }

func (*Dictionary) FindStr(x1, y1, x2, y2 int, text string, similarity float64) (int, int) {
	return -1, -1
}

func (*Dictionary) FindStrFromImage(img *image.NRGBA, text string, similarity float64) (int, int) {
	return -1, -1
}
