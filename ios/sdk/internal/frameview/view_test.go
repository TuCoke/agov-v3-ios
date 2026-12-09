package frameview

import (
	"image"
	"image/color"
	"testing"
)

func TestBorrowedROI(t *testing.T) {
	p := image.NewNRGBA(image.Rect(3, 4, 20, 24))
	p.SetNRGBA(7, 9, color.NRGBA{R: 91, A: 255})
	child := p.SubImage(image.Rect(5, 6, 18, 20)).(*image.NRGBA)
	v := ROI(child, 2, 3, 6, 8)
	if v.Bounds() != image.Rect(0, 0, 4, 5) || v.NRGBAAt(0, 0).R != 91 || v.Stride != p.Stride {
		t.Fatal("invalid ROI or parent stride")
	}
	if &v.Pix[0] != &p.Pix[p.PixOffset(7, 9)] {
		t.Fatal("ROI copied pixels")
	}
	if ROI(p, -1, 0, 3, 3) != nil || ROI(p, 5, 0, 3, 3) != nil {
		t.Fatal("invalid ROI accepted")
	}
	whole := ROI(child, 0, 0, 0, 0)
	if whole.Bounds().Dx() != 13 || whole.Bounds().Dy() != 14 {
		t.Fatal("invalid defaults")
	}
}
func TestReaderUnavailableAndCounts(t *testing.T) {
	SetSource(nil)
	if Read(0, 0, 0, 0, 1) != nil {
		t.Fatal("missing source accepted")
	}
	defer SetSource(nil)
	SetSource(func(int) *image.NRGBA { return image.NewNRGBA(image.Rect(0, 0, 2, 2)) })
	n := Reads()
	if Read(0, 0, 0, 0, 1) == nil || Reads() != n+1 {
		t.Fatal("read counter")
	}
}
func TestInvalidationOutsideRegistryLock(t *testing.T) {
	defer SetInvalidator(nil)
	called := 0
	SetInvalidator(func(id int) {
		if id != 7 {
			t.Fatal("wrong target")
		}
		called++
		SetSource(nil)
	})
	Invalidate(7)
	if called != 1 {
		t.Fatal("invalidator not called")
	}
}
