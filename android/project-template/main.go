package main

import (
	"fmt"
	"gomaton.dev/sdk/device"
)

func main() {
	w, h, dpi, rotation := device.GetDisplayInfo()
	fmt.Println(w, h, dpi, rotation)
}
