package colorcount

import (
	"image"
	"image/color"
	"math/rand"
	"testing"
)

func TestCountMatchesPixelReference(t *testing.T) {
	r := rand.New(rand.NewSource(20409))
	parent := image.NewNRGBA(image.Rect(0, 0, 31, 29))
	r.Read(parent.Pix)
	// SubImage has a nonzero origin, a padded row stride and shared storage.
	for _, img := range []*image.NRGBA{parent, parent.SubImage(image.Rect(3, 4, 22, 24)).(*image.NRGBA)} {
		for trial := 0; trial < 200; trial++ {
			x1, y1 := img.Rect.Min.X+r.Intn(img.Rect.Dx()), img.Rect.Min.Y+r.Intn(img.Rect.Dy())
			x2, y2 := x1+1+r.Intn(img.Rect.Max.X-x1), y1+1+r.Intn(img.Rect.Max.Y-y1)
			cs := []color.NRGBA{{uint8(r.Intn(256)), uint8(r.Intn(256)), uint8(r.Intn(256)), 0}}
			ts := []color.NRGBA{{uint8(r.Intn(256)), uint8(r.Intn(256)), uint8(r.Intn(256)), 0}}
			// Overlapping colors must not count a pixel twice; alpha is ignored.
			cs = append(cs, cs[0])
			ts = append(ts, ts[0])
			want := 0
			for y := y1; y < y2; y++ {
				for x := x1; x < x2; x++ {
					p := img.NRGBAAt(x, y)
					c, tol := cs[0], ts[0]
					if diff(p.R, c.R) <= tol.R && diff(p.G, c.G) <= tol.G && diff(p.B, c.B) <= tol.B {
						want++
					}
				}
			}
			if got := Count(img, x1, y1, x2, y2, cs, ts); got != want {
				t.Fatalf("trial %d: got %d want %d", trial, got, want)
			}
		}
	}
}

func TestBoundsAndAllocations(t *testing.T) {
	img := image.NewNRGBA(image.Rect(0, 0, 8, 6))
	cs := []color.NRGBA{{}}
	ts := []color.NRGBA{{}}
	for _, rect := range [][4]int{{0, 0, 0, 0}, {0, 0, 99, 99}} {
		if n := Count(img, rect[0], rect[1], rect[2], rect[3], cs, ts); n != 48 {
			t.Fatal(n)
		}
	}
	for _, rect := range [][4]int{{-1, 0, 8, 6}, {0, -1, 8, 6}, {8, 0, 8, 6}, {4, 0, 2, 6}, {0, 6, 8, 6}} {
		if n := Count(img, rect[0], rect[1], rect[2], rect[3], cs, ts); n != 0 {
			t.Fatal(n)
		}
	}
	if Count(nil, 0, 0, 0, 0, cs, ts) != 0 || Count(img, 0, 0, 0, 0, cs, nil) != 0 {
		t.Fatal("invalid input")
	}
	if n := testing.AllocsPerRun(100, func() { Count(img, 0, 0, 0, 0, cs, ts) }); n != 0 {
		t.Fatalf("allocations: %v", n)
	}
}
