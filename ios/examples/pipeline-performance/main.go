//go:build ios && cgo

package main

/*
#include <sys/resource.h>
#include <mach/mach.h>
static double pipeline_cpu(void) {
    struct rusage r;
    if (getrusage(RUSAGE_SELF,&r)) return -1;
    return r.ru_utime.tv_sec+r.ru_utime.tv_usec/1e6+r.ru_stime.tv_sec+r.ru_stime.tv_usec/1e6;
}
static long long pipeline_rss(void) {
    mach_task_basic_info_data_t t;
    mach_msg_type_number_t n=MACH_TASK_BASIC_INFO_COUNT;
    if(task_info(mach_task_self(),MACH_TASK_BASIC_INFO,(task_info_t)&t,&n))return -1;
    return t.resident_size;
}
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

	"gomaton.dev/sdk/core"
	"gomaton.dev/sdk/device"
	"gomaton.dev/sdk/internal/stream"
)

type measurement struct {
	Round, Width, Height, FPS, Bitrate, Packets, Bytes           int
	WallSeconds, CPUSeconds, CPUPercentOneCore, PacketsPerSecond float64
	AllocatedBytes, GCCount                                      uint64
	RSSStartBytes, RSSEndBytes                                   int64
}

func measure(round int) {
	if !device.IsScreenUnlock() {
		panic("screen locked; unlock normally before pipeline measurement")
	}
	_, w, h := core.ScreenshotRaw()
	if w <= 0 || h <= 0 {
		panic("capture geometry unavailable")
	}
	var mu sync.Mutex
	var packets [][]byte
	var callbackError error
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	m := measurement{Round: round, Width: w, Height: h, FPS: 15, Bitrate: 1500000, RSSStartBytes: int64(C.pipeline_rss())}
	start := time.Now()
	cpu := float64(C.pipeline_cpu())
	err := stream.CapturePackets(ctx, stream.Config{DisplayID: 0, FPS: m.FPS, Bitrate: m.Bitrate}, func(b []byte) error {
		mu.Lock()
		defer mu.Unlock()
		if !bytes.HasPrefix(b, []byte{0, 0, 0, 1}) {
			callbackError = errors.New("invalid Annex B packet")
			return callbackError
		}
		packets = append(packets, append([]byte(nil), b...))
		return nil
	})
	m.WallSeconds = time.Since(start).Seconds()
	m.CPUSeconds = float64(C.pipeline_cpu()) - cpu
	m.CPUPercentOneCore = 100 * m.CPUSeconds / m.WallSeconds
	m.RSSEndBytes = int64(C.pipeline_rss())
	runtime.ReadMemStats(&after)
	m.AllocatedBytes = after.TotalAlloc - before.TotalAlloc
	m.GCCount = uint64(after.NumGC - before.NumGC)
	mu.Lock()
	defer mu.Unlock()
	if err != nil && !errors.Is(err, context.DeadlineExceeded) {
		panic(err)
	}
	if callbackError != nil {
		panic(callbackError)
	}
	m.Packets = len(packets)
	for _, p := range packets {
		m.Bytes += len(p)
	}
	if m.Packets < 60 {
		panic(fmt.Sprintf("only %d packets in 5 seconds", m.Packets))
	}
	m.PacketsPerSecond = float64(m.Packets) / m.WallSeconds
	b, _ := json.Marshal(m)
	fmt.Println("[PIPELINE-PERF]", string(b))
	b, _ = json.Marshal(struct {
		Phase         string
		Width, Height int
		Packets       [][]byte
	}{fmt.Sprintf("main-%d", round), w, h, packets})
	fmt.Println("[PIPELINE-STREAM]", string(b))
}

func main() {
	if !device.IsScreenUnlock() {
		fmt.Println("[PIPELINE-SKIP] screen locked; no automatic unlock")
		return
	}
	device.KeepScreenOn()
	fmt.Println("[PIPELINE-BEGIN] main-screen capture + BGRA path + encoder + callback; 3 x 5 seconds; 15 FPS; 1.5 Mbps; no App restart or input")
	for round := 1; round <= 3; round++ {
		measure(round)
	}
	fmt.Println("[PIPELINE-DONE]")
}
