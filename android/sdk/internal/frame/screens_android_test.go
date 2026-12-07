//go:build android

package frame

import (
	"image"
	"testing"
	"time"
)

func TestReplacedDisplayDropsInFlightFrame(t *testing.T) {
	entered, finish := make(chan struct{}), make(chan struct{})
	stale := image.NewNRGBA(image.Rect(0, 0, 3, 2))
	fresh := image.NewNRGBA(image.Rect(0, 0, 9, 4))
	old := RegisterDisplay(99, func() (*image.NRGBA, error) { close(entered); <-finish; return stale, nil })
	defer old()
	result := make(chan *image.NRGBA, 1)
	go func() { result <- Screen(99) }()
	select {
	case <-entered:
	case <-time.After(2 * time.Second):
		t.Fatal("capture did not start")
	}
	current := RegisterDisplay(99, func() (*image.NRGBA, error) { return fresh, nil })
	defer current()
	old()
	close(finish)
	select {
	case got := <-result:
		if got != nil {
			t.Fatal("stale frame delivered")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("capture blocked")
	}
	got := Screen(99)
	if got == nil || got.Bounds() != fresh.Bounds() {
		t.Fatal("replacement unavailable")
	}
	if got == fresh {
		t.Fatal("public screenshot aliases cache")
	}
	current()
	if Screen(99) != nil {
		t.Fatal("frame after release")
	}
}
