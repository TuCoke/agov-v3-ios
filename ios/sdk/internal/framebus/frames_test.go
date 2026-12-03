package framebus

import (
	"bytes"
	"testing"
)

func TestPerDisplayGenerationAndPixels(t *testing.T) {
	const id = 77
	Register(id)
	defer Forget(id)
	initial := Generation(id)
	other := Generation(0)
	var frame []byte
	var resets int
	SetCallback(func(p []byte, w, h, display int) {
		if display != id {
			t.Fatal(display)
		}
		if p == nil {
			resets++
			return
		}
		frame = p
	})
	defer SetCallback(nil)
	raw := []byte{1, 2, 3, 4, 0, 0, 5, 6, 7, 8}
	work := Prepare(raw, 1, 2, 6, id, 2)
	if work == nil {
		t.Fatal("missing frame")
	}
	work()
	if !bytes.Equal(frame, []byte{1, 2, 3, 4, 5, 6, 7, 8}) {
		t.Fatal(frame)
	}
	if Prepare(raw, 1, 2, 6, id, 1) != nil {
		t.Fatal("accepted stale frame")
	}
	Reset(id, 3)
	select {
	case <-initial:
	default:
		t.Fatal("old generation still active")
	}
	if resets != 1 || Generation(0) != other {
		t.Fatal("incorrect scope")
	}
	ClearVirtual()
	if Generation(id) != nil || resets != 2 {
		t.Fatal("disconnect did not clear display")
	}
}

func TestRegisteredGeometry(t *testing.T) {
	const id = 61
	check := func(w, h int, scale float64) {
		t.Helper()
		x, y, s, r := DisplayInfo(id)
		if x != w || y != h || s != scale || r != 0 {
			t.Fatalf("geometry = %d %d %v %d", x, y, s, r)
		}
	}
	RegisterDisplay(id, 720, 1280)
	check(720, 1280, 3)
	Reset(id, 1)
	check(720, 1280, 3)
	Forget(id)
	check(0, 0, 0)
	RegisterDisplay(id, 640, 480)
	ClearVirtual()
	check(0, 0, 0)
}
