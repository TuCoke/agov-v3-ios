//go:build android

// Package inputdevice owns the native backend shared by motion and vdisplay.
// Devices are prepared before an App is launched, never during a gesture.
package inputdevice

// #cgo LDFLAGS: -lm
// #include "native.h"
import "C"

import (
	"encoding/base64"
	"fmt"
	"log"
	"os"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"unsafe"

	"gomaton.dev/sdk/internal/bridge"
	"gomaton.dev/sdk/internal/dev"
	"gomaton.dev/sdk/internal/frame"
)

type device struct {
	mu         sync.Mutex
	generation uint32
	prepared   bool
	retired    bool
	state      gestureState
}

var devices sync.Map
var generations sync.Map // Also read by C callbacks; independent of device.mu.
var portGenerations sync.Map
var preparingGeneration atomic.Uint32
var lifecycle sync.Mutex
var enabled = sync.OnceValue(func() bool {
	if runtime.GOARCH != "arm64" {
		return false
	}
	text, err := dev.Shell("getprop ro.build.version.sdk")
	api, parseErr := strconv.Atoi(strings.TrimSpace(text))
	if err != nil || parseErr != nil || api < 29 {
		return false
	}
	if _, err = os.Stat("/dev/uinput"); err != nil {
		if _, err = os.Stat("/dev/misc/uinput"); err != nil {
			return false
		}
	}
	prop, err := dev.Shell("getprop ro.groupcontrol.version")
	return err == nil && strings.TrimSpace(prop) == ""
})
var mainDevice = sync.OnceValue(func() *device {
	d := &device{}
	if enabled() {
		w, h, _, _ := bridge.DisplayInfo(0)
		if w > 0 && h > 0 {
			d.prepared = C.touch_init(C.int(w), C.int(h)) == 0
		}
		if !d.prepared {
			log.Print("uinput: main display unavailable; using framework input")
		}
	}
	if os.Getenv("AGOV_INPUT_DIAG") == "1" {
		log.Printf("input backend: displayId=0 uinput=%t", d.prepared)
	}
	return d
})

// Prepare is called exactly once during secondary-display creation.
func Prepare(id int, generation uint32) {
	if id <= 0 || generation == 0 {
		return
	}
	lifecycle.Lock()
	defer lifecycle.Unlock()
	if _, exists := devices.Load(id); exists {
		return
	}
	d := &device{generation: generation}
	generations.Store(id, generation)
	if enabled() {
		preparingGeneration.Store(generation)
		code := C.touch_initialize(C.int(id))
		preparingGeneration.Store(0)
		d.prepared = code == 0
		if !d.prepared {
			log.Printf("uinput: display %d initialization returned %d (%v); using framework input", id, int(code), syscall.Errno(-int(code)))
		}
	}
	if os.Getenv("AGOV_INPUT_DIAG") == "1" {
		log.Printf("input backend: displayId=%d generation=%d uinput=%t", id, generation, d.prepared)
	}
	devices.Store(id, d)
}
func get(id int) *device {
	if id == 0 {
		return mainDevice()
	}
	d, _ := devices.Load(id)
	if d == nil {
		return nil
	}
	return d.(*device)
}
func Prepared(id int) bool { d := get(id); return d != nil && d.prepared }

// Release runs after Android has moved the App tasks off the display.
func Release(id int) {
	lifecycle.Lock()
	defer lifecycle.Unlock()
	if entry, ok := devices.Load(id); ok {
		d := entry.(*device)
		d.mu.Lock()
		defer d.mu.Unlock()
		d.retired = true
		if d.prepared {
			C.touch_release_virtual(C.int(id))
		}
		devices.Delete(id)
		generations.Delete(id)
	}
}
func ready(id int, d *device) bool {
	if !d.prepared {
		return false
	}
	if id == 0 {
		return true
	}
	// Never reconnect an old display handle to a new bridge session.
	_, _, ok := bridge.ExecAt("ping", d.generation)
	return ok && C.touch_virtual_ready(C.int(id)) != 0
}

// Touch returns handled=true once a native gesture has been selected, even on
// failure. Callers must not replay a failed or uncertain native event in Java.
func Touch(id int, action string, x, y, finger int) (handled, ok bool) {
	defer frame.Invalidate(id)
	if id < 0 || finger < 0 || finger > 9 {
		return true, false
	}
	d := get(id)
	if d == nil {
		return false, false
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.retired {
		return true, false
	}
	native, accepted := d.state.selectEvent(action, finger, func() bool { return ready(id, d) })
	if !accepted {
		return native, false
	}
	if !native {
		return false, false
	}
	if d.state.failed {
		return true, false
	}
	rc := C.int(-1)
	switch action {
	case "d":
		if d.state.contacts == 1 {
			_, _, _, d.state.rotation = bridge.DisplayInfo(id)
		}
		rc = C.touch_down_on(C.int(x), C.int(y), C.int(finger), C.int(d.state.rotation), C.int(id))
	case "m":
		rc = C.touch_move_on(C.int(x), C.int(y), C.int(finger), C.int(d.state.rotation), C.int(id))
	case "u":
		rc = C.touch_up_on(C.int(finger), C.int(id))
	}
	if rc != 0 {
		// Release all contacts on this backend. Keep the failed gesture pinned until
		// its callers lift every pointer, so a MOVE cannot escape to another screen.
		for f := 0; f < 10; f++ {
			if d.state.active[f] {
				C.touch_up_on(C.int(f), C.int(id))
			}
		}
		d.state.failed = true
		if action == "d" {
			d.state.active[finger] = false
			d.state.contacts--
		}
	}
	return true, rc == 0
}

func Swipe(id, x, y, endX, endY, ms, finger int, eased bool) (handled, ok bool) {
	defer frame.Invalidate(id)
	if id < 0 || x < 0 || y < 0 || endX < 0 || endY < 0 || ms <= 0 || ms > 60000 || finger < 0 || finger > 9 {
		return true, false
	}
	d := get(id)
	if d == nil {
		return false, false
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.retired {
		return true, false
	}
	if d.state.contacts != 0 {
		// Composite gestures must not change an existing multi-touch backend.
		return true, false
	}
	if !ready(id, d) {
		return false, false
	}
	_, _, _, rotation := bridge.DisplayInfo(id)
	if eased {
		return true, C.touch_swipe_bezier_on(C.int(x), C.int(y), C.int(endX), C.int(endY), C.int(ms), C.int(finger), C.int(rotation), C.int(id)) == 0
	}
	return true, C.touch_swipe_on(C.int(x), C.int(y), C.int(endX), C.int(endY), C.int(ms), C.int(finger), C.int(rotation), C.int(id)) == 0
}

// FallbackResult forgets a DOWN rejected by the Java backend. Otherwise the
// next gesture could remain pinned to the rejected gesture indefinitely.
func FallbackResult(id int, action string, finger int, ok bool) {
	if ok || action != "d" || finger < 0 || finger > 9 {
		return
	}
	d := get(id)
	if d == nil {
		return
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if !d.state.native && d.state.active[finger] {
		d.state.active[finger] = false
		d.state.contacts--
	}
}

func encode(s string) string { return base64.StdEncoding.EncodeToString([]byte(s)) }

//export goTouchDisplayQuery
func goTouchDisplayQuery(id C.int, info *C.int, uid *C.char, capacity C.int) C.int {
	gen, exists := generations.Load(int(id))
	if !exists {
		return 0
	}
	reply, _, ok := bridge.ExecAt(fmt.Sprintf("touch.info %d", int(id)), gen.(uint32))
	if !ok {
		return 0
	}
	raw, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(reply, "ok "))
	if err != nil {
		return 0
	}
	dims, name, found := strings.Cut(string(raw), "\n")
	values := strings.Split(dims, ",")
	if !found || len(values) != 3 || len(name) == 0 || len(name) >= int(capacity) {
		return 0
	}
	parsed := [3]int{}
	for i := range parsed {
		parsed[i], err = strconv.Atoi(values[i])
		if err != nil {
			return 0
		}
	}
	if parsed[0] <= 0 || parsed[1] <= 0 || parsed[2] < 0 || parsed[2] > 3 {
		return 0
	}
	out := unsafe.Slice(info, 3)
	for i, n := range parsed {
		out[i] = C.int(n)
	}
	target := unsafe.Slice((*byte)(unsafe.Pointer(uid)), int(capacity))
	copy(target, name)
	target[len(name)] = 0
	return 1
}

//export goTouchDisplayBind
func goTouchDisplayBind(port, uid *C.char, add C.int) C.int {
	name := C.GoString(port)
	var generation uint32
	if add != 0 {
		generation = preparingGeneration.Load()
		if generation == 0 {
			return 0
		}
		portGenerations.Store(name, generation)
	} else {
		value, exists := portGenerations.Load(name)
		if !exists {
			return 0
		}
		generation = value.(uint32)
	}
	_, _, ok := bridge.ExecAt(fmt.Sprintf("touch.bind %s %s %d", encode(name), encode(C.GoString(uid)), int(add)), generation)
	if add != 0 && !ok {
		// An uncertain reply may still have installed the association. Removal is
		// idempotent and fenced to the same bridge; never replay the attach.
		bridge.ExecAt(fmt.Sprintf("touch.bind %s %s 0", encode(name), encode(C.GoString(uid))), generation)
		portGenerations.Delete(name)
	}
	if add == 0 {
		portGenerations.Delete(name)
	}
	if ok {
		return 1
	}
	return 0
}

//export goTouchDeviceDisplay
func goTouchDeviceDisplay(port *C.char) C.int {
	name := C.GoString(port)
	gen, exists := portGenerations.Load(name)
	if !exists {
		return -1
	}
	reply, _, ok := bridge.ExecAt("touch.device "+encode(name), gen.(uint32))
	if !ok {
		return -1
	}
	id, err := strconv.Atoi(strings.TrimPrefix(reply, "ok "))
	if err != nil {
		return -1
	}
	return C.int(id)
}
