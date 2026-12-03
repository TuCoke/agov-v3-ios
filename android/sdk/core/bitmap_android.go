package core

import (
	"image"
	"sync"
	"unsafe"

	"gomaton.dev/sdk/internal/frame"
	"gomaton.dev/sdk/internal/framebuffer"
)

type LockManager struct{ locks sync.Map }

func (m *LockManager) Lock(displayId int) {
	lock, _ := m.locks.LoadOrStore(displayId, new(sync.Mutex))
	lock.(*sync.Mutex).Lock()
}
func (m *LockManager) Unlock(displayId int) {
	lock, _ := m.locks.Load(displayId)
	lock.(*sync.Mutex).Unlock()
}

var Mutex = &LockManager{}
var Capimg = make(map[int]*image.NRGBA)
var bitmaps struct {
	sync.RWMutex
	initialized    bool
	active         bool
	image, virtual func(*image.NRGBA, int)
}

func GetCapimg(displayId int) *image.NRGBA {
	bitmaps.RLock()
	defer bitmaps.RUnlock()
	return Capimg[displayId]
}
func publish(img *image.NRGBA, id int) {
	Mutex.Lock(id)
	bitmaps.Lock()
	Capimg[id] = img
	cb, virtual := bitmaps.image, bitmaps.virtual
	bitmaps.Unlock()
	Mutex.Unlock(id)
	if id > 0 && virtual != nil {
		virtual(img, id)
	}
	if cb != nil {
		cb(img, id)
	}
}
func WriteBitmap(displayId, width, height int, pixels unsafe.Pointer, length int) {
	if pixels == nil || length <= 0 || framebuffer.SourceSize(width, height, width*4) != length {
		return
	}
	data := append([]byte(nil), unsafe.Slice((*byte)(pixels), length)...)
	publish(&image.NRGBA{Pix: data, Stride: width * 4, Rect: image.Rect(0, 0, width, height)}, displayId)
}

// updateSampling runs with bitmaps locked. The sampler invokes publish asynchronously.
func updateSampling() {
	if bitmaps.active && (bitmaps.initialized || bitmaps.image != nil || bitmaps.virtual != nil) {
		frame.SetCoreCallback(publish)
	} else {
		frame.SetCoreCallback(nil)
	}
}
func ImagesInit() {
	bitmaps.Lock()
	defer bitmaps.Unlock()
	bitmaps.initialized = true
	bitmaps.active = true
	updateSampling()
}
func SetProcessState(state int) {
	bitmaps.Lock()
	defer bitmaps.Unlock()
	bitmaps.active = state == 1
	updateSampling()
}
func ImagesSetCallback(cb func(*image.NRGBA, int)) {
	bitmaps.Lock()
	defer bitmaps.Unlock()
	bitmaps.image = cb
	if cb != nil {
		bitmaps.active = true
	}
	updateSampling()
}
func VdisplayImagesSetCallback(cb func(*image.NRGBA, int)) {
	bitmaps.Lock()
	defer bitmaps.Unlock()
	bitmaps.virtual = cb
	if cb != nil {
		bitmaps.active = true
	}
	updateSampling()
}
