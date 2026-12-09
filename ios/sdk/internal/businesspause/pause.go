// Package businesspause coordinates cooperative SDK business checkpoints.
// Capture, rendering, Binder, and lifecycle/control receivers must never wait here.
package businesspause

import "sync"

var (
	mu     sync.Mutex
	paused bool
	epoch  uint64
	cond   = sync.NewCond(&mu)
)

// SetPaused updates the cooperative pause state and wakes waiters when resumed.
func SetPaused(value bool) {
	mu.Lock()
	if paused != value {
		paused = value
		epoch++
	}
	if !paused {
		cond.Broadcast()
	}
	mu.Unlock()
}

// Wait blocks the current goroutine while paused.
func Wait() {
	mu.Lock()
	for paused {
		cond.Wait()
	}
	mu.Unlock()
}

// Snapshot returns the current pause flag and monotonic transition epoch.
func Snapshot() (bool, uint64) {
	mu.Lock()
	defer mu.Unlock()
	return paused, epoch
}
