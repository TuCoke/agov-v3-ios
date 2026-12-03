package core

import (
	"context"
	"log"
	"sync"
	"unsafe"

	"gomaton.dev/sdk/video"
)

type encoding struct{ cancel context.CancelFunc }

var encoders = struct {
	sync.Mutex
	size, bitrate, fps int
	live               map[int]*encoding
}{size: 720, bitrate: 6000000, fps: 30, live: make(map[int]*encoding)}

func SetEncoderParams(size, bit, fps int) {
	encoders.Lock()
	defer encoders.Unlock()
	if size <= 0 || bit <= 0 || fps < 1 || fps > 120 {
		return
	}
	if size == encoders.size && bit == encoders.bitrate && fps == encoders.fps {
		return
	}
	for id, session := range encoders.live {
		session.cancel()
		delete(encoders.live, id)
	}
	encoders.size, encoders.bitrate, encoders.fps = size, bit, fps
}
func StartEncoding(displayId int) {
	w, h, _, _ := DeviceGetDisplayInfo(displayId)
	if w <= 0 || h <= 0 {
		log.Printf("encoder: display %d unavailable", displayId)
		return
	}
	encoders.Lock()
	if old := encoders.live[displayId]; old != nil {
		old.cancel()
	}
	longest := max(w, h)
	size := min(encoders.size, longest)
	config := video.Config{DisplayID: displayId, Width: max(2, (w*size/longest)&^1), Height: max(2, (h*size/longest)&^1), Bitrate: encoders.bitrate, FPS: encoders.fps}
	ctx, cancel := context.WithCancel(context.Background())
	session := &encoding{cancel: cancel}
	encoders.live[displayId] = session
	encoders.Unlock()
	defer cancel()
	err := video.CaptureH264(ctx, config, func(data []byte) error {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		deliverH264(displayId, data)
		return nil
	})
	encoders.Lock()
	if encoders.live[displayId] == session {
		delete(encoders.live, displayId)
	}
	encoders.Unlock()
	if err != nil && ctx.Err() == nil {
		log.Printf("encoder display %d: %v", displayId, err)
	}
}
func StopEncoding(displayId int) {
	encoders.Lock()
	defer encoders.Unlock()
	if session := encoders.live[displayId]; session != nil {
		session.cancel()
		delete(encoders.live, displayId)
	}
}
func WriteH264Stream(displayId int, data unsafe.Pointer, length int) {
	if data != nil && length > 0 && length <= 1<<30 {
		deliverH264(displayId, append([]byte(nil), unsafe.Slice((*byte)(data), length)...))
	}
}
