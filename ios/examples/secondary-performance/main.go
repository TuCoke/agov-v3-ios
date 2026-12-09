//go:build ios && cgo

package main

/*
#include <sys/resource.h>
extern int ag_perf_pattern_install(void);
extern int ag_perf_render_check(void);
extern int ag_perf_local_copy_check(void);
extern int ag_perf_surface_budget_check(void);
extern void goRenderCallback(void*);
extern int ag_perf_thermal_state(void);
extern int ag_perf_media_timeout_check(void);
extern int ag_perf_encoder_abort_check(void);
extern int ag_perf_preview_schedule_check(void);
extern int ag_perf_main_cache_check(void);
static double secondary_cpu(void) {struct rusage r;if(getrusage(RUSAGE_SELF,&r))return -1;return r.ru_utime.tv_sec+r.ru_utime.tv_usec/1e6+r.ru_stime.tv_sec+r.ru_stime.tv_usec/1e6;}
*/
import "C"

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"runtime"
	"sync"
	"time"

	"gomaton.dev/sdk/app"
	"gomaton.dev/sdk/images"
	"gomaton.dev/sdk/imgui"
	"gomaton.dev/sdk/internal/stream"
	"gomaton.dev/sdk/vdisplay"
)

const runLongSoak = false

func main() {
	if C.ag_perf_pattern_install() == 0 {
		panic("own fixture controller unavailable")
	}
	v := vdisplay.Create(720, 1280, 320)
	if v == nil {
		panic("create own secondary")
	}
	defer v.Destroy()
	if !v.LaunchApp(app.SelfPackage()) {
		panic("launch own fixture")
	}
	id := v.GetDisplayId()
	im := images.CaptureScreen(0, 0, 0, 0, id)
	if im == nil {
		panic("fixture snapshot unavailable")
	}
	for k, x := range []int{120, 360, 600} {
		r, g, b, _ := im.At(x, 640).RGBA()
		want := []uint32{r, g, b}
		for c, val := range want {
			expected := uint32(0)
			if c == k {
				expected = 65535
			}
			if val != expected {
				panic(fmt.Sprintf("fixture channel %d=%d want %d", c, val, expected))
			}
		}
	}
	fmt.Printf("[SECONDARY-BEGIN] displayId=%d, own RGB fixture; no external App or input\n", id)
	for round := 1; round <= 3; round++ {
		var mu sync.Mutex
		var packets [][]byte
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		var a, b runtime.MemStats
		runtime.ReadMemStats(&a)
		start := time.Now()
		cpu := float64(C.secondary_cpu())
		err := stream.CapturePackets(ctx, stream.Config{DisplayID: id, FPS: 15, Bitrate: 1500000}, func(p []byte) error {
			if !bytes.HasPrefix(p, []byte{0, 0, 0, 1}) {
				return errors.New("invalid Annex B")
			}
			mu.Lock()
			packets = append(packets, append([]byte(nil), p...))
			mu.Unlock()
			return nil
		})
		wall, used := time.Since(start).Seconds(), float64(C.secondary_cpu())-cpu
		runtime.ReadMemStats(&b)
		cancel()
		if err != nil && !errors.Is(err, context.DeadlineExceeded) {
			panic(err)
		}
		if len(packets) < 60 {
			panic("insufficient secondary packets")
		}
		data, _ := json.Marshal(struct {
			Round, DisplayID, Packets int
			WallSeconds, CPUSeconds   float64
			AllocatedBytes, GCCount   uint64
		}{round, id, len(packets), wall, used, b.TotalAlloc - a.TotalAlloc, uint64(b.NumGC - a.NumGC)})
		fmt.Println("[SECONDARY-PERF]", string(data))
		data, _ = json.Marshal(struct {
			Phase         string
			Width, Height int
			Pattern       bool
			Packets       [][]byte
		}{fmt.Sprintf("secondary-%d", round), 720, 1280, true, packets})
		fmt.Println("[PIPELINE-STREAM]", string(data))
	}
	if status := C.ag_perf_render_check(); status != 0 {
		panic(fmt.Sprintf("native rotation/alpha regression failed: %d", status))
	}
	fmt.Println("[SECONDARY-CHECK] actual VT pool matches cleared raw buffers at 0/90/180/270 degrees, including transparent pixels and padded rows")
	fmt.Println("[SECONDARY-DONE]")
	if status := C.ag_perf_local_copy_check(); status != 0 {
		panic(fmt.Sprintf("local copy pixel regression: %d", status))
	}
	fmt.Println("[LOCAL-COPY-CHECK] RGBA/BGRA match old renderer at three dimensions, including translucent layers")
	mixedWork()
	if status := C.ag_perf_surface_budget_check(); status != 0 {
		panic(fmt.Sprintf("surface budget regression: %d", status))
	}
	fmt.Println("[SURFACE-BUDGET-PASS] 64 MiB retained cap, oversized allocation rejected, capacity restored after release")
	count := 0
	imgui.ConsoleRegister(9901, func() { count++; imgui.ConsoleUnregister(9901) })
	C.goRenderCallback(nil)
	C.goRenderCallback(nil)
	if count != 1 {
		panic("render callback unregister during dispatch failed")
	}
	imgui.HudRegister(9902, func() { count += 2 })
	C.goRenderCallback(nil)
	imgui.HudRegister(9902, func() { count += 3 })
	C.goRenderCallback(nil)
	imgui.HudUnregister(9902)
	C.goRenderCallback(nil)
	if count != 6 {
		panic("render callback snapshot replacement failed")
	}
	fmt.Println("[CALLBACK-PASS] unregister/replacement during dispatch, no stale callback on following frame")
	lifecycleStress()
	if status := C.ag_perf_preview_schedule_check(); status != 0 {
		panic(fmt.Sprintf("preview fairness regression: %d", status))
	}
	fmt.Println("[PREVIEW-SCHEDULE-PASS] five displays each 15 frames per simulated second, at most two renders per 60Hz tick")
	v.Destroy()
	if runLongSoak {
		soak()
	}
	if status := C.ag_perf_media_timeout_check(); status != 0 {
		panic(fmt.Sprintf("media consumer timeout regression: %d", status))
	}
	fmt.Println("[MEDIA-TIMEOUT-PASS] stalled peer disconnects after bounded write timeout")
	if status := C.ag_perf_encoder_abort_check(); status != 0 {
		panic(fmt.Sprintf("encoder abort cycle regression: %d", status))
	}
	fmt.Println("[ENCODER-ABORT-PASS] twenty real VT prepare/submit/invalidate cycles")
	rawCallbackCheck()
	if status := C.ag_perf_main_cache_check(); status != 0 {
		panic(fmt.Sprintf("main immutable frame reuse regression: %d", status))
	}
	fmt.Println("[MAIN-CACHE-PASS] nearby native requests render once; invalidation forces new render; held pixels survive surface release")
	templateMutationCheck()
}
func perfCPU() float64 { return float64(C.secondary_cpu()) }
func perfThermal() int { return int(C.ag_perf_thermal_state()) }
