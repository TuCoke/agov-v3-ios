package vdisplayhost

import (
	"errors"
	"gomaton.dev/sdk/internal/framebus"
	"image"
	"sync"
	"time"
)

// A newer epoch denotes a new connection. A reset invalidates that epoch's
// frames up through its sequence. Callers only accept the exact requested frame.
type snapshot struct {
	mu              sync.Mutex
	changed         chan struct{}
	epoch, sequence uint64
	frame           *image.NRGBA
	closedEpoch     bool
	retired         bool
	signalOnly      bool // Immutable after registration; no owned pixel result needed.
}

func newSnapshot() *snapshot { return &snapshot{changed: make(chan struct{})} }
func (s *snapshot) publish(epoch, seq uint64, frame *image.NRGBA, disconnect bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.retired || epoch < s.epoch || epoch == s.epoch && (s.closedEpoch || !disconnect && seq <= s.sequence) {
		return
	}
	s.epoch, s.sequence, s.frame, s.closedEpoch = epoch, seq, frame, disconnect
	close(s.changed)
	s.changed = make(chan struct{})
}
func (s *snapshot) wait(epoch, seq uint64, deadline <-chan time.Time) (*image.NRGBA, error) {
	for {
		s.mu.Lock()
		if s.retired {
			s.mu.Unlock()
			return nil, errors.New("display capture retired")
		}
		e, n, closed, img, ch := s.epoch, s.sequence, s.closedEpoch, s.frame, s.changed
		s.mu.Unlock()
		if e > epoch || e == epoch && (closed || n > seq || n == seq && img == nil) {
			return nil, errors.New("virtual frame invalidated")
		}
		if e == epoch && n == seq && img != nil {
			return img, nil
		}
		select {
		case <-ch:
		case <-deadline:
			return nil, errors.New("virtual frame timed out")
		}
	}
}

// Control replies and media events can each announce a new host connection.
type captureRegistry struct {
	sync.Mutex
	pending      map[int]*snapshot
	epoch        uint64
	disconnected bool
}

// Caller holds the registry lock.
func (r *captureRegistry) observe(epoch uint64) bool {
	if epoch == 0 || epoch < r.epoch {
		return false
	}
	if epoch > r.epoch {
		framebus.ClearVirtual()
		r.epoch, r.disconnected = epoch, false
		for _, s := range r.pending {
			s.publish(epoch, 0, nil, false)
		}
	}
	return !r.disconnected
}

func (r *captureRegistry) begin(id int) *snapshot {
	return r.beginMode(id, false)
}
func (r *captureRegistry) beginMode(id int, signalOnly bool) *snapshot {
	r.Lock()
	defer r.Unlock()
	if r.pending[id] != nil {
		return nil
	}
	s := newSnapshot()
	s.signalOnly = signalOnly
	s.publish(r.epoch, 0, nil, r.disconnected)
	r.pending[id] = s
	return s
}

// retire detaches the current waiter before a display is destroyed or replaced.
// A callback already copying pixels still owns its old snapshot, not the new one.
func (r *captureRegistry) retire(id int) {
	r.Lock()
	defer r.Unlock()
	if s := r.pending[id]; s != nil {
		delete(r.pending, id)
		s.mu.Lock()
		s.retired = true
		s.frame = nil
		close(s.changed)
		s.mu.Unlock()
	}
}

func (r *captureRegistry) finish(id int, s *snapshot) {
	r.Lock()
	defer r.Unlock()
	if r.pending[id] == s {
		delete(r.pending, id)
	}
}

// The native callback borrows the buffer until it returns. Strip row padding
// while making the owned copy required by image.NRGBA.
func frameExtent(w, h, stride int) (int, bool) {
	if w <= 0 || h <= 0 || w > 8192 || h > 8192 || w*h > 33554432 || stride < w*4 || stride > 8192*4 {
		return 0, false
	}
	return (h-1)*stride + w*4, true
}

func copyFrame(src []byte, w, h, stride int) *image.NRGBA {
	dst := image.NewNRGBA(image.Rect(0, 0, w, h))
	if stride == dst.Stride {
		copy(dst.Pix, src)
		return dst
	}
	for y := 0; y < h; y++ {
		copy(dst.Pix[y*dst.Stride:(y+1)*dst.Stride], src[y*stride:y*stride+dst.Stride])
	}
	return dst
}
