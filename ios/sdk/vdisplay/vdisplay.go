//go:build ios && cgo

// Package vdisplay manages virtual displays and Java-native preview windows.
package vdisplay

import (
	"strconv"
	"sync"

	"gomaton.dev/sdk/internal/vdisplayhost"
)

const (
	ActionDown   = 0
	ActionUp     = 1
	ActionMove   = 2
	ActionCancel = 3 // Gesture cancelled, e.g. preview hidden during a press.
)

const (
	previewShow     = 1
	previewHide     = 2
	previewTitle    = 3
	previewSize     = 4
	previewPosition = 5
)

type previewEvent struct{ x, y, action int }

type Vdisplay struct {
	// op serializes Java commands; never acquired by the JNI event callback.
	op            sync.Mutex
	mu            sync.Mutex
	displayId     int
	destroyed     bool
	touchCallback func(x, y, action, displayId int)
	pending       []previewEvent
	dispatching   bool

	// Protected by op. Replay presets until the first successful explicit Show;
	// afterwards native dragging/resizing remains authoritative.
	previewShown       bool
	previewPercent     int
	previewSizePending bool
	previewX, previewY int
	previewPosPending  bool
}

var mu sync.Mutex
var vdisplayMap = make(map[int]*Vdisplay)

func init() {
	vdisplayhost.VdisplayPreviewSetCallback(receivePreviewEvent)
	vdisplayhost.VdisplayPrepare()
}

type VdisplayInfo = vdisplayhost.VdisplayInfo

func GetList() []VdisplayInfo { return vdisplayhost.VdisplayGetList() }

// Create creates the virtual screen only. No ImGui/rendering window is initialized.
func Create(width, height, dpi int) *Vdisplay {
	id := vdisplayhost.VdisplayCreate(width, height)
	if id < 1 {
		return nil
	}
	v := &Vdisplay{displayId: id}
	mu.Lock()
	vdisplayMap[id] = v
	mu.Unlock()
	return v
}

func (v *Vdisplay) GetDisplayId() int { return v.displayId }
func (v *Vdisplay) alive() bool       { v.mu.Lock(); defer v.mu.Unlock(); return !v.destroyed }

func (v *Vdisplay) command(command, a, b int, text string) {
	v.op.Lock()
	defer v.op.Unlock()
	if !v.alive() {
		return
	}
	v.commandLocked(command, a, b, text)
}

// commandLocked requires op and a live display.
func (v *Vdisplay) commandLocked(command, a, b int, text string) bool {
	if !vdisplayhost.VdisplayPreview(v.displayId, command, a, b, text) {
		vdisplayhost.LogE("AutoGoNativePreview", "Preview command failed, display="+strconv.Itoa(v.displayId))
		return false
	}
	return true
}

// LaunchApp reuses a compatible live Android Task when the device supports handoff.
// An ordinary main-screen instance may be cold-started once to establish the requested layout.
// No caller-side marker or extra initialization is required.
func (v *Vdisplay) LaunchApp(packageName string) bool {
	v.op.Lock()
	defer v.op.Unlock()
	if !v.alive() {
		return false
	}
	if !vdisplayhost.AppLaunch(packageName, v.displayId) {
		return false
	}
	vdisplayhost.VdisplayPreview(v.displayId, previewTitle, 0, 0, packageName)
	return true
}
func (v *Vdisplay) SetTitle(title string) { v.command(previewTitle, 0, 0, title) }

// SetTouchCallback observes injected preview touch events asynchronously and in order.
// It may call this object's methods. Consecutive queued moves may be coalesced;
// a stalled callback exceeding the bounded queue receives ActionCancel to resync.
func (v *Vdisplay) SetTouchCallback(callback func(x, y, action, displayId int)) {
	v.mu.Lock()
	defer v.mu.Unlock()
	if !v.destroyed {
		v.touchCallback = callback
	}
}

// ShowPreviewWindow shows the preview without changing the direction selected in its title bar.
// The rotation button is offered only when the display was created with width > height.
// The last configured normal/minimized state is preserved across Hide/Show.
func (v *Vdisplay) ShowPreviewWindow() {
	v.op.Lock()
	defer v.op.Unlock()
	if !v.alive() {
		return
	}
	// Apply presets before explicit SHOW, rather than resizing/moving after it.
	// Keep both presets on failure: native setup may need to be retried.
	if v.previewSizePending && !v.commandLocked(previewSize, v.previewPercent, 0, "") {
		return
	}
	if v.previewPosPending && !v.commandLocked(previewPosition, v.previewX, v.previewY, "") {
		return
	}
	if v.commandLocked(previewShow, 0, 0, "") {
		v.previewShown = true
		v.previewSizePending = false
		v.previewPosPending = false
	}
}

// HidePreviewWindow hides only the preview. Capture and the source display keep running.
func (v *Vdisplay) HidePreviewWindow() { v.command(previewHide, 0, 0, "") }

// SetPreviewWindowSize scales the source picture by percent (10..99, default 50).
// For a 1080x1920 source, 50 gives a 540x960 picture; native chrome is added separately.
// Below 10 minimizes without stopping capture. 100 or above maximizes to the device
// full physical display, preserving aspect ratio, with no border and black letterboxing
// covering the status and navigation bar regions too. Only the restore button remains.
// A normal percentage restores a visible minimized preview, but does not show a hidden one.
// Small pictures keep their exact size even when the title bar needs more horizontal room.
// Before the first Show, the latest value is also saved and reapplied on Show.
func (v *Vdisplay) SetPreviewWindowSize(percent int) {
	v.op.Lock()
	defer v.op.Unlock()
	if !v.alive() {
		return
	}
	v.previewPercent = percent
	// Keep the existing immediate update (iOS can show a panel during LaunchApp).
	v.previewSizePending = !v.commandLocked(previewSize, percent, 0, "") || !v.previewShown
}

// SetPreviewWindowPos saves the latest position before the first Show as well.
func (v *Vdisplay) SetPreviewWindowPos(x, y int) {
	v.op.Lock()
	defer v.op.Unlock()
	if !v.alive() {
		return
	}
	v.previewX, v.previewY = x, y
	v.previewPosPending = !v.commandLocked(previewPosition, x, y, "") || !v.previewShown
}

// Destroy disposes the display. On supported devices, Task migration completes before
// virtual input metadata is closed. App/system-initiated restarts cannot be prevented.
func (v *Vdisplay) Destroy() {
	v.op.Lock()
	defer v.op.Unlock()
	v.mu.Lock()
	if v.destroyed {
		v.mu.Unlock()
		return
	}
	v.destroyed = true
	v.pending = nil
	v.touchCallback = nil
	v.mu.Unlock()
	mu.Lock()
	delete(vdisplayMap, v.displayId)
	mu.Unlock()
	// Java destroys the preview before disposing capture and the source virtual display.
	vdisplayhost.VdisplayDestroy(v.displayId)
}

func receivePreviewEvent(displayId, action, x, y int) {
	mu.Lock()
	v := vdisplayMap[displayId]
	mu.Unlock()
	if v == nil {
		return
	}
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.destroyed || v.touchCallback == nil {
		return
	}
	event := previewEvent{x: x, y: y, action: action}
	n := len(v.pending)
	if action == ActionMove && n > 0 && v.pending[n-1].action == ActionMove {
		v.pending[n-1] = event
	} else if n >= 1024 {
		v.pending = []previewEvent{{x: x, y: y, action: ActionCancel}}
	} else {
		v.pending = append(v.pending, event)
	}
	if !v.dispatching {
		v.dispatching = true
		go v.dispatch()
	}
}

func (v *Vdisplay) dispatch() {
	for {
		v.mu.Lock()
		if v.destroyed || len(v.pending) == 0 {
			v.pending = nil
			v.dispatching = false
			v.mu.Unlock()
			return
		}
		event := v.pending[0]
		v.pending = v.pending[1:]
		callback := v.touchCallback
		v.mu.Unlock()
		if callback != nil {
			callback(event.x, event.y, event.action, v.displayId)
		}
	}
}
