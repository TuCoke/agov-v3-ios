package vdisplayhost

import (
	"context"
	"fmt"
	"time"
)

// Internal launch acknowledgement. A request accepted by FrontBoard is not
// sufficient evidence that the target application supplied a render context.
type launchSource struct {
	ContextSource   string     `json:"contextSource"`
	BundleID        string     `json:"bundleId"`
	SceneID         string     `json:"sceneId"`
	ContextID       uint32     `json:"contextId"`
	PID             int        `json:"pid"`
	Pending         sourceFlag `json:"pending"`
	Error           string     `json:"error"`
	Generation      uint64     `json:"generation"`
	LaunchMode      string     `json:"launchMode"`
	LaunchPhase     string     `json:"launchPhase"`
	PreviousPID     int        `json:"previousPID"`
	TargetRestarted sourceFlag `json:"targetRestarted"`
}

// Require the same remote identity across two observations. A request receipt,
// a local placeholder or a context belonging to another generation is not ready.
func waitLaunchSource(ctx context.Context, bundle string, generation uint64, interval time.Duration, poll func() (launchSource, error)) error {
	timer := time.NewTimer(0)
	defer timer.Stop()
	var previous launchSource
	var previousReady bool
	timeoutError := func(err error) error {
		return fmt.Errorf("waiting for %s render context (mode=%s phase=%s pid=%d previousPID=%d context=%d restarted=%t): %w",
			bundle, previous.LaunchMode, previous.LaunchPhase, previous.PID, previous.PreviousPID, previous.ContextID, bool(previous.TargetRestarted), err)
	}
	for {
		if err := ctx.Err(); err != nil {
			return timeoutError(err)
		}
		select {
		case <-ctx.Done():
			return timeoutError(ctx.Err())
		case <-timer.C:
		}
		source, err := poll()
		if err != nil {
			return err
		}
		if source.ContextSource != "frontboard" || source.Generation != generation {
			return fmt.Errorf("launch source changed while waiting for %s", bundle)
		}
		ready, err := source.readiness(bundle)
		if err != nil {
			return err
		}
		if ready && previousReady && source.ContextID == previous.ContextID && source.PID == previous.PID && source.SceneID == previous.SceneID {
			return nil
		}
		previous = source
		previousReady = ready
		timer.Reset(interval)
	}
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
