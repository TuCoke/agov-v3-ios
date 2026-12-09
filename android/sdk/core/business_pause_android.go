//go:build android

package core

import "gomaton.dev/sdk/internal/businesspause"

// WaitIfPaused parks a business caller at a checkpoint, never an OS thread/process.
// Call before acquiring SDK locks or starting an input gesture.
func WaitIfPaused() { businesspause.Wait() }

// Shell is a user/business checkpoint. Framework bootstrap and host monitoring
// deliberately use the private shellUnpaused helper so control remains live.
func Shell(cmd string) string {
	WaitIfPaused()
	return shellUnpaused(cmd)
}
