//go:build android

package images

import (
	"encoding/base64"
	"image"
	"image/color"
	"testing"
)

func TestTransformsOfSubimage(t *testing.T) {
	p := image.NewNRGBA(image.Rect(0, 0, 10, 9))
	im := p.SubImage(image.Rect(3, 2, 6, 4)).(*image.NRGBA)
	for y := 2; y < 4; y++ {
		for x := 3; x < 6; x++ {
			im.SetNRGBA(x, y, color.NRGBA{uint8(x * 20), uint8(y * 20), 10, 255})
		}
	}
	clipped := Clip(im, 1, 0, 0, 0)
	if clipped.Bounds() != image.Rect(0, 0, 2, 2) || clipped.NRGBAAt(0, 0) != im.NRGBAAt(4, 2) {
		t.Fatal("subimage clip")
	}
	for _, a := range []int{90, 180, 270, -90} {
		rot := Rotate(im, a)
		back := Rotate(rot, -a)
		for y := 0; y < 2; y++ {
			for x := 0; x < 3; x++ {
				if back.NRGBAAt(x, y) != im.NRGBAAt(3+x, 2+y) {
					t.Fatalf("rotation %d pixel (%d,%d)", a, x, y)
				}
			}
		}
	}
	if got := Rotate(im, -60); got.Bounds().Size() != image.Pt(2, 3) || got.NRGBAAt(0, 2) != im.NRGBAAt(3, 2) {
		t.Fatal("negative angle did not round to -90")
	}
	if resized := Resize(im, 3, 2); resized.NRGBAAt(0, 0) != im.NRGBAAt(3, 2) {
		t.Fatal("identity resize")
	}
}
func TestEmptyResize(t *testing.T) {
	if Resize(image.NewNRGBA(image.Rectangle{}), 3, 3) != nil {
		t.Fatal("empty resize")
	}
}
func TestThresholdStrideAndOffset(t *testing.T) {
	parent := image.NewGray(image.Rect(0, 0, 11, 6))
	for y := 0; y < 6; y++ {
		for x := 0; x < 11; x++ {
			parent.SetGray(x, y, color.Gray{uint8(x*10 + y)})
		}
	}
	roi := parent.SubImage(image.Rect(2, 2, 7, 5)).(*image.Gray)
	for _, inverse := range []bool{true, false} {
		b := Threshold(roi, 43, 200, inverse)
		for y := 2; y < 5; y++ {
			for x := 2; x < 7; x++ {
				var want uint8
				if (roi.GrayAt(x, y).Y > 43) != inverse {
					want = 200
				}
				if b.GrayAt(x, y).Y != want {
					t.Fatal(x, y, inverse)
				}
			}
		}
	}
}
func TestColorLiteral(t *testing.T) {
	if got := ColorOf(" #aB90fF "); got != (color.NRGBA{171, 144, 255, 255}) {
		t.Fatal(got)
	}
	for _, bad := range []string{"", "ffgg00", "1234"} {
		if got := ColorOf(bad); got != (color.NRGBA{}) {
			t.Fatal(bad, got)
		}
	}
}

func TestBase64AndBytesUseSameEncoder(t *testing.T) {
	im := image.NewNRGBA(image.Rect(0, 0, 2, 2))
	for _, format := range []string{"bmp", "jpeg", "png", "unknown"} {
		want := base64.StdEncoding.EncodeToString(EncodeToBytes(im, format, 90))
		if got := EncodeToBase64(im, format, 90); got != want {
			t.Fatalf("encoder mismatch for %s", format)
		}
	}
}
