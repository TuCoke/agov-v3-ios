package core

/*
#cgo LDFLAGS: -framework VideoToolbox -framework CoreMedia -framework CoreVideo -framework Foundation
#include "encoder_ios.h"
#include <string.h>
*/
import "C"
import (
	"context"
	"errors"
	"fmt"
	"gomaton.dev/sdk/internal/stream"
	"time"
	"unsafe"
)

// runAVC owns the encoder and its source buffers until cancellation.
func runAVC(ctx context.Context, bitrate, fps int) error {
	if bitrate <= 0 || bitrate > 2147483647 || fps < 1 || fps > 60 {
		return errors.New("invalid AVC settings")
	}
	var session unsafe.Pointer
	var width, height int
	defer func() {
		if session != nil {
			C.agov_avc_finish(session)
		}
	}()
	start := time.Now()
	tick := time.NewTicker(time.Second / time.Duration(fps))
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-tick.C:
		}
		pixels, w, h := ScreenshotRaw()
		if w <= 0 || h <= 0 || len(pixels)/h < 4*w {
			return errors.New("invalid BGRA screen buffer")
		}
		var forceKeyFrame C.int
		if session == nil || width != w || height != h {
			forceKeyFrame = 1
			if session != nil {
				status := C.agov_avc_finish(session)
				session = nil
				if status != 0 {
					return fmt.Errorf("drain H.264 encoder before resize: OSStatus %d", status)
				}
			}
			session = C.agov_avc_create(C.int(w), C.int(h), C.int(bitrate))
			if session == nil {
				return errors.New("VideoToolbox session creation failed")
			}
			width, height = w, h
		}
		status := C.agov_avc_frame(session, (*C.uint8_t)(unsafe.Pointer(&pixels[0])), C.size_t(len(pixels)/h), C.int(w), C.int(h), C.int64_t(time.Since(start).Microseconds()), forceKeyFrame)
		if status != 0 {
			return fmt.Errorf("encode H.264 frame %dx%d: OSStatus %d", w, h, status)
		}
	}
}

//export agovIOSPacket
func agovIOSPacket(p unsafe.Pointer, length C.int) { deliverIOSPacket(p, length) }

func init() {
	stream.Capture = func(ctx context.Context, c stream.Config) error {
		if c.DisplayID != 0 {
			return errors.New("iOS capture requires the primary display")
		}
		return runAVC(ctx, c.Bitrate, c.FPS)
	}
}
