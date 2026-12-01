// Package dotocr finds fixed-size, labeled bitmap templates in screenshots.
package dotocr

import (
	"image"
)

type glyph struct {
	Text  string   `json:"text"`
	Rows  []string `json:"rows"`
	Color string   `json:"color,omitempty"`
}

// Dictionary is a collection of templates sharing one binarization threshold.
type Dictionary struct {
	Version   int     `json:"version"`
	Threshold int     `json:"threshold"`
	Light     bool    `json:"light"`
	Glyphs    []glyph `json:"glyphs"`
}

// Load reads fonts.txt from an RC archive in the deployed resources directory.
func Load(relativePath string) (*Dictionary, error) { var r0 *Dictionary; var r1 error; return r0, r1 }

// FindStrFromImage locates the best matching fixed-size template, in image coordinates.
func (d *Dictionary) FindStrFromImage(img *image.NRGBA, text string, similarity float64) (int, int) {
	var r0 int
	var r1 int
	return r0, r1
}

type inkColor struct{ rgb, tolerance uint32 }
