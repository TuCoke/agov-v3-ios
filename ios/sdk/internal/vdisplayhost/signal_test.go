package vdisplayhost

import (
	"image"
	"testing"
	"time"
)

func TestSignalOnlyUsesExactSequenceAndRetirement(t *testing.T) {
	r := captureRegistry{pending: make(map[int]*snapshot), epoch: 3}
	s := r.beginMode(9, true)
	if s == nil || !s.signalOnly {
		t.Fatal("signal waiter not registered")
	}
	s.publish(3, 7, &image.NRGBA{}, false)
	if im, err := s.wait(3, 7, time.After(time.Second)); err != nil || im == nil || len(im.Pix) != 0 {
		t.Fatal("completion signal failed", err)
	}
	r.retire(9)
	if _, err := s.wait(3, 7, time.After(time.Second)); err == nil {
		t.Fatal("retired signal accepted")
	}
	normal := r.begin(9)
	if normal.signalOnly {
		t.Fatal("pixel capture lost owned result mode")
	}
}
