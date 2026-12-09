package encoderpolicy

import (
	"testing"
	"time"
)

func TestStallBoundAndBackpressure(t *testing.T) {
	var p Policy
	now := time.Unix(1, 0)
	if p.Step(now, 0, 0) != Encode {
		t.Fatal("start")
	}
	if p.Step(now.Add(time.Second), 0, 4) != Skip {
		t.Fatal("pending budget")
	}
	for i := 1; i <= 3; i++ {
		if p.Step(now.Add(time.Duration(2*i)*time.Second), 0, 4) != Recover {
			t.Fatal("no recovery", i)
		}
	}
	if p.Step(now.Add(8*time.Second), 0, 0) != Fail {
		t.Fatal("unbounded retries")
	}
}
func TestStableProgressRestoresRetryBudget(t *testing.T) {
	var p Policy
	now := time.Unix(1, 0)
	p.Step(now, 0, 0)
	p.Step(now.Add(2*time.Second), 0, 0)
	for i := 3; i <= 15; i++ {
		if p.Step(now.Add(time.Duration(i)*time.Second), uint64(i), 0) != Encode {
			t.Fatal("progress rejected")
		}
	}
	if p.retries != 0 {
		t.Fatal("healthy output did not restore budget")
	}
	if p.Step(now.Add(17*time.Second), 15, 0) != Recover {
		t.Fatal("new stall did not recover")
	}
}
