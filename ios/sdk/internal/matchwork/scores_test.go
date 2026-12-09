package matchwork

import (
	"math"
	"runtime"
	"sync"
	"testing"
)

func TestScoresAreExclusiveAndCleared(t *testing.T) {
	p := NewScorePool(64)
	a, b := p.Get(32), p.Get(32)
	if &a[0] == &b[0] {
		t.Fatal("simultaneous callers share storage")
	}
	a[0] = float32(math.Inf(-1))
	a[31] = float32(math.NaN())
	p.Put(a)
	p.Put(b)
	if len(p.available) != 1 {
		t.Fatal("retention exceeds one buffer")
	}
	c := p.Get(16)
	for _, v := range c {
		if v != 0 {
			t.Fatal("stale score")
		}
	}
	p.Put(c)
	c = p.Get(32)
	for _, v := range c {
		if v != 0 {
			t.Fatal("stale tail after growing length")
		}
	}
	p.Put(c)
	if n := testing.AllocsPerRun(100, func() { b := p.Get(32); p.Put(b) }); n != 0 {
		t.Fatalf("warm allocations: %v", n)
	}
}

func TestLargeScoresAreNotRetained(t *testing.T) {
	p := NewScorePool(64)
	small := p.Get(16)
	p.Put(small)
	large := p.Get(65)
	p.Put(large)
	if got := p.Get(16); &got[0] != &small[0] {
		t.Fatal("large request evicted useful bounded buffer")
	}
	if p.Get(0) != nil || p.Get(-1) != nil {
		t.Fatal("empty request")
	}
	disabled := NewScorePool(0)
	disabled.Put(disabled.Get(8))
	if len(disabled.available) != 0 {
		t.Fatal("disabled cache retained memory")
	}
}

func TestConcurrentScoreOwnership(t *testing.T) {
	p := NewScorePool(64)
	var wg sync.WaitGroup
	for worker := 1; worker <= 8; worker++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for i := 0; i < 100; i++ {
				b := p.Get(32)
				for j := range b {
					b[j] = float32(id)
				}
				runtime.Gosched()
				for _, v := range b {
					if v != float32(id) {
						t.Error("scratch modified by another caller")
						return
					}
				}
				p.Put(b)
			}
		}(worker)
	}
	wg.Wait()
	if len(p.available) > 1 {
		t.Fatal("retention exceeds bound")
	}
}
