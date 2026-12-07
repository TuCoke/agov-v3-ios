package frame

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestConcurrentRGBReadersShareOneCapture(t *testing.T) {
	var c rgbFrameCache
	var calls atomic.Int32
	stamp := time.Now()
	start := make(chan struct{})
	var wg sync.WaitGroup
	for range 16 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			pixels, w, h, err := c.read(func() time.Time { return stamp }, func() bool { return true }, func() (*image.NRGBA, error) {
				calls.Add(1)
				return image.NewNRGBA(image.Rect(0, 0, 3, 2)), nil
			})
			if err != nil || len(pixels) != 18 || w != 3 || h != 2 {
				t.Errorf("bad shared frame: %dx%d, %v", w, h, err)
			}
		}()
	}
	close(start)
	wg.Wait()
	if calls.Load() != 1 {
		t.Fatalf("captured %d times for one concurrent batch", calls.Load())
	}
}

func TestInputInvalidatesPendingFrameWithoutWaiting(t *testing.T) {
	var c rgbFrameCache
	entered, resume, done := make(chan struct{}), make(chan struct{}), make(chan error, 1)
	go func() {
		_, _, _, err := c.read(time.Now, func() bool { return true }, func() (*image.NRGBA, error) {
			close(entered)
			<-resume
			return image.NewNRGBA(image.Rect(0, 0, 2, 2)), nil
		})
		done <- err
	}()
	<-entered
	invalidated := make(chan struct{})
	go func() { c.invalidate(); close(invalidated) }()
	select {
	case <-invalidated:
	case <-time.After(time.Second):
		close(resume)
		t.Fatal("input waited for screenshot")
	}
	close(resume)
	if err := <-done; err == nil {
		t.Fatal("published a frame captured before input")
	}
}

func TestRGBReuseExpiresFromCaptureNotReads(t *testing.T) {
	var c rgbFrameCache
	stamp := time.Now()
	calls := 0
	now := func() time.Time { return stamp }
	valid := func() bool { return true }
	capture := func() (*image.NRGBA, error) {
		calls++
		im := image.NewNRGBA(image.Rect(0, 0, 2, 1))
		im.SetNRGBA(0, 0, color.NRGBA{R: uint8(calls), A: 255})
		return im, nil
	}
	first, _, _, err := c.read(now, valid, capture)
	if err != nil {
		t.Fatal(err)
	}
	stamp = stamp.Add(14 * time.Millisecond)
	_, _, _, err = c.read(now, valid, capture)
	if err != nil || calls != 1 {
		t.Fatal("cache miss within reuse window")
	}
	stamp = stamp.Add(time.Millisecond)
	second, _, _, err := c.read(now, valid, capture)
	if err != nil || calls != 2 || second[0] != 2 || first[0] != 1 {
		t.Fatal("read extended expiry or old storage overwritten")
	}
}

func TestRGBFailureInvalidatesAndRetiredCaptureCannotPublish(t *testing.T) {
	var c rgbFrameCache
	stamp := time.Now()
	alive := atomic.Bool{}
	alive.Store(true)
	now := func() time.Time { return stamp }
	_, _, _, err := c.read(now, alive.Load, func() (*image.NRGBA, error) { alive.Store(false); return image.NewNRGBA(image.Rect(0, 0, 2, 2)), nil })
	if err == nil || c.pixels != nil {
		t.Fatal("retired frame published")
	}
	alive.Store(true)
	capture := func() (*image.NRGBA, error) { return image.NewNRGBA(image.Rect(0, 0, 2, 2)), nil }
	c.read(now, alive.Load, capture)
	stamp = stamp.Add(16 * time.Millisecond)
	got, _, _, err := c.read(now, alive.Load, func() (*image.NRGBA, error) { return nil, errors.New("capture failed") })
	if err == nil || got != nil || c.pixels != nil {
		t.Fatal("failed capture returned stale pixels")
	}
}

func TestRGBPreservesSubimageStrideAndOwnsPixels(t *testing.T) {
	var c rgbFrameCache
	parent := image.NewNRGBA(image.Rect(0, 0, 4, 3))
	parent.SetNRGBA(1, 1, color.NRGBA{R: 10, G: 20, B: 30, A: 255})
	src := parent.SubImage(image.Rect(1, 1, 3, 3)).(*image.NRGBA)
	got, w, h, err := c.read(time.Now, func() bool { return true }, func() (*image.NRGBA, error) { return src, nil })
	if err != nil || w != 2 || h != 2 || !bytes.Equal(got[:3], []byte{10, 20, 30}) {
		t.Fatalf("%v %dx%d %v", got, w, h, err)
	}
	src.SetNRGBA(1, 1, color.NRGBA{R: 99})
	if got[0] != 10 {
		t.Fatal("producer image aliases cached RGB")
	}
}

func TestRGBRejectsMalformedPixelStorage(t *testing.T) {
	var c rgbFrameCache
	_, _, _, err := c.read(time.Now, func() bool { return true }, func() (*image.NRGBA, error) {
		return &image.NRGBA{Rect: image.Rect(0, 0, 3, 2), Stride: 12, Pix: []byte{0}}, nil
	})
	if err == nil {
		t.Fatal("invalid frame accepted")
	}
}

func BenchmarkRGBCacheHit(b *testing.B) {
	var c rgbFrameCache
	stamp := time.Now()
	now := func() time.Time { return stamp }
	valid := func() bool { return true }
	capture := func() (*image.NRGBA, error) { return image.NewNRGBA(image.Rect(0, 0, 1080, 2400)), nil }
	c.read(now, valid, capture)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		c.read(now, valid, capture)
	}
}

func BenchmarkRGBFreshConversion(b *testing.B) {
	src := image.NewNRGBA(image.Rect(0, 0, 1080, 2400))
	valid := func() bool { return true }
	capture := func() (*image.NRGBA, error) { return src, nil }
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		var c rgbFrameCache
		c.read(time.Now, valid, capture)
	}
}
