package main

import (
	"context"
	"fmt"
	"gomaton.dev/sdk/app"
	"gomaton.dev/sdk/device"
	"gomaton.dev/sdk/images"
	"gomaton.dev/sdk/internal/stream"
	"gomaton.dev/sdk/internal/vdisplayhost"
	"gomaton.dev/sdk/motion"
	"gomaton.dev/sdk/system"
	"gomaton.dev/sdk/vdisplay"
	"os"
	"runtime"
	"sync/atomic"
	"time"
)

func soak() {
	ensureSoakAwake()
	device.KeepScreenOn()
	var screens []*vdisplay.Vdisplay
	defer func() {
		for _, v := range screens {
			v.HidePreviewWindow()
			v.Destroy()
		}
	}()
	for i := 0; i < 5; i++ {
		v := vdisplay.Create(720, 1280, 320)
		if v == nil {
			panic("soak create")
		}
		screens = append(screens, v)
		if !v.LaunchApp(app.SelfPackage()) {
			panic("soak launch")
		}
		v.SetTitle(fmt.Sprintf("性能验收 %d / 5", i+1))
		v.SetPreviewWindowSize(22)
		v.SetPreviewWindowPos(10+(i%2)*400, 80+(i/2)*400)
		v.ShowPreviewWindow()
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan error, 1)
	var packets atomic.Int64
	go func() {
		done <- stream.CapturePackets(ctx, stream.Config{DisplayID: screens[0].GetDisplayId(), FPS: 15, Bitrate: 1500000}, func([]byte) error { packets.Add(1); return nil })
	}()
	defer func() {
		cancel()
		err := <-done
		if err != context.Canceled {
			fmt.Printf("[SOAK-VIDEO-END] %v\n", err)
		}
	}()
	start := time.Now()
	baselineROI, baselineROIBytes := vdisplayhost.ROIStats()
	cpu := perfCPU()
	lastPackets := int64(0)
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()
	fmt.Println("[SOAK-BEGIN] 15 minutes; five own 720x1280 previews, one H264 stream, ROI capture on every screen every 5 seconds")
	for sample := 1; sample <= 180; sample++ {
		select {
		case err := <-done:
			done <- err
			panic(fmt.Sprintf("soak video stopped: %v", err))
		case <-ticker.C:
		}
		ensureSoakAwake()
		for _, v := range screens {
			im := images.CaptureScreen(20, 20, 84, 84, v.GetDisplayId())
			if im == nil || im.NRGBAAt(0, 0).R != 255 || im.NRGBAAt(0, 0).G != 0 {
				panic("soak wrong screen pixels")
			}
		}
		count := packets.Load()
		if count <= lastPackets {
			panic("soak encoder stopped producing")
		}
		lastPackets = count
		thermal := perfThermal()
		if thermal >= 2 {
			panic(fmt.Sprintf("soak stopped at serious thermal state %d after %s", thermal, time.Since(start)))
		}
		if sample%12 == 0 {
			runtime.GC()
			var m runtime.MemStats
			runtime.ReadMemStats(&m)
			elapsed := time.Since(start).Seconds()
			fmt.Printf("[SOAK-SAMPLE] seconds=%.1f packets=%d cpuOneCorePct=%.2f rssKB=%d heapMiB=%.3f allocMiB=%.3f GC=%d thermal=%d\n", elapsed, count, (perfCPU()-cpu)/elapsed*100, system.GetMemoryUsage(os.Getpid()), float64(m.HeapAlloc)/(1<<20), float64(m.TotalAlloc)/(1<<20), m.NumGC, thermal)
			n, b := vdisplayhost.ROIStats()
			fmt.Printf("[SOAK-ROI] captures=%d outputBytes=%d\n", n-baselineROI, b-baselineROIBytes)
			var preview []uint64
			for _, v := range screens {
				n, err := vdisplayhost.PreviewFrames(v.GetDisplayId())
				if err != nil {
					panic(err)
				}
				if n == 0 {
					panic("visible preview never refreshed")
				}
				preview = append(preview, n)
			}
			fmt.Printf("[SOAK-PREVIEWS] frames=%v\n", preview)
		}
	}
	fmt.Println("[SOAK-PASS] 15 minutes, five preview sources and video stayed live; test displays will be destroyed")
}

// Test-only maintenance on the user's authorized no-passcode phone. Do not
// change system Auto-Lock preferences, and stop if one ordinary unlock fails.
func ensureSoakAwake() {
	on, unlocked := device.IsScreenOn(), device.IsScreenUnlock()
	if on && unlocked {
		return
	}
	if !on {
		device.WakeUp()
		time.Sleep(500 * time.Millisecond)
	}
	if !device.IsScreenUnlock() {
		w, h, _, _ := device.GetDisplayInfo()
		motion.Swipe(w/2, h-30, w/2, h/3, 450, 0, 0)
		time.Sleep(700 * time.Millisecond)
	}
	nowOn, nowUnlocked := device.IsScreenOn(), device.IsScreenUnlock()
	fmt.Printf("[SOAK-WAKE] beforeOn=%t beforeUnlocked=%t afterOn=%t afterUnlocked=%t\n", on, unlocked, nowOn, nowUnlocked)
	if !nowOn || !nowUnlocked {
		panic("normal unlock required; soak stopped without retrying authentication")
	}
}
