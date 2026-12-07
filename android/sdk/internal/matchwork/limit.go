// Package matchwork bounds simultaneous native match work in one script.
package matchwork

import "runtime"

var slots = make(chan struct{}, max(1, min(2, runtime.GOMAXPROCS(0)/4)))

// Enter must precede score/scratch allocation, not just native thread creation.
func Enter() func() { slots <- struct{}{}; return func() { <-slots } }
