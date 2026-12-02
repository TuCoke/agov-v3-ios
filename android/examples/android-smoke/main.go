package main

import (
	"fmt"
	"image"
	"image/color"
	"os"

	"github.com/Dasongzi1366/AutoGo/device"
	"github.com/Dasongzi1366/AutoGo/dotocr"
)

// This standalone probe has no WebUI assets.
func _showUi() {}

func main() {
	width, height, dpi, rotation := device.GetDisplayInfo(0)
	fmt.Printf("display=0 size=%dx%d dpi=%d rotation=%d\n", width, height, dpi, rotation)
	if width <= 0 || height <= 0 {
		fmt.Fprintln(os.Stderr, "main display unavailable")
		os.Exit(1)
	}
	handle := dotocr.SetDict("X$FFFF$1$1$4")
	if handle <= 0 {
		fmt.Fprintln(os.Stderr, "dictionary load failed")
		os.Exit(1)
	}
	img := image.NewNRGBA(image.Rect(0, 0, 24, 20))
	for y := 6; y < 10; y++ {
		for x := 4; x < 8; x++ {
			img.SetNRGBA(x, y, color.NRGBA{255, 255, 255, 255})
		}
	}
	x, y := dotocr.FindStrFromImage(img, "X", "FFFFFF", 1, handle)
	fmt.Printf("glyph=X position=(%d,%d) expected=(4,6)\n", x, y)
	if x != 4 || y != 6 {
		os.Exit(1)
	}
}
