package vdisplayhost

import "fmt"

// Internal launch acknowledgement. A request accepted by FrontBoard is not
// sufficient evidence that the target application supplied a render context.
type launchSource struct {
	ContextSource string     `json:"contextSource"`
	BundleID      string     `json:"bundleId"`
	SceneID       string     `json:"sceneId"`
	ContextID     uint32     `json:"contextId"`
	PID           int        `json:"pid"`
	Pending       sourceFlag `json:"pending"`
	Error         string     `json:"error"`
}

func (s launchSource) readiness(bundle string) (bool, error) {
	if s.Error != "" {
		return false, fmt.Errorf("scene connection failed: %s", s.Error)
	}
	if s.ContextSource != "frontboard" {
		return true, nil // The local UIKit host has no external render context.
	}
	if s.BundleID != bundle {
		return false, fmt.Errorf("scene belongs to %q, expected %q", s.BundleID, bundle)
	}
	return !bool(s.Pending) && s.ContextID != 0 && s.PID > 1 && s.SceneID != "", nil
}
