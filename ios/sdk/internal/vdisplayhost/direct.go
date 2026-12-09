package vdisplayhost

import (
	"errors"
	"fmt"
	"image"
)

type virtualCaptureTarget struct {
	DisplayID         int     `json:"displayId"`
	ContextID         uint32  `json:"contextId"`
	SceneID           string  `json:"sceneId"`
	BundleID          string  `json:"bundleId"`
	Generation        uint64  `json:"generation"`
	Width             int     `json:"width"`
	Height            int     `json:"height"`
	Scale             float64 `json:"scale"`
	ContextSource     string  `json:"contextSource"`
	HostFrameSequence uint64  `json:"hostFrameSequence"`
	ConnectionEpoch   uint64  `json:"_connectionEpoch"`
}

func captureDirect(id int, lookup func(int) (virtualCaptureTarget, bool), render func(virtualCaptureTarget, *image.NRGBA) int) (*image.NRGBA, int, bool, error) {
	return captureDirectFormat(id, lookup, render, false)
}

func captureDirectFormat(id int, lookup func(int) (virtualCaptureTarget, bool), render func(virtualCaptureTarget, *image.NRGBA) int, encoderBGRA bool) (*image.NRGBA, int, bool, error) {
	if id <= 0 || id > 1<<31-1 {
		return nil, -1, false, errors.New("invalid display ID")
	}
	t, ok := lookup(id)
	if !ok {
		return nil, -1, false, errors.New("source target unavailable")
	}
	has := t.ContextID != 0
	if t.DisplayID != id || !has || t.SceneID == "" || t.ConnectionEpoch == 0 || t.Width <= 0 || t.Height <= 0 || t.Width > 8192 || t.Height > 8192 || t.Width*t.Height > 33554432 {
		return nil, -2, has, errors.New("invalid source target")
	}
	localHost := encoderBGRA && t.Scale == 1 && t.Generation != 0 && t.ContextSource == "" && t.ContextID == uint32(id) && t.SceneID == fmt.Sprint(id)
	if t.Scale != 2 && t.Scale != 3 && !localHost {
		return nil, -1, true, fmt.Errorf("unsupported source scale %g", t.Scale)
	}
	img := image.NewNRGBA(image.Rect(0, 0, t.Width, t.Height))
	if status := render(t, img); status != 0 {
		return nil, status, true, fmt.Errorf("source capture status %d", status)
	}
	if after, ok := lookup(id); !ok || after != t {
		return nil, -5, true, errors.New("source changed during capture")
	}
	return img, 0, true, nil
}
