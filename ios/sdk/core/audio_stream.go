package core

import (
	"sync"
	"unsafe"
)

var (
	audioStreamMu       sync.RWMutex
	audioStreamCallback func(data []byte, pts int64, isConfig bool)
)

// AudioStreamSetCallback registers the callback that receives encoded AAC audio
// frames (and the initial AudioSpecificConfig packet when isConfig is true).
func AudioStreamSetCallback(callback func(data []byte, pts int64, isConfig bool)) {
	audioStreamMu.Lock()
	audioStreamCallback = callback
	audioStreamMu.Unlock()
}

// WriteAudioStream copies a native audio packet and dispatches it to the
// registered callback, matching the AutoGo 2.0.9 core audio stream contract.
func WriteAudioStream(data unsafe.Pointer, length int, pts int64, isConfig bool) {
	if data == nil || length <= 0 {
		return
	}
	audioStreamMu.RLock()
	cb := audioStreamCallback
	audioStreamMu.RUnlock()
	if cb == nil {
		return
	}
	buf := make([]byte, length)
	copy(buf, unsafe.Slice((*byte)(data), length))
	cb(buf, pts, isConfig)
}
