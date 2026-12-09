//go:build ios

package core

import "gomaton.dev/sdk/internal/businesspause"

// WaitIfPaused parks a business caller at a cooperative checkpoint.
func WaitIfPaused() { businesspause.Wait() }

// SetPaused updates the cooperative pause state.
func SetPaused(paused bool) { businesspause.SetPaused(paused) }

// PauseSnapshot returns the current pause flag and monotonic epoch.
func PauseSnapshot() (bool, uint64) { return businesspause.Snapshot() }
