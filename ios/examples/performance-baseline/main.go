//go:build ios && cgo

package main

/*
#include <sys/resource.h>
#include <mach/mach.h>
static double perf_cpu(void) {
    struct rusage r;
    if (getrusage(RUSAGE_SELF, &r)) return -1;
    return r.ru_utime.tv_sec + r.ru_utime.tv_usec / 1e6 + r.ru_stime.tv_sec + r.ru_stime.tv_usec / 1e6;
}
static long long perf_rss(void) {
    mach_task_basic_info_data_t t;
    mach_msg_type_number_t n = MACH_TASK_BASIC_INFO_COUNT;
    if (task_info(mach_task_self(), MACH_TASK_BASIC_INFO, (task_info_t)&t, &n)) return -1;
    return t.resident_size;
}
*/
import "C"

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"runtime"
	"sort"
	"time"

	"gomaton.dev/sdk/device"
	"gomaton.dev/sdk/images"
)

type result struct {
	Phase                                                                  string
	Operations, Failures                                                   int
	WallSeconds, ProcessCPUSeconds, CPUPercentOneCore, OperationsPerSecond float64
	P50Millis, P95Millis                                                   float64
	RSSStartBytes, RSSEndBytes                                             int64
	AllocatedBytes, Mallocs, GCCount                                       uint64
}

func phase(name string, duration, interval time.Duration, op func() bool) {
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	r := result{Phase: name, RSSStartBytes: int64(C.perf_rss())}
	cpu := float64(C.perf_cpu())
	start := time.Now()
	var latencies []float64
	if op == nil {
		time.Sleep(duration)
	} else {
		for time.Since(start) < duration && r.Operations < 100 {
			tick := time.Now()
			ok := op()
			latencies = append(latencies, float64(time.Since(tick))/float64(time.Millisecond))
			r.Operations++
			if !ok {
				r.Failures++
			}
			if wait := interval - time.Since(tick); wait > 0 {
				time.Sleep(wait)
			}
		}
	}
	r.WallSeconds = time.Since(start).Seconds()
	r.ProcessCPUSeconds = float64(C.perf_cpu()) - cpu
	r.CPUPercentOneCore = 100 * r.ProcessCPUSeconds / r.WallSeconds
	r.OperationsPerSecond = float64(r.Operations) / r.WallSeconds
	r.RSSEndBytes = int64(C.perf_rss())
	runtime.ReadMemStats(&after)
	r.AllocatedBytes = after.TotalAlloc - before.TotalAlloc
	r.Mallocs = after.Mallocs - before.Mallocs
	r.GCCount = uint64(after.NumGC - before.NumGC)
	if len(latencies) > 0 {
		sort.Float64s(latencies)
		r.P50Millis = latencies[(len(latencies)-1)*50/100]
		r.P95Millis = latencies[(len(latencies)-1)*95/100]
	}
	b, _ := json.Marshal(r)
	fmt.Println("[PERF]", string(b))
}

func main() {
	fmt.Printf("[PERF-DEVICE] %s %s iOS=%s; CPU=process CPU, 100%%=one core; RSS excludes other processes and GPU; no App restart or input\n", device.Brand, device.Model, device.Release)
	phase("idle-sdk-loaded", 5*time.Second, 0, nil)
	if !device.IsScreenUnlock() {
		fmt.Println("[PERF-SKIP] screen locked; no capture benchmark, no automatic unlock")
		return
	}
	frame := images.CaptureScreen(0, 0, 0, 0)
	if frame == nil || frame.Bounds().Empty() {
		fmt.Println("[PERF-FAIL] main-screen capture unavailable")
		return
	}
	fmt.Printf("[PERF-GEOMETRY] %dx%d\n", frame.Bounds().Dx(), frame.Bounds().Dy())
	phase("capture-full-5hz", 5*time.Second, 200*time.Millisecond, func() bool {
		f := images.CaptureScreen(0, 0, 0, 0)
		return f != nil && !f.Bounds().Empty()
	})
	phase("capture-256roi-5hz", 5*time.Second, 200*time.Millisecond, func() bool {
		f := images.CaptureScreen(0, 0, 256, 256)
		return f != nil && f.Bounds().Dx() == 256 && f.Bounds().Dy() == 256
	})
	// Saturation intentionally exercises the SDK's 15ms reuse window. This is
	// API throughput, not fresh camera/display frame rate.
	phase("capture-full-saturated-cache-included", 3*time.Second, 0, func() bool {
		f := images.CaptureScreen(0, 0, 0, 0)
		return f != nil && !f.Bounds().Empty()
	})
	phase("color-count-full-5hz", 5*time.Second, 200*time.Millisecond, func() bool {
		return images.GetColorCountInRegion(0, 0, 0, 0, "FF00FF", 1) >= 0
	})
	phase("color-count-256roi-5hz", 5*time.Second, 200*time.Millisecond, func() bool {
		return images.GetColorCountInRegion(0, 0, 256, 256, "FF00FF", 1) >= 0
	})
	// Deterministic exact template in a generated image. No private screen
	// pixels or screenshots are written into the report.
	img := image.NewNRGBA(image.Rect(0, 0, 320, 240))
	for y := 0; y < 240; y++ {
		for x := 0; x < 320; x++ {
			img.SetNRGBA(x, y, color.NRGBA{uint8(x*17 + y*7), uint8(x*3 + y*19), uint8(x*11 + y*13), 255})
		}
	}
	tpl := image.NewNRGBA(image.Rect(0, 0, 24, 24))
	for y := 0; y < 24; y++ {
		for x := 0; x < 24; x++ {
			tpl.SetNRGBA(x, y, img.NRGBAAt(x+110, y+80))
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, tpl); err != nil {
		panic(err)
	}
	data := buf.Bytes()
	phase("template-320x240-24x24", 3*time.Second, 0, func() bool {
		x, y := images.FindImageFromImage(img, &data, false, false, 0.999)
		return x == 110 && y == 80
	})
	phase("idle-after-work", 5*time.Second, 0, nil)
	verifyColorCount(frame.Bounds().Dx(), frame.Bounds().Dy())
	fmt.Println("[PERF-DONE] capture calls do not prove fresh-frame FPS")
}

func verifyColorCount(w, h int) {
	for _, tc := range []struct {
		name                 string
		x1, y1, x2, y2, want int
	}{
		{"full", 0, 0, 0, 0, w * h},
		{"offset-roi", 12, 17, 111, 151, 99 * 134},
		{"clipped", 0, 0, w + 1, h + 1, w * h},
		{"negative", -1, 0, 0, 0, 0},
		{"reversed", 9, 9, 4, 4, 0},
	} {
		// Every RGB pixel matches; duplicate alternatives must still count once.
		got := images.GetColorCountInRegion(tc.x1, tc.y1, tc.x2, tc.y2, "000000-FFFFFF|000000-FFFFFF", 1)
		if got != tc.want {
			panic(fmt.Sprintf("color count %s: got %d want %d", tc.name, got, tc.want))
		}
		fmt.Printf("[PERF-CHECK] %s count=%d PASS\n", tc.name, got)
	}
}
