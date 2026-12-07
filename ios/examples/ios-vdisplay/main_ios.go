//go:build ios && cgo

package main

import "C"
import (
	"fmt"
	"gomaton.dev/sdk/images"
	"gomaton.dev/sdk/vdisplay"
	"os"
)

//export AGOVRun
func AGOVRun() {
	display := vdisplay.Create(720, 1280, 320)
	if display == nil {
		fmt.Fprintln(os.Stderr, "virtual display host did not create a screen")
		os.Exit(1)
	}
	defer display.Destroy()
	display.SetTitle("v3 preview")
	display.SetTouchCallback(func(x, y, action, id int) { fmt.Printf("display %d action %d at (%d,%d)\n", id, action, x, y) })
	display.ShowPreviewWindow()
	defer display.HidePreviewWindow()
	if frame := images.CaptureScreen(0, 0, 0, 0, display.GetDisplayId()); frame != nil {
		fmt.Println(frame.Bounds())
	} else {
		fmt.Fprintln(os.Stderr, "no virtual frame received")
	}
}

func main() {}
