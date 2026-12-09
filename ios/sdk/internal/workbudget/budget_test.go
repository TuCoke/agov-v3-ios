package workbudget

import (
	"sync"
	"testing"
)

func TestSharedBudgetReturnsToZero(t *testing.T) {
	var wg sync.WaitGroup
	for range 100 {
		wg.Add(1)
		go func() { defer wg.Done(); done := Enter(); done() }()
	}
	wg.Wait()
	a, p, n := Stats()
	if a != 0 || p > int64(n) || p < 1 {
		t.Fatalf("active=%d peak=%d capacity=%d", a, p, n)
	}
}
