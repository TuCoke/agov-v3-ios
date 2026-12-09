// Package frameview provides private, immutable image views to SDK consumers.
// Public screenshots must still copy their pixels before returning to callers.
package frameview

import (
	"image"
	"sync"
	"sync/atomic"
)

var mu sync.RWMutex
var source func(int) *image.NRGBA
var invalidator func(int)
var reads atomic.Uint64

func SetSource(fn func(int) *image.NRGBA) { mu.Lock(); source = fn; mu.Unlock() }
func SetInvalidator(fn func(int))         { mu.Lock(); invalidator = fn; mu.Unlock() }
func Invalidate(id int) {
	mu.RLock()
	fn := invalidator
	mu.RUnlock()
	if fn != nil {
		fn(id)
	}
}
func Reads() uint64 { return reads.Load() }
func Read(x1, y1, x2, y2, id int) *image.NRGBA {
	mu.RLock()
	fn := source
	mu.RUnlock()
	if fn == nil || id < 0 {
		return nil
	}
	im := fn(id)
	if im == nil {
		return nil
	}
	result := ROI(im, x1, y1, x2, y2)
	if result != nil {
		reads.Add(1)
	}
	return result
}

// ROI borrows pixels; the caller must never write them or return them publicly.
func ROI(im *image.NRGBA, x1, y1, x2, y2 int) *image.NRGBA {
	if im == nil {
		return nil
	}
	w, h := im.Rect.Dx(), im.Rect.Dy()
	if x2 == 0 || x2 > w {
		x2 = w
	}
	if y2 == 0 || y2 > h {
		y2 = h
	}
	if x1 < 0 || y1 < 0 || x1 >= x2 || y1 >= y2 {
		return nil
	}
	offset := im.PixOffset(im.Rect.Min.X+x1, im.Rect.Min.Y+y1)
	extent := (y2-y1-1)*im.Stride + (x2-x1)*4
	return &image.NRGBA{Pix: im.Pix[offset : offset+extent], Stride: im.Stride, Rect: image.Rect(0, 0, x2-x1, y2-y1)}
}
