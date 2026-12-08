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
	"gomaton.dev/sdk/internal/vdisplayhost"
	"sync"
	"time"
	"unsafe"
)

// encoderPixels returns an owned frame in VideoToolbox's BGRA byte order.
func encoderPixels(id int) ([]byte, int, int, error) {
	if id == 0 {
		pixels, w, h := ScreenshotRaw()
		return pixels, w, h, nil
	}
	Mutex.Lock(id)
	defer Mutex.Unlock(id)
	frame, info, err := CaptureVirtualScreen(id)
	if err != nil && info.HasSource && info.Status == -1 {
		frame, err = vdisplayhost.Capture(id)
	}
	if err != nil {
		return nil, 0, 0, fmt.Errorf("capture display %d: %w", id, err)
	}
	// Both virtual capture paths return owned, tightly packed NRGBA pixels.
	for i := 0; i < len(frame.Pix); i += 4 {
		frame.Pix[i], frame.Pix[i+2] = frame.Pix[i+2], frame.Pix[i]
	}
	return frame.Pix, frame.Rect.Dx(), frame.Rect.Dy(), nil
}

// runAVC owns the encoder and its source buffers until cancellation.
func runAVC(ctx context.Context, c stream.Config) error {
	return runAVCPackets(ctx, c, nil)
}

var avcOwner sync.Mutex
var avcPacketLock sync.RWMutex
var avcPacketCallback func([]byte)

func runAVCPackets(ctx context.Context, c stream.Config, callback func([]byte) error) error {
	if !avcOwner.TryLock() {
		return errors.New("AVC encoder is busy")
	}
	defer avcOwner.Unlock()
	failures := make(chan error, 1)
	avcPacketLock.Lock()
	if callback != nil {
		avcPacketCallback = func(b []byte) {
			if err := callback(b); err != nil {
				select {
				case failures <- err:
				default:
				}
			}
		}
	}
	avcPacketLock.Unlock()
	defer func() { avcPacketLock.Lock(); avcPacketCallback = nil; avcPacketLock.Unlock() }()
	bitrate, fps := c.Bitrate, c.FPS
	if c.DisplayID < 0 || bitrate <= 0 || bitrate > 2147483647 || fps < 1 || fps > 60 {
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
		case err := <-failures:
			return err
		case <-ctx.Done():
			return ctx.Err()
		case <-tick.C:
		}
		pixels, w, h, err := encoderPixels(c.DisplayID)
		if err != nil {
			return err
		}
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
func agovIOSPacket(p unsafe.Pointer, length C.int) {
	avcPacketLock.RLock()
	cb := avcPacketCallback
	avcPacketLock.RUnlock()
	if cb != nil && p != nil && length > 1 {
		b := C.GoBytes(p, length)
		if b[0] == 0 {
			cb(b[1:])
		}
		return
	}
	deliverIOSPacket(p, length)
}

func init() {
	stream.Capture = runAVC
	stream.CapturePackets = runAVCPackets
}
