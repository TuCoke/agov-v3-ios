package main

import (
	"context"
	"errors"
	"fmt"
	"gomaton.dev/sdk/core"
	"gomaton.dev/sdk/internal/stream"
	"os"
	"time"
)

func main() {
	if len(os.Args) != 2 {
		panic("expected output filename")
	}
	file, err := os.Create(os.Args[1])
	if err != nil {
		panic(err)
	}
	var writeErr error
	packets := 0
	core.H264StreamSetCallback(func(id int, data []byte) {
		if id != 0 {
			panic("wrong display")
		}
		if writeErr == nil {
			_, writeErr = file.Write(data)
		}
		packets++
	})
	ctx, cancel := context.WithTimeout(context.Background(), 1600*time.Millisecond)
	defer cancel()
	captureErr := stream.Capture(ctx, stream.Config{DisplayID: 0, Width: 360, Height: 800, Bitrate: 500000, FPS: 30})
	ok := errors.Is(captureErr, context.DeadlineExceeded)
	core.H264StreamSetCallback(nil)
	closeErr := file.Close()
	if !ok || packets == 0 || writeErr != nil || closeErr != nil {
		panic(fmt.Sprintf("AVC capture failed: packets=%d write=%v close=%v", packets, writeErr, closeErr))
	}
	fmt.Printf("display=0 AVC packets=%d\n", packets)
}
