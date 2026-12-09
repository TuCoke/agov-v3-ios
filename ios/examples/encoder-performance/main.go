//go:build ios && cgo

package main

/*
#include <stdint.h>
#include <sys/resource.h>
#include <mach/mach.h>
extern void *agov_avc_create(int,int,int);
extern int32_t agov_avc_frame(void *,const uint8_t *,size_t,int,int,int64_t,int);
extern int32_t agov_avc_finish(void *);
static double encoder_cpu(void) {
    struct rusage r;
    if (getrusage(RUSAGE_SELF,&r)) return -1;
    return r.ru_utime.tv_sec+r.ru_utime.tv_usec/1e6+r.ru_stime.tv_sec+r.ru_stime.tv_usec/1e6;
}
static long long encoder_rss(void) {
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
	"runtime"
	"sort"
	"sync"
	"time"
	"unsafe"

	"gomaton.dev/sdk/core"
)

type measurement struct {
	Round, Width, Height, FPS, Bitrate, Frames, Packets, Bytes                                 int
	Phase                                                                                      string
	CreateMillis, WallSeconds, CPUSeconds, CPUPercentOneCore, SubmitP50Millis, SubmitP95Millis float64
	RSSStartBytes, RSSEndBytes                                                                 int64
	AllocatedBytes, GCCount                                                                    uint64
}

func measure(round, w, h int) {
	const frames, fps, bitrate = 90, 30, 1500000
	pixels := make([]byte, w*h*4)
	paint := func(x, width int, b, g, r byte) {
		for y := 0; y < h; y++ {
			row := pixels[(y*w+x)*4 : (y*w+x+width)*4]
			for i := 0; i < len(row); i += 4 {
				row[i], row[i+1], row[i+2], row[i+3] = b, g, r, 255
			}
		}
	}
	paint(0, w, 80, 130, 180)
	var mu sync.Mutex
	var packets [][]byte
	var packetError string
	core.H264StreamSetCallback(func(b []byte) {
		mu.Lock()
		defer mu.Unlock()
		if len(b) < 6 || b[0] != 0 || !bytes.HasPrefix(b[1:], []byte{0, 0, 0, 1}) {
			packetError = "invalid Annex B packet"
			return
		}
		packets = append(packets, append([]byte(nil), b[1:]...))
	})
	defer core.H264StreamSetCallback(nil)
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	m := measurement{Round: round, Width: w, Height: h, FPS: fps, Bitrate: bitrate, Frames: frames, Phase: fmt.Sprintf("%dx%d", w, h), RSSStartBytes: int64(C.encoder_rss())}
	start := time.Now()
	cpu := float64(C.encoder_cpu())
	s := C.agov_avc_create(C.int(w), C.int(h), bitrate)
	if s == nil {
		panic("encoder creation failed")
	}
	m.CreateMillis = float64(time.Since(start)) / float64(time.Millisecond)
	feedStart := time.Now()
	var submit []float64
	oldX := 0
	for i := 0; i < frames; i++ {
		paint(oldX, 32, 80, 130, 180)
		x := i * 16 % (w - 32)
		paint(x, 32, 20, 30, 230)
		oldX = x
		key := 0
		if i%fps == 0 {
			key = 1
		}
		t := time.Now()
		status := C.agov_avc_frame(s, (*C.uint8_t)(unsafe.Pointer(&pixels[0])), C.size_t(w*4), C.int(w), C.int(h), C.int64_t(int64(i)*1000000/fps), C.int(key))
		submit = append(submit, float64(time.Since(t))/float64(time.Millisecond))
		if status != 0 {
			C.agov_avc_finish(s)
			panic(fmt.Sprintf("encode failed %d", status))
		}
		if wait := time.Until(feedStart.Add(time.Duration(i+1) * time.Second / fps)); wait > 0 {
			time.Sleep(wait)
		}
	}
	if status := C.agov_avc_finish(s); status != 0 {
		panic(fmt.Sprintf("drain failed %d", status))
	}
	m.WallSeconds = time.Since(start).Seconds()
	m.CPUSeconds = float64(C.encoder_cpu()) - cpu
	m.CPUPercentOneCore = 100 * m.CPUSeconds / m.WallSeconds
	m.RSSEndBytes = int64(C.encoder_rss())
	runtime.ReadMemStats(&after)
	m.AllocatedBytes = after.TotalAlloc - before.TotalAlloc
	m.GCCount = uint64(after.NumGC - before.NumGC)
	sort.Float64s(submit)
	m.SubmitP50Millis = submit[(len(submit)-1)/2]
	m.SubmitP95Millis = submit[(len(submit)-1)*95/100]
	mu.Lock()
	defer mu.Unlock()
	if packetError != "" {
		panic(packetError)
	}
	m.Packets = len(packets)
	for _, p := range packets {
		m.Bytes += len(p)
	}
	if m.Packets != frames {
		panic(fmt.Sprintf("received %d packets, want %d", m.Packets, frames))
	}
	b, _ := json.Marshal(m)
	fmt.Println("[ENCODER-PERF]", string(b))
	if round == 1 {
		b, _ = json.Marshal(struct {
			Phase         string
			Width, Height int
			Packets       [][]byte
		}{m.Phase, w, h, packets})
		fmt.Println("[ENCODER-STREAM]", string(b))
	}
	runtime.KeepAlive(pixels)
}

func main() {
	fmt.Println("[ENCODER-BEGIN] synthetic moving bar, 30 FPS, 1.5 Mbps, 90 frames/session; no screen capture or input; CPU=process, 100%=one core")
	for round := 1; round <= 3; round++ {
		for _, size := range [][2]int{{720, 1280}, {828, 1792}, {1280, 720}} {
			measure(round, size[0], size[1])
		}
	}
	verifyEncoder()
	fmt.Println("[ENCODER-DONE] nine sessions drained and closed")
}

func verifyEncoder() {
	if C.agov_avc_create(0, 240, 1500000) != nil || C.agov_avc_create(320, -1, 1500000) != nil || C.agov_avc_create(320, 240, 0) != nil {
		panic("invalid encoder configuration accepted")
	}
	pixels := make([]byte, 320*240*4)
	p := (*C.uint8_t)(unsafe.Pointer(&pixels[0]))
	for i := 0; i < 20; i++ {
		s := C.agov_avc_create(320, 240, 1500000)
		if s == nil {
			panic("lifecycle encoder creation failed")
		}
		if C.agov_avc_frame(s, p, 0, 320, 240, 0, 1) == 0 || C.agov_avc_frame(s, p, 320*4, 319, 240, 0, 1) == 0 || C.agov_avc_frame(nil, p, 320*4, 320, 240, 0, 1) == 0 {
			C.agov_avc_finish(s)
			panic("invalid frame accepted")
		}
		if status := C.agov_avc_frame(s, p, 320*4, 320, 240, 0, 1); status != 0 {
			C.agov_avc_finish(s)
			panic(fmt.Sprintf("valid frame after rejected input failed: %d", status))
		}
		if status := C.agov_avc_finish(s); status != 0 {
			panic(fmt.Sprintf("lifecycle drain failed: %d", status))
		}
	}
	fmt.Println("[ENCODER-CHECK] invalid configuration, short stride, wrong dimensions, nil session and 20 create/encode/drain cycles PASS")
}
