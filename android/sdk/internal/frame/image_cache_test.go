package frame

import (
	"image"
	"image/color"
	"testing"
	"time"
)

func TestNativeFrameSequenceAndDoubleBuffer(t *testing.T) {
	var c imageFrameCache
	now := time.Now()
	seq := uint64(1)
	copies := 0
	pull := func(seen uint64, dst []byte, w, h int) (int, int, int, uint64) {
		if seen == seq {
			return 2, 0, 0, seq
		}
		if w != 2 || h != 1 {
			return 3, 2, 1, seq
		}
		copies++
		for i := range dst {
			dst[i] = byte(seq)
		}
		return 1, 2, 1, seq
	}
	fallback := func() (*image.NRGBA, error) { t.Fatal("unexpected fallback"); return nil, nil }
	valid := func() bool { return true }
	clock := func() time.Time { return now }
	read := func(im *image.NRGBA, version uint64) {
		if im.Pix[0] != byte(seq) || version != seq {
			t.Fatal("mixed generation", im.Pix[0], version, seq)
		}
	}
	if !c.with(clock, valid, pull, fallback, read) {
		t.Fatal("first pull")
	}
	first := c.current
	now = now.Add(16 * time.Millisecond)
	if !c.with(clock, valid, pull, fallback, read) || copies != 1 {
		t.Fatal("unchanged frame copied", copies)
	}
	seq++
	now = now.Add(16 * time.Millisecond)
	c.with(clock, valid, pull, fallback, read)
	second := c.current
	if first == second {
		t.Fatal("overwrote current buffer")
	}
	for range 8 {
		seq++
		now = now.Add(16 * time.Millisecond)
		if !c.with(clock, valid, pull, fallback, read) {
			t.Fatal("refresh")
		}
		if c.current != first && c.current != second {
			t.Fatal("failed to reuse double buffer")
		}
	}
}

func TestFrameInvalidationDuringPullRejectsPublish(t *testing.T) {
	var c imageFrameCache
	valid := true
	ok := c.with(time.Now, func() bool { return valid }, nil, func() (*image.NRGBA, error) { valid = false; return image.NewNRGBA(image.Rect(0, 0, 2, 2)), nil }, func(*image.NRGBA, uint64) { t.Fatal("retired frame published") })
	if ok || c.current != nil {
		t.Fatal("retired frame cached")
	}
	valid = true
	ok = c.with(time.Now, func() bool { return valid }, nil, func() (*image.NRGBA, error) { c.invalidate(); return image.NewNRGBA(image.Rect(0, 0, 2, 2)), nil }, func(*image.NRGBA, uint64) { t.Fatal("pre-input frame published") })
	if ok {
		t.Fatal("invalidation ignored")
	}
}

func TestRegionSnapshotOwnsPixelsAndRespectsStride(t *testing.T) {
	src := image.NewNRGBA(image.Rect(0, 0, 6, 5))
	src.SetNRGBA(2, 2, color.NRGBA{R: 42, A: 255})
	view := src.SubImage(image.Rect(1, 1, 5, 4)).(*image.NRGBA)
	out := copyRegion(view, 2, 2, 4, 3)
	if out == nil || out.Rect.Dx() != 2 || out.Rect.Dy() != 1 || out.Pix[0] != 42 {
		t.Fatal("wrong crop", out)
	}
	out.Pix[0] = 99
	if src.NRGBAAt(2, 2).R != 42 {
		t.Fatal("public snapshot aliases producer")
	}
	if copyRegion(src, 4, 2, 2, 3) != nil {
		t.Fatal("inverted rectangle accepted")
	}
}

func TestRGBVersionChangeOverridesReuseWindow(t *testing.T) {
	var c rgbFrameCache
	now := time.Now()
	value := byte(1)
	capture := func() (*image.NRGBA, error) {
		im := image.NewNRGBA(image.Rect(0, 0, 1, 1))
		im.Pix[0] = value
		return im, nil
	}
	read := func(version uint64) []byte {
		rgb, _, _, err := c.readVersioned(func() time.Time { return now }, func() bool { return true }, capture, version)
		if err != nil {
			t.Fatal(err)
		}
		return rgb
	}
	old := read(1)
	value = 2
	if next := read(2); next[0] != 2 || old[0] != 1 {
		t.Fatal("new frame hidden by time cache", old, next)
	}
	value = 3
	now = now.Add(time.Second)
	if read(2)[0] != 2 {
		t.Fatal("unchanged generation converted again")
	}
}
