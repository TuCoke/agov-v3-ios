//go:build ios && cgo

package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"time"

	"gomaton.dev/sdk/app"
	"gomaton.dev/sdk/device"
	"gomaton.dev/sdk/images"
	"gomaton.dev/sdk/internal/stream"
	"gomaton.dev/sdk/internal/vdisplayhost"
	"gomaton.dev/sdk/motion"
	"gomaton.dev/sdk/system"
	"gomaton.dev/sdk/uiacc"
	"gomaton.dev/sdk/vdisplay"
)

// Change only after authorizing the loss of Calculator's current page.
// This diagnostic never terminates another application.
const restartCalculator = false

func main() {
	if err := run(); err != nil {
		fmt.Println("[FAIL]", err)
		os.Exit(1)
	}
	fmt.Println("[PASS] native virtual display acceptance; displays released")
}

func run() error {
	const target = "com.apple.calculator"
	device.WakeUp()
	device.KeepScreenOn()
	time.Sleep(time.Second)
	if !device.IsScreenUnlock() {
		return errors.New("screen locked; unlock normally before this test")
	}
	previous := system.GetPid("Calculator")
	if previous > 0 {
		if !restartCalculator {
			return errors.New("Calculator is running; restartCalculator is false, so the test will not stop it")
		}
		app.ForceStop(target)
		for deadline := time.Now().Add(5 * time.Second); system.GetPid("Calculator") > 0; {
			if time.Now().After(deadline) {
				return errors.New("old Calculator process did not exit")
			}
			time.Sleep(100 * time.Millisecond)
		}
	}
	motion.Home()
	time.Sleep(time.Second)
	directory, err := os.MkdirTemp("", "agov-vdisplay-acceptance-")
	if err != nil {
		return err
	}
	fmt.Println("[evidence]", directory)
	v := vdisplay.Create(828, 1792, 240)
	if v == nil {
		return errors.New("create failed")
	}
	defer v.Destroy()
	defer v.HidePreviewWindow()
	id := v.GetDisplayId()
	if !v.LaunchApp(target) {
		return errors.New("launch did not reach a stable remote source")
	}
	source, ready := vdisplayhost.LookupNodeSource(id)
	if !ready || source.PID <= 1 || source.BundleID != target || source.DisplayID != id {
		return fmt.Errorf("wrong source: %+v", source)
	}
	fmt.Printf("[source] oldPID=%d newPID=%d displayId=%d contextId=%d scene=%s\n", previous, source.PID, id, source.ContextID, source.SceneID)
	if err = saveFrame(directory, "hidden-before-show", id); err != nil {
		return err
	}
	var video bytes.Buffer
	var videoLock sync.Mutex
	packets := 0
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	err = stream.CapturePackets(ctx, stream.Config{DisplayID: id, FPS: 5, Bitrate: 500000}, func(packet []byte) error {
		videoLock.Lock()
		defer videoLock.Unlock()
		packets++
		_, err := video.Write(packet)
		return err
	})
	cancel()
	if !errors.Is(err, context.DeadlineExceeded) {
		return fmt.Errorf("hidden H.264 capture: %w", err)
	}
	videoLock.Lock()
	data := append([]byte(nil), video.Bytes()...)
	count := packets
	videoLock.Unlock()
	if count < 2 || len(data) < 100 {
		return fmt.Errorf("insufficient H.264 packets: %d, %d bytes", count, len(data))
	}
	if err = os.WriteFile(filepath.Join(directory, "hidden.h264"), data, 0600); err != nil {
		return err
	}
	fmt.Printf("[hidden-h264] packets=%d bytes=%d; native encoding only, not a decoder test\n", count, len(data))
	v.SetTitle("计算器副屏验收")
	v.SetPreviewWindowSize(60)
	v.SetPreviewWindowPos(16, 120)
	var callbacks atomic.Int32
	v.SetTouchCallback(func(x, y, action, display int) {
		if display == id {
			callbacks.Add(1)
		}
	})
	v.ShowPreviewWindow()
	time.Sleep(time.Second)
	u := uiacc.New(id)
	if u == nil {
		return errors.New("create node collector")
	}
	defer u.Release()
	fmt.Println("[nodes]", len(u.Find()))
	clear := u.Text("全部清除").FindOnce()
	if clear == nil {
		clear = u.Text("清除").FindOnce()
	}
	if clear == nil || !clear.Click() {
		return errors.New("native clear action")
	}
	n := u.Text("7").WaitFor(3000)
	if n == nil || !n.Click() || !waitValue(u, "7") {
		return errors.New("native press did not produce 7")
	}
	before := images.CaptureScreen(600, 1040, 820, 1250, 0)
	n = u.Text("8").FindOnce()
	if n == nil {
		return errors.New("digit 8 unavailable")
	}
	bounds := n.GetBounds()
	motion.Click(bounds.CenterX, bounds.CenterY, 0, id)
	if !waitValue(u, "78") {
		return errors.New("displayId touch did not produce 78")
	}
	result := u.Text("结果").FindOnce()
	if result == nil {
		return errors.New("result node unavailable")
	}
	bounds = result.GetBounds()
	motion.Swipe(bounds.Right-30, bounds.CenterY, bounds.Left+30, bounds.CenterY, 500, 0, id)
	if !waitValue(u, "7") {
		return errors.New("displayId swipe did not delete one digit")
	}
	after := images.CaptureScreen(600, 1040, 820, 1250, 0)
	if before == nil || after == nil || !bytes.Equal(before.Pix, after.Pix) {
		return errors.New("primary-screen comparison region changed or could not be read")
	}
	fmt.Println("[input] native press and displayId click/swipe passed; primary sample unchanged")
	// Native remote surfaces may route input straight to the target process.
	// The optional host observer is not an execution receipt. Assert the target's
	// actual value above, and report callback coverage separately.
	fmt.Printf("[callback-observation] events=%d; remote callback delivery is not asserted by this test\n", callbacks.Load())
	if err = saveFrame(directory, "secondary-after-input", id); err != nil {
		return err
	}
	if err = saveFrame(directory, "primary-after-input", 0); err != nil {
		return err
	}
	v.HidePreviewWindow()
	for i := 0; i < 3; i++ {
		if !v.LaunchApp(target) {
			return errors.New("repeated launch failed")
		}
		current, ready := vdisplayhost.LookupNodeSource(id)
		if !ready || current != source || system.GetPid("Calculator") != source.PID {
			return errors.New("repeated launch changed the owned source")
		}
	}
	return saveFrame(directory, "hidden-after-input", id)
}

func waitValue(u *uiacc.Uiacc, expected string) bool {
	for deadline := time.Now().Add(3 * time.Second); time.Now().Before(deadline); {
		if result := u.Text("结果").FindOnce(); result != nil && result.GetDesc() == expected {
			return true
		}
		time.Sleep(50 * time.Millisecond)
	}
	return false
}

func saveFrame(directory, name string, display int) error {
	frame := images.CaptureScreen(0, 0, 0, 0, display)
	if frame == nil || frame.Bounds() != image.Rect(0, 0, 828, 1792) {
		return fmt.Errorf("%s: missing or incorrectly sized frame", name)
	}
	contrast := false
	first := frame.NRGBAAt(0, 0)
	for y := 0; y < frame.Rect.Dy() && !contrast; y += 16 {
		for x := 0; x < frame.Rect.Dx(); x += 16 {
			if frame.NRGBAAt(x, y) != first {
				contrast = true
				break
			}
		}
	}
	if !contrast {
		return fmt.Errorf("%s: uniform frame", name)
	}
	f, err := os.Create(filepath.Join(directory, name+".png"))
	if err != nil {
		return err
	}
	err = png.Encode(f, frame)
	closeErr := f.Close()
	if err != nil {
		return err
	}
	return closeErr
}
