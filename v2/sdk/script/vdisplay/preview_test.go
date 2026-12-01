package vdisplay

import (
	"gomaton.dev/sdk/apkctl"
	"image"
	"image/color"
	"testing"
)

func TestPreviewRotationAndCoordinates(t *testing.T) {
	source := image.NewNRGBA(image.Rect(5, 10, 8, 12))
	source.SetNRGBA(6, 10, color.NRGBA{R: 100, A: 255})
	rotated := rotatePreview(source)
	if rotated.Bounds() != image.Rect(0, 0, 2, 3) || rotated.NRGBAAt(1, 1).R != 100 {
		t.Fatal("incorrect clockwise rotation")
	}
	v := &Vdisplay{id: 20}
	v.preview.width = 3
	v.preview.height = 2
	v.preview.stop = make(chan struct{})
	v.preview.rotated = true
	calls := 0
	v.SetTouchCallback(func(x, y, a, id int) {
		if x != 1 || y != 0 || a != 0 || id != 20 {
			t.Fatalf("invalid mapping %d,%d %d %d", x, y, a, id)
		}
		calls++
	})
	e := apkctl.Event{Kind: "vdisplay.pointer", ContextID: "vdisplay-20", Message: "down,1,1"}
	if !v.HandlePreviewEvent(e) || calls != 1 {
		t.Fatal("pointer event missing")
	}
	e.ContextID = "vdisplay-21"
	if v.HandlePreviewEvent(e) {
		t.Fatal("different preview routed")
	}
}
