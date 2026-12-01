package vdisplay

import (
	"image"

	"sync"

	"gomaton.dev/sdk/uiacc"
)

// Vdisplay is an owned secondary display tied to a bridge session.
type Vdisplay struct {
	preview         previewState
	id, handle      int
	generation      uint32
	unregisterFrame func()
	unregisterNodes func()
}

var ownedDisplays sync.Map

// Lookup returns the secondary display created by this script.
func Lookup(displayID int) *Vdisplay { var r0 *Vdisplay; return r0 }

func Create(width, height, dpi int) *Vdisplay { var r0 *Vdisplay; return r0 }

func CreateWithError(width, height, dpi int) (*Vdisplay, error) {
	var r0 *Vdisplay
	var r1 error
	return r0, r1
}

func (v *Vdisplay) GetDisplayId() int { var r0 int; return r0 }

func (v *Vdisplay) LaunchApp(target string) bool { var r0 bool; return r0 }

func (v *Vdisplay) LaunchAppWithError(target string) error { var r0 error; return r0 }

// Some launcher entries (including Douyin) do not match a default-only
// implicit start. Resolve the launcher as the current user and start it explicitly.

// Capture returns the latest frame, or an error before the first frame.
func (v *Vdisplay) Capture() (*image.NRGBA, error) { var r0 *image.NRGBA; var r1 error; return r0, r1 }

// Nodes queries only the windows of this display.
func (v *Vdisplay) Nodes() ([]uiacc.Node, error) { var r0 []uiacc.Node; var r1 error; return r0, r1 }

// Click uses pixel coordinates relative to this display.
func (v *Vdisplay) Click(x, y int) error { var r0 error; return r0 }

// Swipe performs a single-finger gesture in this display's pixel coordinates.
func (v *Vdisplay) Swipe(x1, y1, x2, y2, durationMillis int) error { var r0 error; return r0 }

func (v *Vdisplay) DestroyWithError() error { var r0 error; return r0 }

func (v *Vdisplay) Destroy() {}
