package main

import "C"
import (
	"fmt"
	"gomaton.dev/sdk/device"
	"os"
)

//export AGOVRun
func AGOVRun() {
	w, h, scale, rotation := device.GetDisplayInfo(0)
	battery, state := device.GetBattery(), device.GetBatteryStatus()
	brightness := device.GetBrightness()
	total, available := device.GetTotalMem(), device.GetAvailMem()
	fmt.Printf("model=%q system=%q display=%dx%d scale=%.2f rotation=%d\n", device.Model, device.Release, w, h, scale, rotation)
	fmt.Printf("battery=%d state=%d brightness=%d memoryKiB=%d availableKiB=%d\n", battery, state, brightness, total, available)
	if device.Model == "" || device.Release == "" || w <= 0 || h <= 0 || !(scale > 0) ||
		rotation < 0 || rotation > 270 || rotation%90 != 0 || battery < -1 || battery > 100 ||
		state < 0 || state > 3 || brightness < 0 || brightness > 255 || total <= 0 || available < 0 || available > total {
		fmt.Fprintln(os.Stderr, "invalid iOS device snapshot")
		os.Exit(1)
	}
	if available == 0 {
		fmt.Println("available memory is zero; the bridge also returns zero when the system query fails")
	}
}

func main() {}
