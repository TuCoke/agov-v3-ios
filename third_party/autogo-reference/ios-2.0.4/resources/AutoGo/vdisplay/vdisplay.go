// Package vdisplay declares the iOS virtual display and native preview API.
package vdisplay

const (
	ActionDown   = 0
	ActionUp     = 1
	ActionMove   = 2
	ActionCancel = 3
)

// Vdisplay represents an iOS virtual display.
type Vdisplay struct{}

// VdisplayInfo describes a display owned by the current host connection.
type VdisplayInfo struct {
	DisplayId  int    `json:"displayId"`
	TopPackage string `json:"topPackage"`
}

// GetList returns the virtual displays owned by the current host connection.
func GetList() []VdisplayInfo {
	return nil
}

// Create creates a virtual display with the given pixel dimensions, or returns nil.
func Create(width, height int) *Vdisplay {
	return nil
}

// GetDisplayId returns the virtual display ID.
func (v *Vdisplay) GetDisplayId() int {
	return -1
}

// LaunchApp restarts the bundle on this display, waits for a live source context,
// and returns with its preview hidden. Use ShowPreviewWindow to show it explicitly.
func (v *Vdisplay) LaunchApp(packageName string) bool {
	return false
}

// SetTitle sets the native preview window title.
func (v *Vdisplay) SetTitle(title string) {}

// SetTouchCallback observes optional host touch events in source coordinates.
// Actions are ActionDown, ActionUp, ActionMove, and ActionCancel.
func (v *Vdisplay) SetTouchCallback(callback func(x, y, action, displayId int)) {}

// ShowPreviewWindow shows the native preview window.
func (v *Vdisplay) ShowPreviewWindow() {}

// HidePreviewWindow hides the preview without destroying the virtual display.
func (v *Vdisplay) HidePreviewWindow() {}

// SetPreviewWindowSize requests a percentage scale from the native preview host.
func (v *Vdisplay) SetPreviewWindowSize(percent int) {}

// SetPreviewWindowPos sets the native preview window position.
func (v *Vdisplay) SetPreviewWindowPos(x, y int) {}

// Destroy releases the virtual display and its preview window.
func (v *Vdisplay) Destroy() {}
