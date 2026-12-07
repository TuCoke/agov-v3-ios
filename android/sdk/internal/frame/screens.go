//go:build android

package frame

import (
	"fmt"
	"image"
	"sort"
	"sync"
	"time"
)

type displaySource struct {
	capture func() (*image.NRGBA, error)
	rgb     rgbFrameCache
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
		return
	}
	if entry, ok := displays.Load(id); ok {
		entry.(*displaySource).rgb.invalidate()
	}
}

func displayRGB(id int) ([]byte, int, int, error) {
	if id == 0 {
		return mainRGBSource.rgb.read(time.Now, func() bool { return true }, mainRGBSource.capture)
	}
	entry, ok := displays.Load(id)
	if !ok {
		return nil, 0, 0, fmt.Errorf("display %d frame unavailable", id)
	}
	source := entry.(*displaySource)
	return source.rgb.read(time.Now, func() bool { current, _ := displays.Load(id); return current == source }, source.capture)
}

// RegisterDisplay tracks displays owned by this script.
func RegisterDisplay(id int, capture func() (*image.NRGBA, error)) func() {
	source := &displaySource{capture: capture}
	displays.Store(id, source)
	return func() { displays.CompareAndDelete(id, source) }
}

func Screen(id int) *image.NRGBA {
	if id == 0 {
		rgba, w, h, err := RGBA()
		if err != nil {
			return nil
		}
		for offset := 3; offset < len(rgba); offset += 4 {
			rgba[offset] = 255
		}
		return &image.NRGBA{Pix: rgba, Stride: w * 4, Rect: image.Rect(0, 0, w, h)}
	}
	entry, ok := displays.Load(id)
	if !ok {
		return nil
	}
	img, err := entry.(*displaySource).capture()
	current, _ := displays.Load(id)
	if err != nil || current != entry {
		return nil
	}
	return img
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
