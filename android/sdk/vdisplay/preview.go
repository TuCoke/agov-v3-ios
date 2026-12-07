//go:build android

package vdisplay

import (
	"errors"
	"fmt"
	"image"
	"log"
	"strconv"
	"strings"
	"sync"
	"time"

	"gomaton.dev/sdk/apkctl"
	"gomaton.dev/sdk/internal/inputdevice"
)

type previewState struct {
	percent       int
	sizeRevision  uint64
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
func (v *Vdisplay) AttachPreviewSession(session *apkctl.Session) error {
	if v == nil || session == nil {
		return errors.New("vdisplay: preview requires an APK session")
	}
	p := &v.preview
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.destroyed || p.stop != nil || p.native != nil {
		return errors.New("vdisplay: preview is active or display was destroyed")
	}
	p.session = session
	return nil
}
func (v *Vdisplay) previewID() string { return "vdisplay-" + strconv.Itoa(v.id) }
func (v *Vdisplay) SetTitle(title string) {
	v.configurePreview(func(c *apkctl.PreviewConfig) { c.Title = title })
}

// SetPreviewWindowSize sets a percentage of the source resolution. Values below
// 10 minimize the preview; values of 100 or above maximize it.
func (v *Vdisplay) SetPreviewWindowSize(percent int) {
	if v == nil {
		return
	}
	p := &v.preview
	p.mu.Lock()
	defer p.mu.Unlock()
	p.percent = max(0, min(percent, 100))
	p.sizeRevision++
	if p.percent >= 10 {
		p.config.Width = max(1, v.sourceWidth*p.percent/100)
		p.config.Height = max(1, v.sourceHeight*p.percent/100)
	}
	if p.stop != nil {
		_ = p.session.ConfigurePreview(v.previewID(), p.config)
	}
}
func (v *Vdisplay) SetPreviewWindowPos(x, y int) {
	if x < 0 || y < 0 || x > 4096 || y > 4096 {
		return
	}
	v.configurePreview(func(c *apkctl.PreviewConfig) { c.X = x; c.Y = y; v.preview.positionSet = true })
}
func (v *Vdisplay) configurePreview(update func(*apkctl.PreviewConfig)) {
	if v == nil {
		return
	}
	p := &v.preview
	p.mu.Lock()
	defer p.mu.Unlock()
	update(&p.config)
	if p.stop != nil {
		_ = p.session.ConfigurePreview(v.previewID(), p.config)
	}
}
func (v *Vdisplay) SetTouchCallback(cb func(x, y, action, displayId int)) {
	if v != nil {
		v.preview.mu.Lock()
		v.cancelPreviewTouch()
		v.preview.touch = cb
		v.preview.mu.Unlock()
	}
}
func (v *Vdisplay) ShowPreviewWindow() {
	if err := v.showPreviewWindow(false); err != nil {
		log.Printf("vdisplay: preview on primary display for display %d: %v", v.GetDisplayId(), err)
	}
}
func (v *Vdisplay) showPreviewWindow(rotated bool) error {
	if v == nil {
		return errors.New("vdisplay: invalid display")
	}
	p := &v.preview
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.destroyed {
		return errors.New("vdisplay: display destroyed")
	}
	if p.session == nil {
		if p.native != nil {
			p.rotated = rotated
			return nil
		}
		p.rotated = rotated
		n, err := v.openStandalone()
		if err == nil {
			p.native = n
		}
		return err
	}
	if p.stop != nil {
		if p.rotated != rotated {
			v.cancelPreviewTouch()
			p.width, p.height = 0, 0
		}
		p.rotated = rotated
		return nil
	}
	config := p.config
	config.Visible = true
	if config.Title == "" {
		config.Title = fmt.Sprintf("Display %d", v.id)
	}
	if err := p.session.ConfigurePreview(v.previewID(), config); err != nil {
		return err
	}
	p.config = config
	p.stop = make(chan struct{})
	p.rotated = rotated
	go v.previewLoop(p.stop)
	return nil
}
func (v *Vdisplay) HidePreviewWindow() { v.hidePreview(false) }
func (v *Vdisplay) hidePreview(destroy bool) {
	if v == nil {
		return
	}
	p := &v.preview
	p.mu.Lock()
	defer p.mu.Unlock()
	p.destroyed = p.destroyed || destroy
	if p.native != nil {
		p.native.close()
		p.native = nil
	}
	if p.stop == nil {
		return
	}
	v.cancelPreviewTouch()
	close(p.stop)
	p.stop = nil
	p.width, p.height = 0, 0
	p.config.Visible = false
	_ = p.session.ConfigurePreview(v.previewID(), p.config)
}
func (v *Vdisplay) previewLoop(stop <-chan struct{}) {
	timer := time.NewTicker(200 * time.Millisecond)
	defer timer.Stop()
	for {
		select {
		case <-stop:
			return
		case <-timer.C:
		}
		img, err := v.Capture()
		if err != nil {
			continue
		}
		p := &v.preview
		p.mu.Lock()
		if p.stop != stop {
			p.mu.Unlock()
			return
		}
		w, h := img.Bounds().Dx(), img.Bounds().Dy()
		if p.rotated {
			img = rotatePreview(img)
		}
		err = p.session.DisplayPreviewFrame(v.previewID(), img)
		if err == nil {
			p.width, p.height = w, h
		}
		if err != nil {
			v.cancelPreviewTouch()
			close(p.stop)
			p.stop = nil
			p.config.Visible = false
			p.width, p.height = 0, 0
		}
		p.mu.Unlock()
		if err != nil {
			return
		}
	}
}
func rotatePreview(src *image.NRGBA) *image.NRGBA {
	b := src.Bounds()
	dst := image.NewNRGBA(image.Rect(0, 0, b.Dy(), b.Dx()))
	for y := 0; y < b.Dy(); y++ {
		for x := 0; x < b.Dx(); x++ {
			dst.SetNRGBA(b.Dy()-1-y, x, src.NRGBAAt(x+b.Min.X, y+b.Min.Y))
		}
	}
	return dst
}

// cancelPreviewTouch is called under the preview lock.
func (v *Vdisplay) cancelPreviewTouch() {
	if v.preview.pointerDown {
		v.previewInput(ActionCancel, 0, 0)
		v.preview.pointerDown = false
	}
}

func (v *Vdisplay) previewInput(action, x, y int) error {
	phase := []string{"d", "u", "m", "u"}[action]
	if handled, ok := inputdevice.Touch(v.id, phase, x, y, 0); handled {
		if !ok && action != ActionCancel {
			return fmt.Errorf("vdisplay: native preview touch failed")
		}
		return nil
	}
	if action == ActionCancel {
		phase = "c"
	}
	_, err := v.exec("touch", fmt.Sprintf(" %s %d %d", phase, x, y))
	inputdevice.FallbackResult(v.id, phase, 0, err == nil)
	return err
}

// HandlePreviewEvent dispatches events from the application's Session.Next loop.
// A custom callback receives display coordinates and controls its own injection.
func (v *Vdisplay) HandlePreviewEvent(event apkctl.Event) bool {
	if v == nil || event.Kind != "vdisplay.pointer" || event.ContextID != v.previewID() {
		return false
	}
	fields := strings.Split(event.Message, ",")
	if len(fields) != 3 {
		return false
	}
	action := map[string]int{"down": ActionDown, "up": ActionUp, "move": ActionMove, "cancel": 3}
	a, ok := action[fields[0]]
	x, ex := strconv.Atoi(fields[1])
	y, ey := strconv.Atoi(fields[2])
	if !ok || ex != nil || ey != nil {
		return false
	}
	p := &v.preview
	p.mu.Lock()
	w, h := p.width, p.height
	if p.stop == nil || w < 1 || h < 1 {
		p.mu.Unlock()
		return false
	}
	if p.rotated {
		x, y = y, h-1-x
	}
	if a == 3 {
		x, y = -1, -1
	} else if x < 0 || y < 0 || x >= w || y >= h {
		p.mu.Unlock()
		return false
	}
	if cb := p.touch; cb != nil {
		p.mu.Unlock()
		cb(x, y, a, v.id)
		return true
	}
	defer p.mu.Unlock()
	if a == 3 {
		v.cancelPreviewTouch()
		return true
	}
	if a == 0 {
		v.cancelPreviewTouch()
	} else if !p.pointerDown {
		return false
	}
	if err := v.previewInput(a, x, y); err != nil {
		if a != 0 {
			v.cancelPreviewTouch()
		}
		return false
	}
	p.pointerDown = a != 1
	return true
}
