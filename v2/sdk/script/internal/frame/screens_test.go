package frame

import (
	"image"
	"testing"
	"time"
)

func TestReplacingCallbackDiscardsInFlightCapture(t *testing.T) {
	var s subscription
	ids := func() []int { return []int{7} }
	entered := make(chan struct{}, 1)
	resume := make(chan struct{})
	capture := func(int) *image.NRGBA {
		select {
		case entered <- struct{}{}:
		default:
		}
		<-resume
		return image.NewNRGBA(image.Rect(0, 0, 1, 1))
	}
	old := make(chan int, 1)
	next := make(chan int, 1)
	s.set(func(_ *image.NRGBA, id int) {
		select {
		case old <- id:
		default:
		}
	}, ids, capture)
	defer s.set(nil, ids, capture)
	select {
	case <-entered:
	case <-time.After(2 * time.Second):
		close(resume)
		t.Fatal("capture did not start")
	}
	s.set(func(_ *image.NRGBA, id int) {
		select {
		case next <- id:
		default:
		}
	}, ids, capture)
	close(resume)
	select {
	case id := <-next:
		if id != 7 {
			t.Fatalf("id=%v", id)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("replacement did not receive frame")
	}
	select {
	case id := <-old:
		t.Fatalf("replaced callback received frame %v", id)
	default:
	}
}

func TestUnregisterDoesNotRemoveReusedDisplayID(t *testing.T) {
	const id = 47
	source := func(width int) func() (*image.NRGBA, error) {
		return func() (*image.NRGBA, error) { return image.NewNRGBA(image.Rect(0, 0, width, 1)), nil }
	}
	old := RegisterDisplay(id, source(1))
	defer old()
	current := RegisterDisplay(id, source(2))
	defer current()
	old()
	if img := Screen(id); img == nil || img.Bounds().Dx() != 2 {
		t.Fatalf("replacement lost: %v", img)
	}
	current()
	if img := Screen(id); img != nil {
		t.Fatal("removed display still captured")
	}
}
