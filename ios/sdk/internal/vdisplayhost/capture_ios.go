package vdisplayhost

/*
#include "host.h"
*/
import "C"

import (
	"bytes"
	"errors"
	"image"
	"sync"
	"time"
	"unsafe"
)

// Captures on different displays may overlap. A request only accepts its exact
// sequence and epoch, including when the frame arrives before the JSON reply.
var captures = struct {
	sync.Mutex
	pending map[int]*snapshot
}{pending: make(map[int]*snapshot)}

func Capture(display int) (*image.NRGBA, error) {
	if display <= 0 {
		return nil, errors.New("invalid secondary display ID")
	}
	s := newSnapshot()
	captures.Lock()
	if captures.pending[display] != nil {
		captures.Unlock()
		return nil, errors.New("capture already pending on display")
	}
	captures.pending[display] = s
	captures.Unlock()
	defer func() { captures.Lock(); delete(captures.pending, display); captures.Unlock() }()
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
	defer captures.Unlock()
	if kind == 1 || kind == 2 {
		for display, s := range captures.pending {
			if int(id) == display || id == -1 {
				s.publish(uint64(epoch), uint64(sequence), nil, id == -1)
			}
		}
		return
	}
	s := captures.pending[int(id)]
	if s == nil || kind != 0 || data == nil || sequence == 0 || w <= 0 || h <= 0 || w > 8192 || h > 8192 || int64(w)*int64(h) > 33554432 || int(stride) != int(w)*4 {
		return
	}
	pix := bytes.Clone(unsafe.Slice((*byte)(data), int(stride)*int(h)))
	frame := &image.NRGBA{Pix: pix, Stride: int(stride), Rect: image.Rect(0, 0, int(w), int(h))}
	s.publish(uint64(epoch), uint64(sequence), frame, false)
}
