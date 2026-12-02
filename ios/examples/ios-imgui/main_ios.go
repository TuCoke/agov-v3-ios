package main

import "C"
import (
	"fmt"
	"gomaton.dev/sdk/imgui"
	"os"
)

//export AGOVRun
func AGOVRun() {
	if err := imgui.Init(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return
	}
	imgui.Run(func() {
		closeWindow := false
		if imgui.Begin("AutoAgent iOS") {
			imgui.Text("Metal renderer")
			closeWindow = imgui.Button("Close")
		}
		imgui.End()
		if closeWindow {
			imgui.Close()
		}
	})
}
func main() {}
