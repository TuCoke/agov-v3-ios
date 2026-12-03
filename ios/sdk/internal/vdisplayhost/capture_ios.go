package vdisplayhost

/*
#include "host.h"
*/
import "C"

import (
	"errors"
	"gomaton.dev/sdk/internal/framebus"
	"image"
	"time"
	"unsafe"
)

// Captures on different displays may overlap. A request only accepts its exact
// sequence and epoch, including when the frame arrives before the JSON reply.
var captures = captureRegistry{pending: make(map[int]*snapshot)}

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
	if display <= 0 {
		return nil, errors.New("invalid secondary display ID")
	}
	s := captures.begin(display)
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
		frame := copyFrame(src, int(w), int(h), int(stride))
		s.publish(uint64(epoch), uint64(sequence), frame, false)
	}
}
