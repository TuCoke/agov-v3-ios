package main

import (
	"fmt"
	"gomaton.dev/sdk/device"
	"gomaton.dev/sdk/motion"
	"time"
)

func main() {
	fmt.Printf("[DEVICE-STATE-BEFORE] screenOn=%t unlocked=%t\n", device.IsScreenOn(), device.IsScreenUnlock())
	// One ordinary wake/unlock gesture on the user's authorized no-passcode phone.
	// This never supplies a passcode or retries an authentication barrier.
	if !device.IsScreenOn() {
		device.WakeUp()
		time.Sleep(700 * time.Millisecond)
	}
	if !device.IsScreenUnlock() {
		w, h, _, _ := device.GetDisplayInfo()
		motion.Swipe(w/2, h-30, w/2, h/3, 450, 0, 0)
		time.Sleep(time.Second)
	}
	fmt.Printf("[DEVICE-STATE-AFTER] screenOn=%t unlocked=%t\n", device.IsScreenOn(), device.IsScreenUnlock())
}
