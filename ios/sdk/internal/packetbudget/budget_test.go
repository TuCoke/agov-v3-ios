package packetbudget

import (
	"sync"
	"testing"
)

func TestBoundAndRelease(t *testing.T) {
	b := New(12)
	if !b.Acquire(8) || b.Acquire(5) || b.Acquire(-1) {
		t.Fatal("budget exceeded")
	}
	b.Release(8)
	var wg sync.WaitGroup
	for range 100 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if b.Acquire(4) {
				if b.Used() > 12 {
					t.Error("limit exceeded")
				}
				b.Release(4)
			}
		}()
	}
	wg.Wait()
	if b.Used() != 0 {
		t.Fatal("budget leaked")
	}
}
