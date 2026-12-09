package vdisplayhost

/*
#include "host.h"
*/
import "C"

import (
	"errors"
	"gomaton.dev/sdk/internal/framebus"
	"image"
	"sync/atomic"
	"time"
	"unsafe"
)

// Captures on different displays may overlap. A request only accepts its exact
// sequence and epoch, including when the frame arrives before the JSON reply.
var captures = captureRegistry{pending: make(map[int]*snapshot)}
var roiCaptures, roiOutputBytes atomic.Uint64

func ROIStats() (uint64, uint64) { return roiCaptures.Load(), roiOutputBytes.Load() }

// WithEncoderTarget validates both ends of synchronous native preparation.
// The consumer must not submit prepared pixels asynchronously until this returns.
func WithEncoderTarget(id int, prepare func(int, uint64, int, int) int) (int, error) {
	lookup := func() (virtualCaptureTarget, bool) {
		var t virtualCaptureTarget
		ok := vdisplayRequest("capture-target", map[string]any{"displayId": id}, &t)
		return t, ok
	}
	return prepareEncoderTarget(id, lookup, prepare)
}

// EncoderBGRAAvailable avoids allocating a speculative full frame for older hosts.
func EncoderBGRAAvailable() bool { return C.BridgeLocalDisplayBGRAAvailable() != 0 }

// CaptureROI returns independently owned pixels for a small requested region.
// Unsupported hosts/large regions retain the existing full-frame path.
func CaptureROI(id, x1, y1, x2, y2 int) (*image.NRGBA, int, error) {
	retired := framebus.Generation(id)
	if retired == nil {
		return nil, -5, errors.New("ROI display retired")
	}
	if C.BridgeLocalDisplayROIAvailable() == 0 {
		return nil, -1, errors.New("native ROI unavailable")
	}
	var result *image.NRGBA
	status, err := WithEncoderTarget(id, func(id int, generation uint64, w, h int) int {
		region, status := smallRegion(w, h, x1, y1, x2, y2)
		if status != 0 {
			return status
		}
		x1, y1 = region.Min.X, region.Min.Y
		rw, rh := region.Dx(), region.Dy()
		result = image.NewNRGBA(image.Rect(0, 0, rw, rh))
		return int(C.BridgeCopyLocalDisplayROI(C.int(id), C.uint64_t(generation), C.int(w), C.int(h), C.int(x1), C.int(y1), C.int(rw), C.int(rh), unsafe.Pointer(&result.Pix[0])))
	})
	if err != nil {
		return nil, status, err
	}
	select {
	case <-retired:
		return nil, -5, errors.New("ROI source retired during capture")
	default:
	}
	roiCaptures.Add(1)
	roiOutputBytes.Add(uint64(len(result.Pix)))
	return result, 0, nil
}

// CaptureEncoderBGRA is internal raw storage, never an NRGBA public image.
func CaptureEncoderBGRA(id int) ([]byte, int, int, int, error) {
	img, status, _, err := captureDirectFormat(id, func(id int) (virtualCaptureTarget, bool) {
		var t virtualCaptureTarget
		ok := vdisplayRequest("capture-target", map[string]any{"displayId": id}, &t)
		return t, ok
	}, func(t virtualCaptureTarget, img *image.NRGBA) int {
		return int(C.BridgeCopyLocalDisplayBGRA(C.int(t.DisplayID), C.uint64_t(t.Generation), C.int(t.Width), C.int(t.Height), unsafe.Pointer(&img.Pix[0])))
	}, true)
	if err != nil {
		return nil, 0, 0, status, err
	}
	return img.Pix, img.Rect.Dx(), img.Rect.Dy(), 0, nil
}

func DirectCapture(id int) (*image.NRGBA, int, bool, error) {
	return captureDirect(id, func(id int) (virtualCaptureTarget, bool) {
		var t virtualCaptureTarget
		ok := vdisplayRequest("capture-target", map[string]any{"displayId": id}, &t)
		return t, ok
	}, func(t virtualCaptureTarget, img *image.NRGBA) int {
		return int(C.BridgeCopyLocalDisplay(C.int(t.DisplayID), C.uint64_t(t.Generation), C.int(t.Width), C.int(t.Height), unsafe.Pointer(&img.Pix[0])))
	})
}
func Capture(display int) (*image.NRGBA, error) {
	return captureMode(display, false)
}

// CaptureSignal waits until the sink has consumed the requested media frame,
// without allocating a second pixel copy that its caller immediately discards.
func CaptureSignal(display int) error { _, err := captureMode(display, true); return err }
func captureMode(display int, signalOnly bool) (*image.NRGBA, error) {
	if display <= 0 {
		return nil, errors.New("invalid secondary display ID")
	}
	s := captures.beginMode(display, signalOnly)
	if s == nil {
		return nil, errors.New("capture already pending on display")
	}
	defer captures.finish(display, s)
	var reply struct {
		Epoch    uint64 `json:"_connectionEpoch"`
		Sequence uint64 `json:"sequence"`
	}
	if !vdisplayRequest("capture-now", map[string]any{"displayId": display}, &reply) || reply.Epoch == 0 || reply.Sequence == 0 {
		return nil, errors.New("host did not confirm capture")
	}
	timer := time.NewTimer(5 * time.Second)
	defer timer.Stop()
	return s.wait(reply.Epoch, reply.Sequence, timer.C)
}

//export goVirtualDisplayFrame
func goVirtualDisplayFrame(data unsafe.Pointer, w, h, stride, id C.int, epoch, sequence C.uint64_t, kind C.int) {
	if epoch == 0 {
		return
	}
	captures.Lock()
	if !captures.observe(uint64(epoch)) {
		captures.Unlock()
		return
	}
	if kind == 1 && id == -1 {
		captures.disconnected = true
		framebus.ClearVirtual()
	}
	if kind == 1 || kind == 2 {
		if id > 0 {
			framebus.Reset(int(id), uint64(sequence))
		}
		for display, s := range captures.pending {
			if int(id) == display || captures.disconnected {
				s.publish(uint64(epoch), uint64(sequence), nil, id == -1)
			}
		}
		captures.Unlock()
		return
	}
	s := captures.pending[int(id)]
	size, valid := frameExtent(int(w), int(h), int(stride))
	if kind != 0 || data == nil || sequence == 0 || !valid {
		captures.Unlock()
		return
	}
	src := unsafe.Slice((*byte)(data), size)
	work := framebus.Prepare(src, int(w), int(h), int(stride), int(id), uint64(sequence))
	captures.Unlock()
	if work != nil {
		work()
	}
	if s != nil {
		frame := &image.NRGBA{}
		if !s.signalOnly {
			frame = copyFrame(src, int(w), int(h), int(stride))
		}
		s.publish(uint64(epoch), uint64(sequence), frame, false)
	}
}
