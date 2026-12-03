//go:build android && imgui_test

package console_test

import (
	"bytes"
	"gomaton.dev/sdk/console"
	"gomaton.dev/sdk/core"
	"gomaton.dev/sdk/hud"
	"gomaton.dev/sdk/images"
	"gomaton.dev/sdk/imgui"
	"image"
	"image/color"
	"image/png"
	"reflect"
	"testing"
)

func TestAndroidOverlayFrame(t *testing.T) {
	if err := imgui.InitOffscreen(320, 240); err != nil {
		t.Fatal(err)
	}
	defer imgui.Close()
	c := console.New().SetWindowPosition(8, 8).SetWindowSize(140, 96)
	defer c.Destroy()
	c.Println("Android overlay")
	h := hud.New().SetPosition(160, 80, 250, 140).SetBackgroundColor("#FF0000")
	defer h.Destroy()
	var order []string
	imgui.VdisplayRegister(77, func() { order = append(order, "display"); imgui.VdisplayUnregister(77) })
	imgui.ConsoleRegister(77, func() { order = append(order, "console") })
	defer imgui.ConsoleUnregister(77)
	imgui.HudRegister(77, func() { order = append(order, "hud") })
	defer imgui.HudUnregister(77)
	draw := func() {
		if !imgui.RenderFrame(func() { order = append(order, "frame") }) {
			t.Fatal("frame rejected")
		}
	}
	draw()
	draw()
	if !reflect.DeepEqual(order, []string{"frame", "display", "console", "hud", "frame", "console", "hud"}) {
		t.Fatal(order)
	}
	if p := imgui.ReadFrame().NRGBAAt(200, 100); p.R > 200 && p.G < 40 {
		t.Fatalf("native HUD leaked into the offscreen ImGui frame: %v", p)
	}
	h.Hide()
	c.Hide()
	draw()
	if h.IsVisible() || c.IsVisible() {
		t.Fatal("hide")
	}
	if p := imgui.ReadFrame().NRGBAAt(200, 100); p.R > 200 && p.G < 40 {
		t.Fatalf("hidden HUD pixel %v", p)
	}
	c.Show()
	c.Clear()
	h.Show()
	if !imgui.RenderFrame(nil) {
		t.Fatal("overlay-only frame rejected")
	}
	c.Destroy()
	h.Destroy()
	if c.IsVisible() || h.IsVisible() {
		t.Fatal("destroy left overlays visible")
	}
}
func TestAndroidScriptSignatures(t *testing.T) {
	if got := core.Shell("printf sdk-ok"); got != "sdk-ok" {
		t.Fatal(got)
	}
	img := image.NewNRGBA(image.Rect(5, 6, 19, 22))
	for y := 10; y < 14; y++ {
		for x := 9; x < 12; x++ {
			img.SetNRGBA(x, y, color.NRGBA{uint8(17 * x), uint8(13 * y), 50, 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img.SubImage(image.Rect(9, 10, 12, 14))); err != nil {
		t.Fatal(err)
	}
	tpl := buf.Bytes()
	if x, y := images.FindImageFromImage(img, &tpl, false, false, 1); x != 4 || y != 4 {
		t.Fatalf("match (%d,%d)", x, y)
	}
	if x, y := images.FindImage(0, 0, 0, 0, &tpl, false, false, 1, -1); x != -1 || y != -1 {
		t.Fatalf("invalid display (%d,%d)", x, y)
	}
}
