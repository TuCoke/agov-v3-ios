package businesspause

import (
	"testing"
	"time"
)

func TestPauseResumeAndEpoch(t *testing.T) {
	SetPaused(false)
	p, e0 := Snapshot()
	if p {
		t.Fatal("expected unpaused")
	}

	SetPaused(true)
	p, e1 := Snapshot()
	if !p || e1 != e0+1 {
		t.Fatalf("expected paused epoch=%d, got paused=%v epoch=%d", e0+1, p, e1)
	}

	resumed := make(chan struct{})
	go func() {
		Wait()
		close(resumed)
	}()

	select {
	case <-resumed:
		t.Fatal("Wait returned while paused")
	case <-time.After(30 * time.Millisecond):
	}

	SetPaused(false)
	select {
	case <-resumed:
	case <-time.After(time.Second):
		t.Fatal("Wait did not unblock after SetPaused(false)")
	}
}
