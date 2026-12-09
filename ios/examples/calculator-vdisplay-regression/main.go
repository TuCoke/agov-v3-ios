package main

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image/png"
	"os"
	"time"

	"gomaton.dev/sdk/app"
	"gomaton.dev/sdk/device"
	"gomaton.dev/sdk/images"
	"gomaton.dev/sdk/motion"
	"gomaton.dev/sdk/system"
	"gomaton.dev/sdk/uiacc"
	"gomaton.dev/sdk/vdisplay"
)

// Explicitly enable only after authorizing a restart of Calculator.
const restartCalculator = false
const holdPreview = false

func main() {
	if err := run(); err != nil {
		fmt.Println("[FAIL]", err)
		os.Exit(1)
	}
	fmt.Println("[PASS] calculator virtual-display regression; displays released")
}
func run() error {
	device.WakeUp()
	device.KeepScreenOn()
	if !device.IsScreenUnlock() {
		return fmt.Errorf("unlock the device normally before this test")
	}
	const bundle = "com.apple.calculator"
	if system.GetPid("Calculator") > 0 {
		if !restartCalculator {
			return fmt.Errorf("Calculator is running; restartCalculator=false")
		}
		app.ForceStop(bundle)
		for deadline := time.Now().Add(5 * time.Second); system.GetPid("Calculator") > 0; {
			if time.Now().After(deadline) {
				return fmt.Errorf("old Calculator did not exit")
			}
			time.Sleep(100 * time.Millisecond)
		}
	}
	w, h, _, _ := device.GetDisplayInfo()
	if w <= 0 || h <= 0 {
		return fmt.Errorf("invalid primary geometry")
	}
	v := vdisplay.Create(w, h, 240)
	if v == nil {
		return fmt.Errorf("create display failed")
	}
	defer v.Destroy()
	defer v.HidePreviewWindow()
	id := v.GetDisplayId()
	if !v.LaunchApp(bundle) {
		return fmt.Errorf("Calculator render source unavailable")
	}
	pid := system.GetPid("Calculator")
	v.SetTitle(fmt.Sprintf("计算器 · display %d · %d×%d", id, w, h))
	v.SetPreviewWindowSize(60)
	v.SetPreviewWindowPos(w/5, 100)
	v.ShowPreviewWindow()
	time.Sleep(500 * time.Millisecond)
	// This right-side region lies outside the centered 60% preview and its shadow.
	// Keep away from SpringBoard's animated clock icon around mid-screen.
	before := images.CaptureScreen(w*9/10, h*3/4, w-8, h*3/4+40, 0)
	if before == nil {
		return fmt.Errorf("primary comparison region unavailable")
	}
	for round := 1; round <= 3; round++ {
		if err := exercise(id, round); err != nil {
			return err
		}
		v.SetPreviewWindowSize(100)
		time.Sleep(250 * time.Millisecond)
		v.SetPreviewWindowSize(60)
		v.SetPreviewWindowPos(w/5, 100)
		time.Sleep(250 * time.Millisecond)
		if !v.LaunchApp(bundle) || system.GetPid("Calculator") != pid {
			return fmt.Errorf("owned scene reuse changed process")
		}
		frame := images.CaptureScreen(0, 0, 0, 0, id)
		if frame == nil || frame.Bounds().Dx() != w || frame.Bounds().Dy() != h {
			return fmt.Errorf("source resolution changed on preview resize")
		}
		v.SetTitle(fmt.Sprintf("计算器 · display %d · %d×%d", id, w, h))
		fmt.Printf("[PASS] round=%d displayId=%d PID=%d; preview restored, source %d×%d\n", round, id, pid, w, h)
	}
	after := images.CaptureScreen(w*9/10, h*3/4, w-8, h*3/4+40, 0)
	if err := captureStress(id, w, h); err != nil {
		return err
	}
	if err := captureVideo(id, w, h); err != nil {
		return err
	}
	if err := shot("calculator-secondary", id); err != nil {
		return err
	}
	if err := shot("calculator-primary", 0); err != nil {
		return err
	}
	if after == nil || !bytes.Equal(before.Pix, after.Pix) {
		var b bytes.Buffer
		png.Encode(&b, before)
		fmt.Printf("[PNG primary-before] %s\n", base64.StdEncoding.EncodeToString(b.Bytes()))
		if after != nil {
			b.Reset()
			png.Encode(&b, after)
			fmt.Printf("[PNG primary-after] %s\n", base64.StdEncoding.EncodeToString(b.Bytes()))
		}
		return fmt.Errorf("primary comparison region changed")
	}
	fmt.Println("[PASS] primary comparison region unchanged")
	fmt.Println("[PASS] all Calculator assertions and screenshots complete")
	if holdPreview {
		fmt.Println("[HOLD] Calculator preview remains open; stop from IDE/CLI")
		for {
			time.Sleep(30 * time.Second)
		}
	}
	return nil
}
func exercise(id, round int) error {
	u := uiacc.New(id)
	if u == nil {
		return fmt.Errorf("round %d: no collector", round)
	}
	defer u.Release()
	clear := u.Text("全部清除").FindOnce()
	if clear == nil {
		clear = u.Text("清除").WaitFor(5000)
	}
	if clear == nil || !clear.Click() || !waitValue(u, "0") {
		return fmt.Errorf("round %d: native clear failed", round)
	}
	seven := u.Text("7").WaitFor(3000)
	if seven == nil || !seven.Click() || !waitValue(u, "7") {
		return fmt.Errorf("round %d: native press did not produce 7", round)
	}
	eight := u.Text("8").FindOnce()
	if eight == nil {
		return fmt.Errorf("digit 8 missing")
	}
	b := eight.GetBounds()
	motion.Click(b.CenterX, b.CenterY, 0, id)
	if !waitValue(u, "78") {
		return fmt.Errorf("round %d: displayId click did not produce 78", round)
	}
	result := u.Text("结果").FindOnce()
	if result == nil {
		return fmt.Errorf("result missing")
	}
	b = result.GetBounds()
	motion.Swipe(b.Right-30, b.CenterY, b.Left+30, b.CenterY, 500, 0, id)
	if !waitValue(u, "7") {
		return fmt.Errorf("round %d: displayId swipe did not delete digit", round)
	}
	fmt.Printf("[PASS] round=%d nodes=%d; native press and displayId click/swipe: 0 → 7 → 78 → 7\n", round, len(u.Find()))
	peer := uiacc.New(id)
	if peer == nil {
		return fmt.Errorf("shared lease missing")
	}
	u.Release()
	if len(peer.Find()) == 0 {
		peer.Release()
		return fmt.Errorf("releasing one lease stopped its peer")
	}
	peer.Release()
	if seven.IsValid() || seven.Click() {
		return fmt.Errorf("released node remained actionable")
	}
	return nil
}
func waitValue(u *uiacc.Uiacc, want string) bool {
	for end := time.Now().Add(4 * time.Second); time.Now().Before(end); {
		if n := u.Text("结果").FindOnce(); n != nil && n.GetDesc() == want {
			return true
		}
		time.Sleep(50 * time.Millisecond)
	}
	return false
}
func shot(name string, id int) error {
	frame := images.CaptureScreen(0, 0, 0, 0, id)
	if frame == nil {
		return fmt.Errorf("%s has no pixels", name)
	}
	var data bytes.Buffer
	if err := png.Encode(&data, frame); err != nil {
		return err
	}
	fmt.Printf("[PNG %s] %s\n", name, base64.StdEncoding.EncodeToString(data.Bytes()))
	return nil
}
