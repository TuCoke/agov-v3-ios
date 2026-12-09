//go:build android

package core

import (
	"github.com/Dasongzi1366/AutoGo/internal/businesspause"
	"sync"
)

var touchMu sync.Mutex
var heldFingers = make(map[int]map[int]bool)

// A display's active contacts form a gesture: a second finger may join an
// already-started gesture while paused. The next gesture waits after all Ups.
// Manual gesture code must use time.Sleep, not business-checkpoint utils.Sleep.
func MotionTouchDownWithPause(x, y, fingerID, displayID int) {
	for {
		touchMu.Lock()
		paused, _ := businesspause.Snapshot()
		fingers := heldFingers[displayID]
		if len(fingers) > 0 || !paused {
			if fingers == nil {
				fingers = make(map[int]bool)
				heldFingers[displayID] = fingers
			}
			fingers[fingerID] = true
			MotionTouchDown(x, y, fingerID, displayID)
			touchMu.Unlock()
			return
		}
		touchMu.Unlock()
		WaitIfPaused()
	}
}

func MotionTouchUpWithPause(x, y, fingerID, displayID int) {
	touchMu.Lock()
	defer touchMu.Unlock()
	// Never gate release: an already-started gesture must be able to finish.
	MotionTouchUp(x, y, fingerID, displayID)
	if fingers := heldFingers[displayID]; fingers != nil {
		delete(fingers, fingerID)
		if len(fingers) == 0 {
			delete(heldFingers, displayID)
		}
	}
}

func MotionBack(displayId int) { MotionKeyAction(4, displayId) }
func MotionRecents()           { MotionKeyAction(187, 0) }
func MotionNotifications()     { MotionKeyAction(83, 0) }
func MotionCamera()            { MotionKeyAction(27, 0) }
func MotionPowerDialog()       { Shell("input keyevent --longpress KEYCODE_POWER") }
func MotionQuickSettings()     { Shell("cmd statusbar expand-settings") }
