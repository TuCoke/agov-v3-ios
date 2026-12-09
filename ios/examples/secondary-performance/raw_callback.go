package main

import (
	"fmt"
	"gomaton.dev/sdk/core"
	"gomaton.dev/sdk/images"
	"image"
	"sync"
	"sync/atomic"
	"time"
)

func awaitRawState(wanted bool) {
	for end := time.Now().Add(3 * time.Second); time.Now().Before(end); {
		if core.MainCaptureState().BackgroundActive == wanted {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	panic("raw callback lifecycle did not settle")
}
func rawCallbackCheck() {
	var count atomic.Int64
	for round := 0; round < 2; round++ {
		signal := make(chan struct{})
		var once sync.Once
		images.SetCallback(func(im *image.NRGBA) {
			if im == nil {
				return
			}
			count.Add(1)
			once.Do(func() { images.SetCallback(nil); close(signal) })
		})
		select {
		case <-signal:
		case <-time.After(5 * time.Second):
			images.SetCallback(nil)
			panic("raw callback missing")
		}
		awaitRawState(false)
	}
	core.RawFrameStart()
	awaitRawState(true)
	images.SetCallback(nil)
	time.Sleep(150 * time.Millisecond)
	if !core.MainCaptureState().BackgroundActive {
		panic("image callback stopped externally started raw stream")
	}
	core.RawFrameStop()
	awaitRawState(false)
	fmt.Printf("[RAW-CALLBACK-PASS] delivered=%d; unsubscribe inside callback, resubscribe, idle stop, external raw owner preserved\n", count.Load())
}
