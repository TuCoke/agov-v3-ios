package main

/*
#include <sys/resource.h>
static double cv_cpu(void){struct rusage r;getrusage(RUSAGE_SELF,&r);return r.ru_utime.tv_sec+r.ru_utime.tv_usec/1e6+r.ru_stime.tv_sec+r.ru_stime.tv_usec/1e6;}
*/
import "C"
import (
	"context"
	"encoding/json"
	"fmt"
	"gomaton.dev/sdk/internal/stream"
	"runtime"
	"sync"
	"time"
)

func captureVideo(id, w, h int) error {
	for round := 1; round <= 3; round++ {
		var mu sync.Mutex
		var packets [][]byte
		var before, after runtime.MemStats
		runtime.GC()
		runtime.ReadMemStats(&before)
		cpu := float64(C.cv_cpu())
		start := time.Now()
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		err := stream.CapturePackets(ctx, stream.Config{DisplayID: id, FPS: 15, Bitrate: 1500000}, func(b []byte) error {
			mu.Lock()
			packets = append(packets, append([]byte(nil), b...))
			mu.Unlock()
			return nil
		})
		cancel()
		runtime.ReadMemStats(&after)
		if err != context.DeadlineExceeded {
			return fmt.Errorf("Calculator native encoding: %w", err)
		}
		if len(packets) < 60 {
			return fmt.Errorf("Calculator insufficient video packets %d", len(packets))
		}
		fmt.Printf("[CALCULATOR-VIDEO] round=%d packets=%d CPUSeconds=%.6f wall=%s allocMiB=%.3f GC=%d\n", round, len(packets), float64(C.cv_cpu())-cpu, time.Since(start), float64(after.TotalAlloc-before.TotalAlloc)/(1<<20), after.NumGC-before.NumGC)
		raw, _ := json.Marshal(struct {
			Phase         string
			Width, Height int
			Packets       [][]byte
		}{fmt.Sprintf("calculator-%d", round), w, h, packets})
		fmt.Println("[PIPELINE-STREAM]", string(raw))
	}
	return nil
}
