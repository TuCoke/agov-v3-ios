package main

import "C"
import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"sync"
	"time"

	"gomaton.dev/sdk/core"
	"gomaton.dev/sdk/internal/stream"
)

func capture(path string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	var mu sync.Mutex
	var packetErr error
	frames := 0
	core.H264StreamSetCallback(func(packet []byte) {
		mu.Lock()
		defer mu.Unlock()
		if packetErr != nil {
			return
		}
		if len(packet) < 6 || packet[0] != 0 || !bytes.HasPrefix(packet[1:], []byte{0, 0, 0, 1}) {
			packetErr = errors.New("invalid video packet header")
			return
		}
		_, packetErr = f.Write(packet[1:])
		frames++
	})
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	err = stream.Capture(ctx, stream.Config{FPS: 15, Bitrate: 1500000})
	core.H264StreamSetCallback(nil)
	mu.Lock()
	defer mu.Unlock()
	closeErr := f.Close()
	if errors.Is(err, context.DeadlineExceeded) {
		err = nil
	}
	if frames == 0 && packetErr == nil {
		packetErr = errors.New("no encoded frames")
	}
	return errors.Join(err, packetErr, closeErr)
}

//export AGOVRun
func AGOVRun() {
	path := os.Getenv("AGOV_AVC_OUTPUT")
	if path == "" {
		path = "capture.h264"
	}
	if err := capture(path); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
func main() {}
