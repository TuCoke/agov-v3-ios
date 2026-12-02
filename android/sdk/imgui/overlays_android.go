//go:build android

package imgui

import (
	"sort"
	"sync"
)

type overlayRegistry struct {
	sync.RWMutex
	callbacks map[int]func()
	ordered   []func()
}

func (r *overlayRegistry) set(id int, cb func()) {
	r.Lock()
	defer r.Unlock()
	if cb == nil {
		delete(r.callbacks, id)
	} else {
		if r.callbacks == nil {
			r.callbacks = make(map[int]func())
		}
		r.callbacks[id] = cb
	}
	ids := make([]int, 0, len(r.callbacks))
	for id := range r.callbacks {
		ids = append(ids, id)
	}
	sort.Ints(ids)
	ordered := make([]func(), 0, len(ids))
	for _, id := range ids {
		ordered = append(ordered, r.callbacks[id])
	}
	r.ordered = ordered
}
func (r *overlayRegistry) draw() {
	r.RLock()
	callbacks := r.ordered
	r.RUnlock()
	for _, cb := range callbacks {
		cb()
	}
}

var consoleOverlays overlayRegistry

func ConsoleRegister(id int, callback func()) { consoleOverlays.set(id, callback) }
func ConsoleUnregister(id int)                { consoleOverlays.set(id, nil) }

var hudOverlays overlayRegistry

func HudRegister(id int, callback func()) { hudOverlays.set(id, callback) }
func HudUnregister(id int)                { hudOverlays.set(id, nil) }

var vdisplayOverlays overlayRegistry

func VdisplayRegister(id int, callback func()) { vdisplayOverlays.set(id, callback) }
func VdisplayUnregister(id int)                { vdisplayOverlays.set(id, nil) }
