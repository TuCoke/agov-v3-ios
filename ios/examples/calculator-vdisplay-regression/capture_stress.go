package main

import (
	"crypto/sha256"
	"fmt"
	"gomaton.dev/sdk/images"
	"image"
	"runtime"
	"time"
)

// Run after the result has settled at 7. Keep the first owned frame alive to
// detect accidental writes into a previously returned screenshot.
func captureStress(id, w, h int) error {
	time.Sleep(300 * time.Millisecond)
	runtime.GC()
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	first := images.CaptureScreen(0, 0, 0, 0, id)
	if first == nil {
		return fmt.Errorf("stress first capture missing")
	}
	original := sha256.Sum256(first.Pix)
	bright := 0
	for i := 0; i < len(first.Pix); i += 4 {
		if first.Pix[i] > 200 && first.Pix[i+1] > 200 && first.Pix[i+2] > 200 {
			bright++
		}
	}
	if bright < 100 {
		return fmt.Errorf("stress first frame missing visible Calculator content")
	}
	for _, r := range []image.Rectangle{
		image.Rect(8, 8, 72, 72),
		image.Rect(w/2-32, h/2-32, w/2+32, h/2+32),
		image.Rect(w-72, h-72, w-8, h-8),
	} {
		region := images.CaptureScreen(r.Min.X, r.Min.Y, r.Max.X, r.Max.Y, id)
		if region == nil || region.Bounds() != image.Rect(0, 0, r.Dx(), r.Dy()) {
			return fmt.Errorf("native ROI geometry: %v", r)
		}
		for y := 0; y < r.Dy(); y++ {
			for x := 0; x < r.Dx(); x++ {
				if region.NRGBAAt(x, y) != first.NRGBAAt(x+r.Min.X, y+r.Min.Y) {
					return fmt.Errorf("native ROI differs from full-frame reference: %v at %d,%d", r, x, y)
				}
			}
		}
	}
	fmt.Println("[CALCULATOR-ROI-PASS] three native small regions exactly match full-frame pixels")
	started := time.Now()
	for i := 0; i < 120; i++ {
		time.Sleep(20 * time.Millisecond)
		frame := images.CaptureScreen(0, 0, 0, 0, id)
		if frame == nil || frame.Bounds().Dx() != w || frame.Bounds().Dy() != h {
			return fmt.Errorf("stress frame %d invalid", i)
		}
		if sha256.Sum256(frame.Pix) != original {
			return fmt.Errorf("stress static frame %d changed", i)
		}
	}
	runtime.GC()
	runtime.ReadMemStats(&after)
	if sha256.Sum256(first.Pix) != original {
		return fmt.Errorf("stress overwrote retained screenshot")
	}
	fmt.Printf("[CAPTURE-STRESS] frames=120 dimensions=%dx%d wall=%s allocMiB=%.2f heapBeforeMiB=%.2f heapAfterMiB=%.2f GC=%d; static pixels and retained first frame unchanged\n", w, h, time.Since(started), float64(after.TotalAlloc-before.TotalAlloc)/(1<<20), float64(before.HeapAlloc)/(1<<20), float64(after.HeapAlloc)/(1<<20), after.NumGC-before.NumGC)
	runtime.KeepAlive(first)
	return nil
}
