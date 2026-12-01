package dotocr

import (
	"image"
	"image/color"
	"testing"
)

func TestBitmap(t *testing.T) {
	d := &Dictionary{Threshold: 128, Light: true, Glyphs: []glyph{{Text: "A", Rows: []string{"010", "111", "101"}}}}
	img := image.NewNRGBA(image.Rect(10, 20, 40, 45))
	if x, y := d.FindStrFromImage(img, "A", .9); x != -1 || y != -1 {
		t.Fatalf("blank matched at %d,%d", x, y)
	}
	for y, row := range d.Glyphs[0].Rows {
		for x, v := range row {
			if v == '1' {
				img.SetNRGBA(17+x, 24+y, color.NRGBA{255, 255, 255, 255})
			}
		}
	}
	if x, y := d.FindStrFromImage(img, "A", 1); x != 17 || y != 24 {
		t.Fatalf("got %d,%d, want 17,24", x, y)
	}
}
