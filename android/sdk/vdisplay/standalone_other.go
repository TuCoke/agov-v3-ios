//go:build android && (!android || !arm64)

package vdisplay

import "errors"

type standalonePreview struct{}

func (v *Vdisplay) openStandalone() (*standalonePreview, error) {
	return nil, errors.New("standalone preview requires Android ARM64")
}
func (*standalonePreview) close() {}

func (v *Vdisplay) authorizedTap(x, y int, denied error) error { return denied }
