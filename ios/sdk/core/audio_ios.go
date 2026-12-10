//go:build ios && cgo

package core

/*
#cgo CFLAGS: -fno-objc-arc
#cgo LDFLAGS: -framework AudioToolbox -framework AVFoundation -framework Foundation
#include "audio_ios.h"
*/
import "C"
import "unsafe"

//export goAudioStreamCallback
func goAudioStreamCallback(data unsafe.Pointer, length C.int, ptsUs C.longlong, isConfig C.int) {
	WriteAudioStream(data, int(length), int64(ptsUs), isConfig != 0)
}

// StartAudioEncoding starts iOS AAC audio capture and streams packets to the
// callback registered via AudioStreamSetCallback.
func StartAudioEncoding() {
	C.AGAudioStart()
}

// StopAudioEncoding stops iOS AAC audio capture and releases the AudioQueue.
func StopAudioEncoding() {
	C.AGAudioStop()
}
