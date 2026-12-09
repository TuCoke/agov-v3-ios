//go:build android

package core

/*
#include "screen_frame.h"
*/
import "C"
import (
	"image"
	"image/color"
	"sync"
	"time"
	"unsafe"
)

type frameCache struct {
	image, spare *image.NRGBA
	escaped      bool // A legacy ScreenImage reader can retain the current frame indefinitely.
	sequence     uint64
	completed    time.Time
}
type frameBucket struct {
	sync.Mutex
	entries map[int]*frameCache
}

var frameBuckets [16]frameBucket

const frameReuseWindow = 15 * time.Millisecond

func ScreenFrameReady(id int) bool { return C.ag_frame_ready(C.int(id)) != 0 }
func DropScreenCache(id int) {
	b := &frameBuckets[uint(id)%16]
	b.Lock()
	defer b.Unlock()
	delete(b.entries, id)
}

// withFrame holds the display bucket until the reader finishes. Only ScreenImage
// may retain the read-only current buffer; never recycle a frame it exposed.
func withFrame(id int, escape bool, read func(*image.NRGBA)) {
	if id < 0 {
		return
	}
	b := &frameBuckets[uint(id)%16]
	b.Lock()
	defer b.Unlock()
	entry := b.refresh(id)
	if entry != nil {
		if escape {
			entry.escaped = true
		}
		read(entry.image)
	}
}

func ScreenImage(id int) (img *image.NRGBA) {
	withFrame(id, true, func(src *image.NRGBA) { img = src })
	return
}

// refresh runs with b locked. Only publish a completed, validated native pull.
func (b *frameBucket) refresh(id int) *frameCache {
	entry := b.entries[id]
	var since uint64
	if entry != nil {
		if time.Since(entry.completed) < frameReuseWindow {
			return entry
		}
		since = entry.sequence
	}
	var info C.AGFrameInfo
	var next *image.NRGBA
	var dst *C.uchar
	var w, h C.int
	for attempt := 0; attempt < 3; attempt++ {
		switch C.ag_pull_frame(C.int(id), C.uint64_t(since), &info, dst, w, h) {
		case C.AG_UNCHANGED, C.AG_BAD_ALPHA:
			return entry
		case C.AG_RESTART:
			requestScreenRestart()
			return entry
		case C.AG_SIZE:
			w, h = info.width, info.height
			bounds := image.Rect(0, 0, int(w), int(h))
			if entry != nil && entry.spare != nil && entry.spare.Rect == bounds {
				next = entry.spare
			} else {
				next = image.NewNRGBA(bounds)
			}
			dst = (*C.uchar)(unsafe.Pointer(&next.Pix[0]))
		case C.AG_NEW:
			if b.entries == nil {
				b.entries = make(map[int]*frameCache)
			}
			if entry == nil {
				entry = &frameCache{}
				b.entries[id] = entry
			}
			entry.spare = nil
			if !entry.escaped && entry.image != nil && entry.image.Rect == next.Rect {
				entry.spare = entry.image
			}
			entry.image, entry.sequence, entry.completed, entry.escaped = next, uint64(info.sequence), time.Now(), false
			return entry
		default:
			delete(b.entries, id)
			return nil
		}
	}
	delete(b.entries, id)
	return nil
}

// ScreenSnapshot returns independently writable pixels, never a view of either cache buffer.
func ScreenSnapshot(x1, y1, x2, y2, id int) (img *image.NRGBA) {
	withFrame(id, false, func(src *image.NRGBA) { img = copyRegion(src, x1, y1, x2, y2) })
	return
}

func copyRegion(src *image.NRGBA, x1, y1, x2, y2 int) *image.NRGBA {
	width1 := src.Rect.Dx()
	height1 := src.Rect.Dy()
	if x2 == 0 || x2 > width1 {
		x2 = width1
	}
	if y2 == 0 || y2 > height1 {
		y2 = height1
	}

	if x1 < 0 || y1 < 0 || x2 > width1 || y2 > height1 || x1 >= x2 || y1 >= y2 {
		return nil
	}

	if x1 == 0 && y1 == 0 && x2 == width1 && y2 == height1 {
		img := image.NewNRGBA(src.Rect)
		copy(img.Pix, src.Pix)
		return img
	}
	width2 := x2 - x1
	height2 := y2 - y1
	img := image.NewNRGBA(image.Rect(0, 0, width2, height2))
	for y := 0; y < height2; y++ {
		srcOffset := (y1+y)*src.Stride + x1*4
		destOffset := y * img.Stride
		copy(img.Pix[destOffset:], src.Pix[srcOffset:srcOffset+width2*4])
	}
	return img
}

// ReadScreenColors samples one generation without exposing or pinning its storage.
func ReadScreenColors(id int, points []image.Point, dst []color.NRGBA) (ok bool) {
	if len(points) != len(dst) {
		return false
	}
	withFrame(id, false, func(src *image.NRGBA) {
		for i, p := range points {
			dst[i] = src.NRGBAAt(p.X, p.Y)
		}
		ok = true
	})
	return
}
