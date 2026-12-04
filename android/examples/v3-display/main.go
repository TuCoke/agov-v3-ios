package main

import (
	"fmt"
	"gomaton.dev/sdk/core"
	"gomaton.dev/sdk/device"
	"os"
	"strconv"
)

func main() {
	w, h, d, r := device.GetDisplayInfo()
	fmt.Printf("display=0 width=%d height=%d dpi=%d rotation=%d\n", w, h, d, r)
	a, b, c, e := core.DeviceGetDisplayInfo(2147483647)
	fmt.Printf("absent display: %d %d %d %d\n", a, b, c, e)
	total, available := device.GetTotalMem(), device.GetAvailMem()
	fmt.Printf("memory KiB: total=%d available=%d\n", total, available)
	if w <= 0 || h <= 0 || d <= 0 || a != 0 || b != 0 || c != 0 || e != 0 || available <= 0 || available > total {
		os.Exit(1)
	}
	if len(os.Args) == 5 && os.Args[1] == "--check-display" {
		id, errID := strconv.Atoi(os.Args[2])
		width, errW := strconv.Atoi(os.Args[3])
		height, errH := strconv.Atoi(os.Args[4])
		if errID != nil || errW != nil || errH != nil {
			os.Exit(2)
		}
		dw, dh, dd, dr := core.DeviceGetDisplayInfo(id)
		fmt.Printf("display=%d width=%d height=%d dpi=%d rotation=%d\n", id, dw, dh, dd, dr)
		if dw != width || dh != height {
			os.Exit(1)
		}
	}
	if len(os.Args) == 2 && os.Args[1] == "--exit-seven" {
		os.Exit(7)
	}
}
