// Package workbudget bounds simultaneous expensive native inference/matching.
package workbudget

import (
	"runtime"
	"sync/atomic"
)

var slots = make(chan struct{}, max(1, min(2, runtime.GOMAXPROCS(0)/4)))
var active, peak atomic.Int64

func Enter() func() {
	slots <- struct{}{}
	n := active.Add(1)
	for p := peak.Load(); n > p && !peak.CompareAndSwap(p, n); p = peak.Load() {
	}
	return func() { active.Add(-1); <-slots }
}

func Stats() (int64, int64, int) { return active.Load(), peak.Load(), cap(slots) }
