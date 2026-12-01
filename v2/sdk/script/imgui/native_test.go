package imgui

import (
	"gomaton.dev/sdk/apkctl"
	"testing"
)

func TestFrameLoopClosesAndReinitializes(t *testing.T) {
	previous := backend
	t.Cleanup(func() { Close(); backend = previous })
	starts, finishes, releases := 0, 0, 0
	backend = renderBackend{
		init:   func(int, int) bool { return true },
		close:  func() { releases++ },
		thread: func() int64 { return 1 },
		start:  func(float32) { starts++ },
		finish: func() { finishes++ },
	}
	if err := Init(); err != nil {
		t.Fatal(err)
	}
	Run(func() { Close() })
	if starts != 1 || finishes != 1 || releases != 1 || active() {
		t.Fatalf("start=%d finish=%d release=%d active=%v", starts, finishes, releases, active())
	}
	if err := Init(); err != nil {
		t.Fatal(err)
	}
	Close()
	if releases != 2 {
		t.Fatalf("release=%d", releases)
	}
}

func TestHostPointerRoutesOnlyMatchingCanvas(t *testing.T) {
	previous := backend
	t.Cleanup(func() { Close(); backend = previous })
	type sample struct {
		x, y float32
		down bool
	}
	var samples []sample
	backend = renderBackend{
		init:    func(int, int) bool { return true },
		close:   func() {},
		thread:  func() int64 { return 1 },
		pointer: func(x, y float32, down bool) { samples = append(samples, sample{x, y, down}) },
	}
	if err := InitOffscreen(100, 50); err != nil {
		t.Fatal(err)
	}
	for _, event := range []apkctl.Event{
		{Kind: "imgui.pointer", ContextID: "other", Message: "down,1,2"},
		{Kind: "imgui.pointer", ContextID: "main", Message: "down,100,2"},
		{Kind: "imgui.pointer", ContextID: "main", Message: "down,1,2"},
		{Kind: "imgui.pointer", ContextID: "main", Message: "cancel,0,0"},
	} {
		HandleEvent("main", event)
	}
	if len(samples) != 2 || samples[0] != (sample{1, 2, true}) || samples[1] != (sample{-1, -1, false}) {
		t.Fatalf("samples=%v", samples)
	}
}
