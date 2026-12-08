package axpoll

import (
	"testing"
	"time"
)

func TestFailureBurstIsBoundedAndSuccessResetsCadence(t *testing.T) {
	var elapsed time.Duration
	for failed := 1; failed <= 30; failed++ {
		d := Delay(failed)
		if d < 200*time.Millisecond || d > 2*time.Second {
			t.Fatalf("unbounded failure delay: %v", d)
		}
		elapsed += d
	}
	if elapsed < 50*time.Second {
		t.Fatal("persistent failures still hammer AX", elapsed)
	}
	if Delay(0) != 100*time.Millisecond {
		t.Fatal("success did not restore normal polling")
	}
	if Delay(1<<30) != 2*time.Second {
		t.Fatal("long failure streak overflowed")
	}
}
