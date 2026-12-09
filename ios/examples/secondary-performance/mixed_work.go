package main

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"gomaton.dev/sdk/app"
	"gomaton.dev/sdk/images"
	"gomaton.dev/sdk/internal/frameview"
	"gomaton.dev/sdk/internal/stream"
	"gomaton.dev/sdk/internal/workbudget"
	"gomaton.dev/sdk/ppocr"
	"gomaton.dev/sdk/vdisplay"
	"gomaton.dev/sdk/yolo"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"sync"
	"sync/atomic"
	"time"
)

func mixedWork() {
	dir, err := os.MkdirTemp("", "agov-mixed-")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)
	p, b, l := filepath.Join(dir, "fixture.param"), filepath.Join(dir, "fixture.bin"), filepath.Join(dir, "fixture.labels")
	if err = os.WriteFile(p, []byte("7767517\n3 2\nInput images 0 1 images\nSplit consume 1 0 images\nMemoryData expected 0 1 output 0=65 1=8400\n"), 0600); err != nil {
		panic(err)
	}
	weights := make([]byte, 8400*65*4)
	for row := 0; row < 8400; row++ {
		score := float32(-16)
		if row == 3200 {
			score = 16
		}
		binary.LittleEndian.PutUint32(weights[(row*65+64)*4:], math.Float32bits(score))
	}
	if err = os.WriteFile(b, weights, 0600); err != nil {
		panic(err)
	}
	if err = os.WriteFile(l, []byte("fixture\n"), 0600); err != nil {
		panic(err)
	}
	ocr := []*ppocr.Ppocr{ppocr.New("v2"), ppocr.New("v5")}
	for _, o := range ocr {
		if o == nil {
			panic("OCR model unavailable")
		}
		defer o.Close()
	}
	model := yolo.New("v8", 1, p, b, l)
	if model == nil {
		panic("YOLO fixture load")
	}
	defer model.Close()
	screens := make([]*vdisplay.Vdisplay, 0, 3)
	defer func() {
		for _, v := range screens {
			v.Destroy()
		}
	}()
	for i := 0; i < 3; i++ {
		v := vdisplay.Create(720, 1280, 320)
		if v == nil {
			panic("mixed create")
		}
		screens = append(screens, v)
		if !v.LaunchApp(app.SelfPackage()) {
			panic("mixed launch")
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 6*time.Second)
	defer cancel()
	var packets atomic.Int64
	done := make(chan error, 1)
	go func() {
		done <- stream.CapturePackets(ctx, stream.Config{DisplayID: screens[0].GetDisplayId(), FPS: 15, Bitrate: 1500000}, func([]byte) error { packets.Add(1); return nil })
	}()
	var wg sync.WaitGroup
	errors := make(chan error, 3)
	start := time.Now()
	before := frameview.Reads()
	for _, v := range screens {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for round := 0; round < 3; round++ {
				public := images.CaptureScreen(20, 20, 220, 220, id)
				if public == nil {
					errors <- fmt.Errorf("mixed screenshot %d", id)
					return
				}
				hash := sha256.Sum256(public.Pix)
				for _, o := range ocr {
					want := o.OcrFromImage(public, "")
					got := o.Ocr(20, 20, 220, 220, "", id)
					if !reflect.DeepEqual(want, got) {
						errors <- fmt.Errorf("OCR borrowed ROI mismatch display %d", id)
						return
					}
				}
				got := model.Detect(20, 20, 220, 220, id)
				if len(got) != 1 || got[0].Label != "fixture" || got[0].Score < .9 {
					errors <- fmt.Errorf("YOLO ROI result %+v", got)
					return
				}
				if hash != sha256.Sum256(public.Pix) {
					errors <- fmt.Errorf("recognition modified public pixels")
					return
				}
				pixel := public.NRGBAAt(0, 0)
				if pixel.R != 255 || pixel.G != 0 || pixel.B != 0 {
					errors <- fmt.Errorf("wrong display pixels: %v", pixel)
					return
				}
			}
		}(v.GetDisplayId())
	}
	wg.Wait()
	close(errors)
	for err := range errors {
		if err != nil {
			cancel()
			<-done
			panic(err)
		}
	}
	err = <-done
	if err != context.DeadlineExceeded {
		panic(fmt.Sprintf("mixed video: %v", err))
	}
	a, peak, limit := workbudget.Stats()
	if packets.Load() < 15 || a != 0 || peak > int64(limit) {
		panic("mixed progress/budget failed")
	}
	fmt.Printf("[MIXED-PASS] screens=3 rounds=3 OCR=v2/v5 ROI reference equal, YOLO known box, public pixels immutable; videoPackets=%d borrowedReads=%d peakJobs=%d limit=%d wall=%s\n", packets.Load(), frameview.Reads()-before, peak, limit, time.Since(start))
}
