//go:build android && cgo

package imgui

import "testing"

// Exercises both paths in one frame: SDK window setup and the generated docking bindings.
func TestBindingsShareRendererContext(t *testing.T) {
	if err := InitOffscreen(320, 240); err != nil {
		t.Fatal(err)
	}
	defer Close()
	color := ColorConvertFloat4ToU32(NewVec4(1, 0, 0, 1))
	for i := 0; i < 2; i++ {
		if !RenderFrame(func() {
			if Begin("binding-test") {
				SetWindowFontScale(1.25)
				if got := InternalCurrentWindow().FontWindowScale(); got != 1.25 {
					t.Errorf("window font scale = %v", got)
				}
				ForegroundDrawListViewportPtr().AddRectFilled(NewVec2(210, 115), NewVec2(245, 145), color)
			}
			End()
		}) {
			t.Fatal("frame did not render")
		}
	}
	frame := ReadFrame()
	if frame == nil {
		t.Fatal("missing rendered frame")
	}
	if pixel := frame.NRGBAAt(222, 122); pixel.R != 255 || pixel.G != 0 || pixel.B != 0 || pixel.A != 255 {
		t.Fatalf("unexpected fill pixel %v", pixel)
	}
}
