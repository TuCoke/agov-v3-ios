//go:build ios

package core

import (
	"bytes"
	"image"
	"image/color"
	"sync"
	"time"
)

type screenCapture struct {
	img        *image.NRGBA // Immutable after publication; never exposed to callers.
	fallback   *image.NRGBA // Requested media reply, not yet published by screenImage.
	main       MainScreenState
	capturedAt time.Time // Successful capture completion; cache reads never extend this window.
}

const captureReuseWindow = 15 * time.Millisecond

var (
	capImages = make(map[int]*screenCapture)
	capMu     sync.RWMutex
)

// ImagesInit 注册图像失效通知和按需回退图像接收器。
func ImagesInit() {
	RawFrameSetSink(receiveFrame)
}

// Native delivery is used only for lifecycle events and explicitly requested
// host fallback images. It never takes the per-display acquisition lock held by the requester.
func receiveFrame(src []byte, width, height, stride, displayId int) func() {
	if displayId < 0 {
		return nil
	}
	capMu.Lock()
	if src == nil || width <= 0 || height <= 0 {
		delete(capImages, displayId)
		capMu.Unlock()
		return nil
	}
	if width > len(src)/4 || stride < width*4 || height > len(src)/stride {
		capMu.Unlock()
		return nil
	}
	capture := capImages[displayId]
	if capture == nil {
		capture = &screenCapture{}
		capImages[displayId] = capture
	}
	capMu.Unlock()
	return func() {
		img := image.NewNRGBA(image.Rect(0, 0, width, height))
		for row := 0; row < height; row++ {
			copy(img.Pix[row*img.Stride:(row+1)*img.Stride], src[row*stride:row*stride+img.Stride])
		}
		capMu.Lock()
		if capImages[displayId] == capture {
			capture.fallback = img
		}
		capMu.Unlock()
	}
}

// screenImage acquires one consistent frame per operation. Consumers must only
// read it; subsequent updates replace storage instead of overwriting old pixels.
func screenImage(displayId int) *image.NRGBA {
	if displayId < 0 {
		return nil
	}
	Mutex.Lock(displayId)
	defer Mutex.Unlock(displayId)
	var retired <-chan struct{}
	if displayId > 0 {
		retired = RawFrameGeneration(displayId)
		if retired == nil {
			return nil
		}
	}
	capMu.Lock()
	capture := capImages[displayId]
	if capture == nil {
		capture = &screenCapture{}
		capImages[displayId] = capture
	}
	previous, key := capture.img, capture.main
	// This local fast path does not query native dirty state or remote metadata.
	// Invalidation still wins; each display owns its own completion timestamp.
	select {
	case <-retired:
		delete(capImages, displayId)
		capMu.Unlock()
		return nil
	default:
	}
	if previous != nil && !capture.capturedAt.IsZero() && time.Since(capture.capturedAt) < captureReuseWindow {
		capMu.Unlock()
		return previous
	}
	capMu.Unlock()

	var img *image.NRGBA
	var state MainScreenState
	var err error
	if displayId == 0 {
		state = MainCaptureState()
		if state.Ready && state.HasDirty && previous != nil && key.HasDirty &&
			state.Dirty == key.Dirty && state.Epoch == key.Epoch && state.Geometry == key.Geometry {
			capMu.RLock()
			current := capImages[0] == capture
			capMu.RUnlock()
			if current {
				return previous
			}
			return nil
		}
		var m MainCaptureInfo
		img, m, err = CaptureMainScreen()
		// Never bind a post-render dirty count to these pixels. If state changes
		// during render, the next request will conservatively render again.
		state.HasDirty = state.Ready && state.HasDirty && state.Geometry == [4]int{m.Width, m.Height, m.Stride, m.Rotation / 90}
	} else {
		var m VirtualCaptureInfo
		img, m, err = CaptureVirtualScreen(displayId)
		if err != nil && m.Status == -1 && m.HasSource {
			LogE("AutoGoImages", "direct source capture unsupported; requesting host snapshot fallback")
			capMu.Lock()
			capture.fallback = nil
			capMu.Unlock()
			if VdisplayCaptureNow(displayId) {
				capMu.Lock()
				if capImages[displayId] == capture {
					img = capture.fallback
					capture.fallback = nil
				}
				capMu.Unlock()
				if img != nil {
					err = nil
				}
			}
		}
	}
	// Compare immutable pixels outside the shared metadata lock so other displays
	// can read their cache or publish while this display checks a large frame.
	changed := img != nil && (previous == nil || previous.Rect != img.Rect || !bytes.Equal(previous.Pix, img.Pix))
	if img != nil && !changed {
		img = previous
	}
	capMu.Lock()
	defer capMu.Unlock()
	if capImages[displayId] != capture {
		return nil
	}
	select {
	case <-retired:
		delete(capImages, displayId)
		return nil
	default:
	}
	if err != nil || img == nil {
		delete(capImages, displayId)
		if err != nil {
			LogE("AutoGoImages", err.Error())
		}
		return nil
	}
	capture.img, capture.main, capture.fallback = img, state, nil
	capture.capturedAt = time.Now()
	return img
}

// ScreenSnapshot 返回独立像素副本，不向调用者暴露内部缓存。
func ScreenSnapshot(x1, y1, x2, y2, id int) *image.NRGBA {
	capimg := screenImage(id)
	if capimg == nil {
		return nil
	}
	width1 := capimg.Rect.Dx()
	height1 := capimg.Rect.Dy()
	if x2 == 0 || x2 > width1 {
		x2 = width1
	}
	if y2 == 0 || y2 > height1 {
		y2 = height1
	}

	if x1 < 0 || y1 < 0 || x2 > width1 || y2 > height1 || x1 >= x2 || y1 >= y2 {
		return nil
	}

	if x1 == 0 && y1 == 0 && x2 == width1 && y2 == height1 {
		img := image.NewNRGBA(capimg.Rect)
		copy(img.Pix, capimg.Pix)
		return img
	}
	width2 := x2 - x1
	height2 := y2 - y1
	img := image.NewNRGBA(image.Rect(0, 0, width2, height2))
	for y := 0; y < height2; y++ {
		srcOffset := (y1+y)*capimg.Stride + x1*4
		destOffset := y * img.Stride
		copy(img.Pix[destOffset:], capimg.Pix[srcOffset:srcOffset+width2*4])
	}
	return img
}

// ReadScreenColors 在同一帧读取所有采样点，不复制整张图片。
func ReadScreenColors(id int, points []image.Point, dst []color.NRGBA) bool {
	if len(points) != len(dst) {
		return false
	}
	src := screenImage(id)
	if src == nil {
		return false
	}
	for i, p := range points {
		dst[i] = src.NRGBAAt(p.X, p.Y)
	}
	return true
}
