package frame

import (
	"errors"
	"image"
	"sync"
	"sync/atomic"
	"time"
)

// Match the 2.0.9 acquisition window. Completion, not reads, advances the clock.
const rgbReuseWindow = 15 * time.Millisecond

// Each registered source owns its cache. Replacing/removing a display retires
// the old cache without retaining an unbounded map of destroyed display IDs.
type rgbFrameCache struct {
	mu             sync.Mutex
	pixels         []byte // Immutable after publication; SDK internals may only read it.
	width, height  int
	completed      time.Time
	revision       atomic.Uint64
	cachedRevision uint64
	sourceVersion  uint64
}

func (c *rgbFrameCache) invalidate() {
	// Input must never wait for a slow screenshot or RGB conversion.
	c.revision.Add(1)
}

func (c *rgbFrameCache) read(now func() time.Time, valid func() bool, capture func() (*image.NRGBA, error)) ([]byte, int, int, error) {
	return c.readVersioned(now, valid, capture, 0)
}

func (c *rgbFrameCache) readVersioned(now func() time.Time, valid func() bool, capture func() (*image.NRGBA, error), version uint64) ([]byte, int, int, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	revision := c.revision.Load()
	clear := func() { c.pixels = nil; c.width = 0; c.height = 0; c.completed = time.Time{} }
	if !valid() {
		clear()
		return nil, 0, 0, errors.New("display source retired")
	}
	if version != 0 && c.sourceVersion == version && c.pixels != nil {
		c.cachedRevision = revision
		c.completed = now()
		return c.pixels, c.width, c.height, nil
	}
	if age := now().Sub(c.completed); c.pixels != nil && (version == 0 || version == c.sourceVersion) && c.cachedRevision == revision && age >= 0 && age < rgbReuseWindow {
		return c.pixels, c.width, c.height, nil
	}
	src, err := capture()
	if err != nil || src == nil || src.Bounds().Empty() {
		clear()
		if err == nil {
			err = errors.New("display frame unavailable")
		}
		return nil, 0, 0, err
	}
	// Always copy the active pixels into a new RGB buffer. A producer or an old
	// reader can retain its image, and a later capture must not overwrite it.
	w, h := src.Bounds().Dx(), src.Bounds().Dy()
	if w > 8192 || h > 8192 || uint64(w)*uint64(h) > 32<<20 {
		clear()
		return nil, 0, 0, errors.New("display frame exceeds limit")
	}
	if src.Stride < w*4 || uint64(src.Stride)*uint64(h-1)+uint64(w)*4 > uint64(len(src.Pix)) {
		clear()
		return nil, 0, 0, errors.New("invalid frame stride or pixel storage")
	}
	rgb := make([]byte, w*h*3)
	for y := 0; y < h; y++ {
		offset := src.PixOffset(src.Rect.Min.X, src.Rect.Min.Y+y)
		for x := 0; x < w; x++ {
			copy(rgb[(y*w+x)*3:(y*w+x+1)*3], src.Pix[offset+x*4:offset+x*4+3])
		}
	}
	if !valid() || c.revision.Load() != revision {
		clear()
		return nil, 0, 0, errors.New("display source changed during capture")
	}
	c.pixels, c.width, c.height, c.completed = rgb, w, h, now()
	c.cachedRevision = revision
	c.sourceVersion = version
	return rgb, w, h, nil
}
