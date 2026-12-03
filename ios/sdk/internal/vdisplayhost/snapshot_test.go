package vdisplayhost

import (
	"image"
	"testing"
	"time"
)

func TestCaptureSequenceAndEpoch(t *testing.T) {
	s := newSnapshot()
	frame := image.NewNRGBA(image.Rect(0, 0, 1, 1))
	s.publish(3, 2, frame, false)
	s.publish(2, 0, nil, true)
	go s.publish(3, 4, frame, false)
	if got, err := s.wait(3, 4, time.After(time.Second)); got != frame || err != nil {
		t.Fatal(got, err)
	}
	s.publish(3, 0, nil, true)
	s.publish(3, 5, frame, false)
	if _, err := s.wait(3, 5, nil); err == nil {
		t.Fatal("accepted disconnected frame")
	}
	s.publish(4, 1, frame, false)
	if got, err := s.wait(4, 1, nil); got != frame || err != nil {
		t.Fatal(got, err)
	}
}

func TestReconnectAcrossDisplays(t *testing.T) {
	r := captureRegistry{pending: make(map[int]*snapshot)}
	first, second := r.begin(10), r.begin(20)
	if r.begin(10) != nil {
		t.Fatal("accepted overlapping capture")
	}
	frame := image.NewNRGBA(image.Rect(0, 0, 1, 1))
	r.observe(5)
	first.publish(5, 7, frame, false)
	r.observe(6)
	if r.observe(5) {
		t.Fatal("accepted stale control reply")
	}
	for _, s := range []*snapshot{first, second} {
		if _, err := s.wait(5, 7, nil); err == nil {
			t.Fatal("old capture survived reconnect")
		}
	}
	second.publish(6, 1, frame, false)
	r.observe(6)
	if got, err := second.wait(6, 1, nil); err != nil || got != frame {
		t.Fatal("lost media before reply")
	}
}

func TestRetirementIsScopedToSnapshot(t *testing.T) {
	r := captureRegistry{pending: make(map[int]*snapshot)}
	old := r.begin(7)
	other := r.begin(8)
	r.retire(7)
	next := r.begin(7)
	r.finish(7, old)
	if r.pending[7] != next || r.pending[8] != other {
		t.Fatal("unrelated capture removed")
	}
	img := image.NewNRGBA(image.Rect(0, 0, 1, 1))
	old.publish(1, 2, img, false)
	if _, err := old.wait(1, 2, nil); err == nil {
		t.Fatal("retired snapshot accepted pixels")
	}
	next.publish(1, 3, img, false)
	if got, err := next.wait(1, 3, nil); err != nil || got != img {
		t.Fatal("replacement capture failed")
	}
}

func TestPaddedNativeFrame(t *testing.T) {
	n, ok := frameExtent(1, 2, 8)
	if !ok || n != 12 {
		t.Fatal(n, ok)
	}
	src := []byte{1, 2, 3, 4, 99, 99, 99, 99, 5, 6, 7, 8}
	got := copyFrame(src, 1, 2, 8)
	src[0] = 0
	if got.Stride != 4 || string(got.Pix) != string([]byte{1, 2, 3, 4, 5, 6, 7, 8}) {
		t.Fatal(got)
	}
	for _, dims := range [][3]int{{2, 2, 7}, {0, 1, 4}, {8192, 8192, 32768}, {1, 3, int(^uint(0) >> 1)}} {
		if _, ok := frameExtent(dims[0], dims[1], dims[2]); ok {
			t.Fatal(dims)
		}
	}
}
