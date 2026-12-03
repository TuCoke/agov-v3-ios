package framebus

import (
	"math"
	"sync"

	"gomaton.dev/sdk/internal/framebuffer"
)

type generation struct {
	size     [2]int
	retired  chan struct{}
	sequence uint64
}
type Sink func([]byte, int, int, int, int) func()

var mu sync.Mutex
var displays = map[int]*generation{0: {retired: make(chan struct{})}}
var sink Sink

func SetSink(fn Sink) { mu.Lock(); sink = fn; mu.Unlock() }
func Generation(id int) <-chan struct{} {
	mu.Lock()
	defer mu.Unlock()
	if g := displays[id]; g != nil {
		return g.retired
	}
	return nil
}
func invalidate(id int, keep bool, seq uint64) {
	if g := displays[id]; g != nil {
		close(g.retired)
		if sink != nil {
			sink(nil, 0, 0, 0, id)
		}
		delete(displays, id)
	}
	if keep {
		displays[id] = &generation{retired: make(chan struct{}), sequence: seq}
	}
}
func Register(id int) { mu.Lock(); defer mu.Unlock(); invalidate(id, true, 0) }
func RegisterDisplay(id, w, h int) {
	mu.Lock()
	defer mu.Unlock()
	invalidate(id, true, 0)
	displays[id].size = [2]int{w, h}
}
func DisplayInfo(id int) (int, int, float64, int) {
	mu.Lock()
	defer mu.Unlock()
	if g := displays[id]; id > 0 && g != nil && g.size[0] > 0 {
		return g.size[0], g.size[1], 3, 0
	}
	return 0, 0, 0, 0
}
func Forget(id int) { mu.Lock(); defer mu.Unlock(); invalidate(id, false, 0) }
func ClearVirtual() {
	mu.Lock()
	defer mu.Unlock()
	for id := range displays {
		if id > 0 {
			invalidate(id, false, 0)
		}
	}
}
func Reset(id int, seq uint64) {
	mu.Lock()
	defer mu.Unlock()
	if g := displays[id]; g != nil && seq > g.sequence {
		size := g.size
		invalidate(id, true, seq)
		displays[id].size = size
	}
}

// Prepare serializes lifecycle changes with selection of a sink. The caller
// completes its returned work outside the lifecycle lock, before releasing pixels.
func Prepare(src []byte, w, h, stride, id int, seq uint64) func() {
	mu.Lock()
	defer mu.Unlock()
	g := displays[id]
	if g == nil || (id > 0 && seq <= g.sequence) {
		return nil
	}
	g.sequence = seq
	if sink != nil {
		// Some native providers own pixels only through the last visible byte.
		// Present a full stride for every row without reading past their allocation.
		if h <= 0 || stride <= 0 || h > math.MaxInt/stride {
			return nil
		}
		if len(src) < stride*h {
			if required := framebuffer.SourceSize(w, h, stride); required == 0 || len(src) < required {
				return nil
			}
			padded := make([]byte, stride*h)
			copy(padded, src)
			src = padded
		}
		return sink(src, w, h, stride, id)
	}
	return nil
}
func SetCallback(cb func([]byte, int, int, int)) {
	if cb == nil {
		SetSink(nil)
		return
	}
	SetSink(func(src []byte, w, h, stride, id int) func() {
		if src == nil {
			cb(nil, 0, 0, id)
			return nil
		}
		return func() { cb(framebuffer.Pack(src, w, h, stride), w, h, id) }
	})
}
