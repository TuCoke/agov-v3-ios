//go:build android

package frame

import (
	"fmt"
	"gomaton.dev/sdk/internal/bridge"
	"image"
	"image/color"
	"sort"
	"sync"
	"time"
)

type displaySource struct {
	capture func() (*image.NRGBA, error)
	rgb     rgbFrameCache
	rgba    imageFrameCache
}

var displays sync.Map

var mainRGBSource = &displaySource{capture: func() (*image.NRGBA, error) {
	rgba, w, h, err := RGBA()
	if err != nil {
		return nil, err
	}
	return &image.NRGBA{Pix: rgba, Stride: w * 4, Rect: image.Rect(0, 0, w, h)}, nil
}}

// Invalidate retires reusable pixels after SDK input or a display mutation.
func Invalidate(id int) {
	if id == 0 {
		mainRGBSource.rgb.invalidate()
		mainRGBSource.rgba.invalidate()
		return
	}
	if entry, ok := displays.Load(id); ok {
		entry.(*displaySource).rgb.invalidate()
		entry.(*displaySource).rgba.invalidate()
	}
}

func displayRGB(id int) ([]byte, int, int, error) {
	var pixels []byte
	var w, h int
	var err error
	ok := withScreen(id, func(source *displaySource, src *image.NRGBA, version uint64) {
		pixels, w, h, err = source.rgb.readVersioned(time.Now, func() bool { return true }, func() (*image.NRGBA, error) { return src, nil }, version)
	})
	if !ok && err == nil {
		err = fmt.Errorf("display %d frame unavailable", id)
	}
	return pixels, w, h, err
}

func withScreen(id int, read func(*displaySource, *image.NRGBA, uint64)) bool {
	if id < 0 {
		return false
	}
	source := mainRGBSource
	valid := func() bool { return true }
	if id > 0 {
		entry, ok := displays.Load(id)
		if !ok {
			return false
		}
		source = entry.(*displaySource)
		owner := bridge.LookupDisplay(id)
		valid = func() bool {
			current, _ := displays.Load(id)
			return current == source && (owner == nil || bridge.LookupDisplay(id) == owner && owner.IsCurrent())
		}
	}
	pull := func(seen uint64, dst []byte, w, h int) (int, int, int, uint64) {
		return bridge.PullNativeFrame(id, seen, dst, w, h)
	}
	return source.rgba.with(time.Now, valid, pull, source.capture, func(im *image.NRGBA, version uint64) { read(source, im, version) })
}

// ReadColors samples one frame without allocating or converting a full RGB image.
func ReadColors(id int, points []image.Point, dst []color.NRGBA) bool {
	if len(points) != len(dst) {
		return false
	}
	valid := true
	ok := withScreen(id, func(_ *displaySource, im *image.NRGBA, _ uint64) {
		for i, p := range points {
			if !p.In(im.Bounds()) {
				valid = false
				return
			}
			dst[i] = im.NRGBAAt(p.X, p.Y)
		}
	})
	return ok && valid
}

// WithPixels lends immutable storage only for the duration of the callback.
func WithPixels(id int, read func(*image.NRGBA)) bool {
	return withScreen(id, func(_ *displaySource, im *image.NRGBA, _ uint64) { read(im) })
}

// Snapshot copies only the requested rectangle while the internal frame is leased.
func Snapshot(id, x1, y1, x2, y2 int) *image.NRGBA {
	var result *image.NRGBA
	ok := withScreen(id, func(_ *displaySource, src *image.NRGBA, _ uint64) {
		result = copyRegion(src, x1, y1, x2, y2)
	})
	if !ok {
		return nil
	}
	return result
}

// RegisterDisplay tracks displays owned by this script.
func RegisterDisplay(id int, capture func() (*image.NRGBA, error)) func() {
	source := &displaySource{capture: capture}
	displays.Store(id, source)
	return func() { displays.CompareAndDelete(id, source) }
}

func Screen(id int) *image.NRGBA {
	return Snapshot(id, 0, 0, 0, 0)
}

func screenIDs() []int {
	ids := []int{0}
	displays.Range(func(id, _ any) bool { ids = append(ids, id.(int)); return true })
	sort.Ints(ids)
	return ids
}

type subscription struct {
	mu       sync.Mutex
	callback func(*image.NRGBA, int)
	revision uint64
	running  bool
}

var screenSubscription subscription
var coreSubscription subscription

// SetCoreCallback keeps the core bitmap cache independent of images.SetCallback.
func SetCoreCallback(cb func(*image.NRGBA, int)) { coreSubscription.set(cb, screenIDs, Screen) }

// SetCallback replaces the handler for all owned displays and the main display.
func SetCallback(callback func(*image.NRGBA, int)) {
	screenSubscription.set(callback, screenIDs, Screen)
}

func (s *subscription) set(callback func(*image.NRGBA, int), ids func() []int, capture func(int) *image.NRGBA) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.callback = callback
	s.revision++
	if callback != nil && !s.running {
		s.running = true
		go s.run(ids, capture)
	}
}

func (s *subscription) run(ids func() []int, capture func(int) *image.NRGBA) {
	ticker := time.NewTicker(200 * time.Millisecond)
	defer ticker.Stop()
	for {
		s.mu.Lock()
		if s.callback == nil {
			s.running = false
			s.mu.Unlock()
			return
		}
		revision := s.revision
		s.mu.Unlock()
		for _, id := range ids() {
			s.mu.Lock()
			current := revision == s.revision
			s.mu.Unlock()
			if !current {
				break
			}
			img := capture(id)
			if img == nil {
				continue
			}
			s.mu.Lock()
			callback := s.callback
			current = revision == s.revision
			s.mu.Unlock()
			if !current {
				break
			}
			callback(img, id)
		}
		<-ticker.C
	}
}
