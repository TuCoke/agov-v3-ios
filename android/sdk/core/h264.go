//go:build android

package core

import "sync"

var subscribers struct {
	sync.RWMutex
	callback func(int, []byte)
}

func H264StreamSetCallback(callback func(displayId int, data []byte)) {
	subscribers.Lock()
	subscribers.callback = callback
	subscribers.Unlock()
}

// deliverH264 is invoked by the JNI bridge with independently owned bytes.
func deliverH264(displayID int, data []byte) {
	subscribers.RLock()
	callback := subscribers.callback
	subscribers.RUnlock()
	if callback != nil {
		callback(displayID, data)
	}
}

