package vdisplayhost

import (
	"errors"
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
}

func newSnapshot() *snapshot { return &snapshot{changed: make(chan struct{})} }
func (s *snapshot) publish(epoch, seq uint64, frame *image.NRGBA, disconnect bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if epoch < s.epoch || epoch == s.epoch && (s.closedEpoch || !disconnect && seq <= s.sequence) {
		return
	}
	s.epoch, s.sequence, s.frame, s.closedEpoch = epoch, seq, frame, disconnect
	close(s.changed)
	s.changed = make(chan struct{})
}
func (s *snapshot) wait(epoch, seq uint64, deadline <-chan time.Time) (*image.NRGBA, error) {
	for {
		s.mu.Lock()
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
