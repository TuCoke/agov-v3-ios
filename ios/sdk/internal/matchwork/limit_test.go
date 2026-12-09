package matchwork

import (
	"gomaton.dev/sdk/internal/workbudget"
	"sync"
	"testing"
	"time"
)

func TestConcurrentNativeJobsWaitForBudget(t *testing.T) {
	_, _, limit := workbudget.Stats()
	releases := make([]func(), limit)
	for i := range releases {
		releases[i] = Enter()
	}
	entered := make(chan struct{})
	finished := make(chan struct{})
	go func() { release := Enter(); close(entered); release(); close(finished) }()
	select {
	case <-entered:
		t.Fatal("exceeded native job budget")
	case <-time.After(20 * time.Millisecond):
	}
	releases[0]()
	select {
	case <-finished:
	case <-time.After(time.Second):
		t.Fatal("budget did not release")
	}
	for _, release := range releases[1:] {
		release()
	}
	var wg sync.WaitGroup
	for range 16 {
		wg.Add(1)
		go func() { defer wg.Done(); release := Enter(); release() }()
	}
	wg.Wait()
}
