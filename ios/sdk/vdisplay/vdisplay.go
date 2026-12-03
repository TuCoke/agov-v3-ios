//go:build ios && cgo

// Package vdisplay manages iOS virtual displays and native host preview windows.
package vdisplay

import (
	"os"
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
	// op serializes host commands; never acquired by the bridge event callback.
	op            sync.Mutex
	mu            sync.Mutex
	displayId     int
	destroyed     bool
	touchCallback func(x, y, action, displayId int)
	pending       []previewEvent
	dispatching   bool
}

var mu sync.Mutex
var vdisplayMap = make(map[int]*Vdisplay)

func init() {
	vdisplayhost.VdisplayPreviewSetCallback(receivePreviewEvent)
	if os.Getuid() == 0 {
		vdisplayhost.VdisplayPrepare()
	}
}

type VdisplayInfo = vdisplayhost.VdisplayInfo

func GetList() []VdisplayInfo { return vdisplayhost.VdisplayGetList() }

// Create creates the virtual screen only. No ImGui/rendering window is initialized.
func Create(width, height int) *Vdisplay {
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
	if !vdisplayhost.VdisplayPreview(v.displayId, command, a, b, text) {
		vdisplayhost.LogE("AutoGoNativePreview", "Preview command failed, display="+strconv.Itoa(v.displayId))
	}
}

// LaunchApp restarts the target bundle on this display, waits for its live source
// context, and returns with the preview hidden. Call ShowPreviewWindow explicitly
// to show it. Failure or timeout returns false; no caller sleep is required.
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

// SetTouchCallback observes optional host touch events asynchronously and in order.
// Remote-hosted interaction may not emit events. It may call this object's methods.
// Consecutive queued moves may be coalesced; a stalled callback exceeding the bounded
// queue receives ActionCancel to resync.
func (v *Vdisplay) SetTouchCallback(callback func(x, y, action, displayId int)) {
	v.mu.Lock()
	defer v.mu.Unlock()
	if !v.destroyed {
		v.touchCallback = callback
	}
}

// ShowPreviewWindow asks the native host to show this display's preview.
func (v *Vdisplay) ShowPreviewWindow() { v.command(previewShow, 0, 0, "") }

// HidePreviewWindow hides the preview without destroying the virtual display.
func (v *Vdisplay) HidePreviewWindow() { v.command(previewHide, 0, 0, "") }

// SetPreviewWindowSize requests a percentage scale from the native preview host.
func (v *Vdisplay) SetPreviewWindowSize(percent int) {
	v.command(previewSize, percent, 0, "")
}
func (v *Vdisplay) SetPreviewWindowPos(x, y int) { v.command(previewPosition, x, y, "") }

// Destroy disposes the display and its preview, and stops local callback delivery.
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
