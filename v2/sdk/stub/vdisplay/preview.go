package vdisplay

import (
	"sync"

	"gomaton.dev/sdk/apkctl"
)

type previewState struct {
	positionSet   bool
	native        *standalonePreview
	mu            sync.Mutex
	session       *apkctl.Session
	config        apkctl.PreviewConfig
	stop          chan struct{}
	rotated       bool
	width, height int
	destroyed     bool
	pointerDown   bool
	touch         func(x, y, action, displayId int)
}

// AttachPreviewSession binds the display preview to a foreground APK host.
func (v *Vdisplay) AttachPreviewSession(session *apkctl.Session) error { var r0 error; return r0 }

func (v *Vdisplay) SetTitle(title string) {}

func (v *Vdisplay) SetPreviewWindowSize(w, h int) {}

func (v *Vdisplay) SetPreviewWindowPos(x, y int) {}

func (v *Vdisplay) SetTouchCallback(cb func(x, y, action, displayId int)) {}

func (v *Vdisplay) ShowPreviewWindow(rotated bool) {}

func (v *Vdisplay) HidePreviewWindow() {}

// cancelPreviewTouch is called under the preview lock.

// HandlePreviewEvent dispatches events from the application's Session.Next loop.
// A custom callback receives display coordinates and controls its own injection.
func (v *Vdisplay) HandlePreviewEvent(event apkctl.Event) bool { var r0 bool; return r0 }
