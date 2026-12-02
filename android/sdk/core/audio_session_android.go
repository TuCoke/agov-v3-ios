package core

import (
	"sync"
	"sync/atomic"
)

type audioSessions struct {
	generation atomic.Uint64
	owner      sync.Mutex
}

func (s *audioSessions) start(run func(uint64)) {
	id := s.generation.Add(1)
	s.owner.Lock()
	defer s.owner.Unlock()
	if s.active(id) {
		run(id)
	}
}

func (s *audioSessions) active(id uint64) bool { return s.generation.Load() == id }
func (s *audioSessions) stop()                 { s.generation.Add(1) }

var sessions audioSessions
var audioSubscriber struct {
	sync.RWMutex
	fn func([]byte, int64, bool)
}

func AudioStreamSetCallback(callback func(data []byte, pts int64, isConfig bool)) {
	audioSubscriber.Lock()
	audioSubscriber.fn = callback
	audioSubscriber.Unlock()
}

func audioCallback() func([]byte, int64, bool) {
	audioSubscriber.RLock()
	defer audioSubscriber.RUnlock()
	return audioSubscriber.fn
}
