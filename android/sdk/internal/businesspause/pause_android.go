//go:build android

// Package businesspause coordinates Android SDK business checkpoints only.
// Capture, rendering, Binder and lifecycle/control receivers must not wait here.
package businesspause

import "sync"

var mu sync.Mutex
var paused bool
var epoch uint64
var cond = sync.NewCond(&mu)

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

func Wait() {
	mu.Lock()
	for paused {
		cond.Wait()
	}
	mu.Unlock()
}

func Snapshot() (bool, uint64) {
	mu.Lock()
	defer mu.Unlock()
	return paused, epoch
}
