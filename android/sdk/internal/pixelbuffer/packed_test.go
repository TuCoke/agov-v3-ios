package pixelbuffer

import (
	"image"
	"testing"
)

func TestPackedBorrowsOnlyContiguousPixels(t *testing.T) {
	im := image.NewNRGBA(image.Rect(0, 0, 4, 3))
	im.Pix[4] = 17
	packed := Packed(im)
	if len(packed) != 48 || &packed[0] != &im.Pix[0] {
		t.Fatal("contiguous image copied")
	}
	view := im.SubImage(image.Rect(1, 0, 3, 2)).(*image.NRGBA)
	packed = Packed(view)
	if len(packed) != 16 || packed[0] != 17 || &packed[0] == &view.Pix[0] {
		t.Fatal("strided image not packed")
	}
	if Packed(&image.NRGBA{Rect: image.Rect(0, 0, 4, 3), Stride: 16, Pix: []byte{1}}) != nil {
		t.Fatal("invalid storage accepted")
	}
}
