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
