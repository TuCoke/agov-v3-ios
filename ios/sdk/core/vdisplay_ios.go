//go:build ios

package core

import (
	"gomaton.dev/sdk/internal/vdisplayhost"
	"sync"
)

// LockManager uses one stable mutex per display, matching the Android SDK.
type LockManager struct {
	locks sync.Map
}

func (m *LockManager) Lock(displayId int) {
	entry, _ := m.locks.LoadOrStore(displayId, &sync.Mutex{})
	entry.(*sync.Mutex).Lock()
}

func (m *LockManager) Unlock(displayId int) {
	entry, _ := m.locks.Load(displayId)
	entry.(*sync.Mutex).Unlock()
}

var Mutex = &LockManager{}

type VdisplayInfo = vdisplayhost.VdisplayInfo

func LogE(label, message string) { vdisplayhost.LogE(label, message) }

func VdisplayPrepare() { vdisplayhost.VdisplayPrepare() }

func VdisplayCreate(width, height int) int { return vdisplayhost.VdisplayCreate(width, height) }

func VdisplayGetList() []VdisplayInfo { return vdisplayhost.VdisplayGetList() }

func VdisplayDestroy(displayId int) { vdisplayhost.VdisplayDestroy(displayId) }

func VdisplayPreview(displayId, command, a, b int, text string) bool {
	return vdisplayhost.VdisplayPreview(displayId, command, a, b, text)
}

func VdisplayPreviewSetCallback(callback func(displayId, action, x, y int)) {
	vdisplayhost.VdisplayPreviewSetCallback(callback)
}
