package inputdevice

import "testing"

func TestGesturePinsBackendAcrossFingers(t *testing.T) {
	for _, native := range []bool{false, true} {
		var s gestureState
		queries := 0
		ready := func() bool { queries++; return native }
		if n, ok := s.selectEvent("d", 0, ready); !ok || n != native {
			t.Fatal("down", n, ok)
		}
		never := func() bool { t.Fatal("backend changed mid-gesture"); return !native }
		for _, e := range []struct {
			action string
			finger int
		}{{"m", 0}, {"d", 1}, {"u", 0}, {"m", 1}, {"u", 1}} {
			if n, ok := s.selectEvent(e.action, e.finger, never); !ok || n != native {
				t.Fatal(e, n, ok)
			}
		}
		if s.contacts != 0 || queries != 1 {
			t.Fatal("unbalanced contacts", s, queries)
		}
		if n, ok := s.selectEvent("d", 0, func() bool { return !native }); !ok || n == native {
			t.Fatal("new gesture did not re-evaluate readiness")
		}
	}
}

func TestGestureRejectsDuplicateAndOrphanEvents(t *testing.T) {
	var s gestureState
	ready := func() bool { return true }
	if _, ok := s.selectEvent("m", 0, ready); ok {
		t.Fatal("orphan move")
	}
	if _, ok := s.selectEvent("u", 0, ready); ok {
		t.Fatal("orphan up")
	}
	s.selectEvent("d", 0, ready)
	if _, ok := s.selectEvent("d", 0, ready); ok {
		t.Fatal("duplicate down")
	}
	for _, finger := range []int{-1, 10} {
		if _, ok := s.selectEvent("d", finger, ready); ok {
			t.Fatal("invalid finger")
		}
	}
	if s.contacts != 1 {
		t.Fatal("rejected event modified contacts")
	}
	s.failed = true
	if _, ok := s.selectEvent("d", 1, ready); ok {
		t.Fatal("failed gesture accepted a new finger")
	}
	if s.contacts != 1 {
		t.Fatal("failed down retained another contact")
	}
	s.selectEvent("u", 0, ready)
	s.selectEvent("d", 0, ready)
	if s.failed {
		t.Fatal("failure leaked into new gesture")
	}
}
