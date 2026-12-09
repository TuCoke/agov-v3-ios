//go:build ios && cgo

package main

/*
#include <sys/resource.h>
#include <mach/mach.h>
static double match_cpu(void) {
    struct rusage r;
    if (getrusage(RUSAGE_SELF,&r)) return -1;
    return r.ru_utime.tv_sec+r.ru_utime.tv_usec/1e6+r.ru_stime.tv_sec+r.ru_stime.tv_usec/1e6;
}
static long long match_rss(void) {
    mach_task_basic_info_data_t t;
    mach_msg_type_number_t n=MACH_TASK_BASIC_INFO_COUNT;
    if(task_info(mach_task_self(),MACH_TASK_BASIC_INFO,(task_info_t)&t,&n))return -1;
    return t.resident_size;
}
*/
import "C"

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image"
	"image/png"
	"math/rand"
	"runtime"
	"sort"
	"time"

	"gomaton.dev/sdk/images"
)

type result struct {
	Round, Width, Height, Template, Calls         int
	WallSeconds, CPUSeconds, P50Millis, P95Millis float64
	AllocatedBytes, GCCount                       uint64
	RSSStartBytes, RSSEndBytes                    int64
}

func fixture(w, h, t int) (*image.NRGBA, []byte) {
	r := rand.New(rand.NewSource(209))
	im := image.NewNRGBA(image.Rect(0, 0, w, h))
	r.Read(im.Pix)
	for i := 3; i < len(im.Pix); i += 4 {
		im.Pix[i] = 255
	}
	tpl := image.NewNRGBA(image.Rect(0, 0, t, t))
	for y := 0; y < t; y++ {
		for x := 0; x < t; x++ {
			tpl.SetNRGBA(x, y, im.NRGBAAt(x+110, y+80))
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, tpl); err != nil {
		panic(err)
	}
	return im, buf.Bytes()
}

func bench(round, w, h, t int) {
	const calls = 60
	im, data := fixture(w, h, t)
	// Warm decoder/native code and workspace before accounting.
	if x, y := images.FindImageFromImage(im, &data, false, false, 0.999); x != 110 || y != 80 {
		panic("warmup match failed")
	}
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	r := result{Round: round, Width: w, Height: h, Template: t, Calls: calls, RSSStartBytes: int64(C.match_rss())}
	start := time.Now()
	cpu := float64(C.match_cpu())
	var samples []float64
	for n := 0; n < calls; n++ {
		tick := time.Now()
		x, y := images.FindImageFromImage(im, &data, false, false, 0.999)
		samples = append(samples, float64(time.Since(tick))/float64(time.Millisecond))
		if x != 110 || y != 80 {
			panic(fmt.Sprintf("match result (%d,%d), want (110,80)", x, y))
		}
	}
	r.WallSeconds = time.Since(start).Seconds()
	r.CPUSeconds = float64(C.match_cpu()) - cpu
	r.RSSEndBytes = int64(C.match_rss())
	runtime.ReadMemStats(&after)
	r.AllocatedBytes = after.TotalAlloc - before.TotalAlloc
	r.GCCount = uint64(after.NumGC - before.NumGC)
	sort.Float64s(samples)
	r.P50Millis = samples[(calls-1)/2]
	r.P95Millis = samples[(calls-1)*95/100]
	b, _ := json.Marshal(r)
	fmt.Println("[MATCH-PERF]", string(b))
}

func verify() {
	im, data := fixture(320, 240, 24)
	for n := 0; n < 10; n++ {
		x, y := images.FindImageFromImage(im, &data, false, false, 0.999)
		if x != 110 || y != 80 {
			panic("repeat match failed")
		}
	}
	// Mutating bytes at the same slice address must invalidate template content.
	original := append([]byte(nil), data...)
	for i := range data {
		data[i] = 0
	}
	if x, y := images.FindImageFromImage(im, &data, false, false, 0.999); x != -1 || y != -1 {
		panic("stale template content reused")
	}
	copy(data, original)
	if x, y := images.FindImageFromImage(im, &data, false, false, 0.999); x != 110 || y != 80 {
		panic("restored template failed")
	}
	// Use a different template dimension, then return to the original workspace.
	other, otherData := fixture(321, 241, 25)
	if x, y := images.FindImageFromImage(other, &otherData, false, false, 0.999); x != 110 || y != 80 {
		panic("size change failed")
	}
	if x, y := images.FindImageFromImage(im, &data, false, false, 0.999); x != 110 || y != 80 {
		panic("size restoration failed")
	}
	for _, mode := range [][2]bool{{true, false}, {false, true}, {true, true}} {
		if x, y := images.FindImageFromImage(im, &data, mode[0], mode[1], 0.999); x != 110 || y != 80 {
			panic("grayscale/mask mode failed")
		}
	}
	fmt.Println("[MATCH-CHECK] repeated matches, changed template bytes, invalid image, dimension changes PASS")
}

func main() {
	fmt.Println("[MATCH-BEGIN] seeded synthetic images, no screen capture/input; CPU=process time, allocations=Go only")
	for round := 1; round <= 3; round++ {
		for _, s := range [][3]int{{320, 240, 24}, {640, 480, 32}, {720, 1280, 48}} {
			bench(round, s[0], s[1], s[2])
		}
	}
	verify()
	fmt.Println("[MATCH-DONE]")
}
