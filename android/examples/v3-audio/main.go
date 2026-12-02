package main

import (
	"fmt"
	"log"
	"time"

	"gomaton.dev/sdk/core"
)

// Run on Android 11+ while the device plays audio. Only packet metadata is logged.
func main() {
	var configured bool
	var frames int
	var lastPTS int64
	var failure error
	core.AudioStreamSetCallback(func(data []byte, pts int64, config bool) {
		if config {
			configured = len(data) >= 2
			return
		}
		if !configured || len(data) == 0 || (frames > 0 && pts <= lastPTS) {
			failure = fmt.Errorf("invalid AAC output: config=%v length=%d pts=%d previous=%d", configured, len(data), pts, lastPTS)
			core.StopAudioEncoding()
			return
		}
		frames++
		lastPTS = pts
		if frames == 12 {
			core.StopAudioEncoding()
		}
	})
	defer core.AudioStreamSetCallback(nil)
	timeout := time.AfterFunc(10*time.Second, core.StopAudioEncoding)
	core.StartAudioEncoding()
	timeout.Stop()
	if failure != nil {
		log.Fatal(failure)
	}
	if frames < 12 {
		log.Fatalf("only %d AAC packets, config=%v", frames, configured)
	}
	log.Printf("received AAC configuration and %d access units, last PTS %d us", frames, lastPTS)
}
