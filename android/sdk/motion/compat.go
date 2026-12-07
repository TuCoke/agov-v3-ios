//go:build android

package motion

import (
	"fmt"
	"gomaton.dev/sdk/internal/displayid"

	"gomaton.dev/sdk/internal/bridge"
	"gomaton.dev/sdk/internal/dev"
	"gomaton.dev/sdk/internal/inputdevice"
	"gomaton.dev/sdk/vdisplay"
)

// Click taps the selected display. Check ClickWithError when the result matters.
func Click(x, y, fingerID int, displayIDs ...int) {
	displayId := displayid.First(displayIDs)
	_ = ClickWithError(x, y, fingerID, displayId)
}

// ClickWithError uses display 0 for the main screen and an owned display ID for a virtual screen.
func ClickWithError(x, y, fingerID, displayId int) error {
	if fingerID < 0 || fingerID > 9 || displayId < 0 || x < 0 || y < 0 {
		return fmt.Errorf("motion: invalid or unsupported click target")
	}
	if fingerID != 0 || inputdevice.Prepared(displayId) {
		return fingerGesture(x, y, x, y, 20, fingerID, displayId, false)
	}
	if displayId > 0 {
		display := vdisplay.Lookup(displayId)
		if display == nil {
			return fmt.Errorf("motion: unknown display %d", displayId)
		}
		return display.Click(x, y)
	}
	reply, ok := bridge.Exec(fmt.Sprintf("t %d %d", x, y))
	if ok {
		return nil
	}
	if reply == bridge.UnknownReply {
		return fmt.Errorf("motion: click outcome unknown")
	}
	return dev.Run(fmt.Sprintf("input tap %d %d", x, y))
}

// LongClick holds a single finger on the selected display for duration milliseconds.
func LongClick(x, y, duration, fingerID int, displayIDs ...int) {
	displayId := displayid.First(displayIDs)
	if fingerID < 0 || fingerID > 9 || displayId < 0 || x < 0 || y < 0 {
		return
	}
	if duration <= 0 {
		duration = 600
	}
	if fingerID != 0 || inputdevice.Prepared(displayId) {
		_ = fingerGesture(x, y, x, y, duration, fingerID, displayId, false)
		return
	}
	if displayId == 0 {
		LongPress(x, y, duration)
		return
	}
	_ = swipe(x, y, x, y, duration, fingerID, displayId)
}

func swipe(x1, y1, x2, y2, duration, fingerID, displayId int) error {
	if fingerID < 0 || fingerID > 9 || displayId < 0 || x1 < 0 || y1 < 0 || x2 < 0 || y2 < 0 {
		return fmt.Errorf("motion: invalid or unsupported swipe target")
	}
	if duration <= 0 {
		duration = 300
	}
	if handled, ok := inputdevice.Swipe(displayId, x1, y1, x2, y2, duration, fingerID, false); handled {
		if !ok {
			return fmt.Errorf("motion: native swipe failed")
		}
		return nil
	}
	if fingerID != 0 {
		return fingerGesture(x1, y1, x2, y2, duration, fingerID, displayId, false)
	}
	if displayId > 0 {
		display := vdisplay.Lookup(displayId)
		if display == nil {
			return fmt.Errorf("motion: unknown display %d", displayId)
		}
		return display.Swipe(x1, y1, x2, y2, duration)
	}
	command := fmt.Sprintf("s %d %d %d %d %d", x1, y1, x2, y2, duration)
	if reply, ok := bridge.Exec(command); ok {
		return nil
	} else if reply == bridge.UnknownReply {
		return fmt.Errorf("motion: swipe outcome unknown")
	}
	return dev.Run(fmt.Sprintf("input swipe %d %d %d %d %d", x1, y1, x2, y2, duration))
}

// Swipe2 uses an eased cubic Bézier trajectory on the selected display.
func Swipe2(x1, y1, x2, y2, duration, fingerID int, displayIDs ...int) {
	displayId := displayid.First(displayIDs)
	if fingerID < 0 || fingerID > 9 || displayId < 0 || x1 < 0 || y1 < 0 || x2 < 0 || y2 < 0 {
		return
	}
	if duration <= 0 {
		duration = 300
	}
	if handled, _ := inputdevice.Swipe(displayId, x1, y1, x2, y2, duration, fingerID, true); handled {
		return
	}
	if fingerID != 0 {
		_ = fingerGesture(x1, y1, x2, y2, duration, fingerID, displayId, true)
		return
	}
	args := fmt.Sprintf(" %d %d %d %d %d", x1, y1, x2, y2, duration)
	if displayId == 0 {
		bridge.Exec("s2" + args)
		return
	}
	bridge.LookupDisplay(displayId).Command("swipe2", args)
}

// KeyAction presses and releases a key on the selected display.
func KeyAction(code int, displayIDs ...int) {
	displayId := displayid.First(displayIDs)
	keyAction("k", code, displayId)
}

func KeyActionDown(code int, displayIDs ...int) {
	displayId := displayid.First(displayIDs)
	keyAction("kd", code, displayId)
}
func KeyActionUp(code int, displayIDs ...int) {
	displayId := displayid.First(displayIDs)
	keyAction("ku", code, displayId)
}

func keyAction(phase string, code, displayId int) {
	if code <= 0 || displayId < 0 {
		return
	}
	if displayId == 0 {
		if phase == "k" {
			Key(code)
			return
		}
		bridge.Exec(fmt.Sprintf("%s %d", phase, code))
		return
	}
	bridge.LookupDisplay(displayId).Command("key", fmt.Sprintf(" %s %d", phase, code))
}
