package main

import (
	"crypto/sha256"
	"fmt"
	"gomaton.dev/sdk/app"
	"gomaton.dev/sdk/images"
	"gomaton.dev/sdk/vdisplay"
	"runtime"
)

func lifecycleStress() {
	runtime.GC()
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	for round := 0; round < 10; round++ {
		var views []*vdisplay.Vdisplay
		for i := 0; i < 5; i++ {
			v := vdisplay.Create(160+round*2, 240+i*2, 160)
			if v == nil {
				panic("lifecycle create")
			}
			views = append(views, v)
			if !v.LaunchApp(app.SelfPackage()) {
				panic("lifecycle launch")
			}
		}
		for _, v := range views {
			im := images.CaptureScreen(0, 0, 0, 0, v.GetDisplayId())
			if im == nil {
				panic("lifecycle capture")
			}
			hash := sha256.Sum256(im.Pix)
			id := v.GetDisplayId()
			v.Destroy()
			if images.CaptureScreen(0, 0, 0, 0, id) != nil {
				panic("destroyed screen returned cached pixels")
			}
			if hash != sha256.Sum256(im.Pix) {
				panic("destroy changed retained public screenshot")
			}
		}
	}
	runtime.GC()
	runtime.ReadMemStats(&after)
	fmt.Printf("[LIFECYCLE-PASS] 10 rounds x 5 own displays, resize buckets, destroyed IDs reject capture, retained screenshot immutable; heapBeforeMiB=%.3f heapAfterMiB=%.3f\n", float64(before.HeapAlloc)/(1<<20), float64(after.HeapAlloc)/(1<<20))
}
