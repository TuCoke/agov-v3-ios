package main

import (
	"fmt"
	"gomaton.dev/sdk/core"
	"gomaton.dev/sdk/images"
	"gomaton.dev/sdk/opencv"
	"gomaton.dev/sdk/vdisplay"
)

func main() {
	img := images.Capture(0, 0, 32, 24)
	if img == nil || img.Bounds().Dx() != 32 || img.Bounds().Dy() != 24 {
		panic("capture size mismatch")
	}
	mat := opencv.NewMatWithSize(24, 32, opencv.MatTypeCV8UC1)
	defer mat.Close()
	if mat.Rows() != 24 || mat.Cols() != 32 {
		panic("native OpenCV size mismatch")
	}
	d, err := vdisplay.CreateWithError(640, 360, 160)
	if err != nil {
		panic(err)
	}
	id := d.GetDisplayId()
	func() {
		defer d.Destroy()
		w, h, dpi, _ := core.DeviceGetDisplayInfo(id)
		if w != 640 || h != 360 || dpi != 160 {
			panic("virtual display geometry mismatch")
		}
	}()
	w, h, _, _ := core.DeviceGetDisplayInfo(id)
	if w != 0 || h != 0 {
		panic("virtual display still exists")
	}
	fmt.Printf("capture=32x24 OpenCV=24x32 display=%d created and released\n", id)
}
