package frame

import (
	"image"
	"sync"
	"sync/atomic"
	"time"
)

type framePull func(seen uint64, dst []byte, width, height int) (status, w, h int, sequence uint64)

// Internal readers hold the lease until their operation finishes. Neither buffer
// escapes; public screenshots are copied before releasing the lease.
type imageFrameCache struct {
	mu                sync.Mutex
	current, spare    *image.NRGBA
	sequence, version uint64
	completed         time.Time
	revision          atomic.Uint64
	cachedRevision    uint64
}

func (c *imageFrameCache) invalidate() { c.revision.Add(1) }

func copyRegion(src *image.NRGBA, x1, y1, x2, y2 int) *image.NRGBA {
	if src == nil {
		return nil
	}
	b := src.Bounds()
	if x2 <= 0 {
		x2 = b.Max.X
	}
	if y2 <= 0 {
		y2 = b.Max.Y
	}
	area := (image.Rectangle{Min: image.Pt(x1, y1), Max: image.Pt(x2, y2)}).Intersect(b)
	if area.Empty() {
		return nil
	}
	out := image.NewNRGBA(image.Rect(0, 0, area.Dx(), area.Dy()))
	for y := 0; y < area.Dy(); y++ {
		offset := src.PixOffset(area.Min.X, area.Min.Y+y)
		copy(out.Pix[y*out.Stride:y*out.Stride+area.Dx()*4], src.Pix[offset:offset+area.Dx()*4])
	}
	return out
}
func (c *imageFrameCache) with(now func() time.Time, valid func() bool, pull framePull, capture func() (*image.NRGBA, error), read func(*image.NRGBA, uint64)) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	revision := c.revision.Load()
	clear := func() { c.current = nil; c.spare = nil; c.sequence = 0; c.completed = time.Time{} }
	if !valid() {
		clear()
		return false
	}
	if c.current != nil && c.cachedRevision == revision && now().Sub(c.completed) >= 0 && now().Sub(c.completed) < rgbReuseWindow {
		read(c.current, c.version)
		return valid() && c.revision.Load() == revision
	}
	var next *image.NRGBA
	var sequence uint64
	unchanged := false
	if pull != nil {
		var candidate *image.NRGBA
		for attempt := 0; attempt < 3; attempt++ {
			var pix []byte
			var width, height int
			if candidate != nil {
				pix = candidate.Pix
				width = candidate.Rect.Dx()
				height = candidate.Rect.Dy()
			}
			status, w, h, seq := pull(c.sequence, pix, width, height)
			if status == 2 && c.current != nil {
				unchanged = true
				break
			}
			if status == 1 && candidate != nil {
				next = candidate
				sequence = seq
				break
			}
			if status != 3 || w <= 0 || h <= 0 || w > 8192 || h > 8192 || uint64(w)*uint64(h)*4 > 32<<20 {
				break
			}
			bounds := image.Rect(0, 0, w, h)
			if c.spare != nil && c.spare.Rect == bounds {
				candidate = c.spare
			} else {
				candidate = image.NewNRGBA(bounds)
			}
		}
	}
	if !unchanged && next == nil {
		var err error
		next, err = capture()
		if err != nil || next == nil || next.Rect.Empty() {
			clear()
			return false
		}
	}
	if !valid() || c.revision.Load() != revision {
		clear()
		return false
	}
	if !unchanged {
		c.spare = nil
		if c.current != nil && c.current.Rect == next.Rect && c.current != next {
			c.spare = c.current
		}
		c.current = next
		c.sequence = sequence
		c.version++
	}
	c.completed = now()
	c.cachedRevision = revision
	read(c.current, c.version)
	return valid() && c.revision.Load() == revision
}
