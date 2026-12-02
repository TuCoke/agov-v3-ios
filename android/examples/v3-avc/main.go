package main

import (
	"context"
	"errors"
	"fmt"
	"gomaton.dev/sdk/video"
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
	packets := 0
	ctx, cancel := context.WithTimeout(context.Background(), 1600*time.Millisecond)
	defer cancel()
	captureErr := video.CaptureH264(ctx, video.Config{DisplayID: 0, Width: 360, Height: 800, Bitrate: 500000, FPS: 30}, func(data []byte) error {
		_, err := file.Write(data)
		if err == nil {
			packets++
		}
		return err
	})
	ok := errors.Is(captureErr, context.DeadlineExceeded)
	closeErr := file.Close()
	if !ok || packets == 0 || closeErr != nil {
		panic(fmt.Sprintf("AVC capture failed: packets=%d capture=%v close=%v", packets, captureErr, closeErr))
	}
	fmt.Printf("display=0 AVC packets=%d\n", packets)
}
