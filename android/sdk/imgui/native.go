//go:build android

package imgui

import (
	"errors"
	"gomaton.dev/sdk/internal/pixelbuffer"
	"image"
	"runtime"
	"sync/atomic"
	"time"
)

type Vec2 struct{ X, Y float32 }

func NewVec2(x, y float32) Vec2 { return Vec2{x, y} }

type TextureID uint64
type Texture struct {
	ID            TextureRef
	Width, Height int
}

type renderBackend struct {
	init         func(int, int) bool
	close        func()
	thread       func() int64
	start        func(float32)
	finish       func()
	begin        func(string, *bool, WindowFlags) bool
	end          func()
	text         func(string)
	button       func(string, Vec2) bool
	separator    func()
	sameLine     func()
	nextSize     func(Vec2)
	check        func(string, *bool) bool
	pointer      func(float32, float32, bool)
	texture      func([]byte, int, int) TextureID
	delete       func(TextureID)
	image        func(TextureID, Vec2)
	pixels       func([]byte) bool
	frameVersion func() uint64
}

var backend renderBackend
var owner atomic.Int64
var stop atomic.Bool
var running, drawing bool
var generation uint64
var width, height int

const defaultWidth, defaultHeight = 800, 480

// Init creates a native offscreen surface owned by the calling goroutine.
func Init() error { return InitOffscreen(defaultWidth, defaultHeight) }

func InitOffscreen(w, h int) error {
	if w <= 0 || h <= 0 || w > 4096 || h > 4096 {
		return errors.New("imgui: invalid surface dimensions")
	}
	if backend.init == nil {
		return errors.New("imgui: native Android renderer unavailable")
	}
	runtime.LockOSThread()
	id := backend.thread()
	if !owner.CompareAndSwap(0, id) {
		runtime.UnlockOSThread()
		return errors.New("imgui: renderer already initialized")
	}
	if !backend.init(w, h) {
		owner.Store(0)
		runtime.UnlockOSThread()
		return errors.New("imgui: cannot initialize libagov_script_imgui.so or EGL/GLES3")
	}
	width, height = w, h
	generation++
	stop.Store(false)
	return nil
}

func active() bool {
	id := owner.Load()
	return id != 0 && backend.thread() != 0 && backend.thread() == id
}

// Run calls loop once per rendered frame until Close is requested.
func Run(loop func()) {
	if !active() || running || drawing {
		return
	}
	if runHosted(loop) {
		return
	}
	running = true
	defer func() {
		running = false
		if stop.Load() {
			Close()
		}
	}()
	ticker := time.NewTicker(time.Second / 60)
	defer ticker.Stop()
	last := time.Now().Add(-time.Second / 60)
	for !stop.Load() {
		now := time.Now()
		render(loop, float32(now.Sub(last).Seconds()))
		last = now
		if !stop.Load() {
			<-ticker.C
		}
	}
}

// RenderFrame draws one frame. Call it on the goroutine that called Init.
func RenderFrame(loop func()) bool { return render(loop, 1.0/60) }

func render(loop func(), delta float32) bool {
	if !active() || drawing || stop.Load() {
		return false
	}
	drawing = true
	defer func() {
		drawing = false
		if stop.Load() && !running {
			Close()
		}
	}()
	backend.start(delta)
	defer backend.finish()
	if loop != nil {
		loop()
	}
	vdisplayOverlays.draw()
	consoleOverlays.draw()
	hudOverlays.draw()
	return true
}

// Close requests shutdown. The render owner releases the EGL surface.
func Close() {
	if owner.Load() == 0 {
		return
	}
	stop.Store(true)
	if !active() || running || drawing {
		return
	}
	backend.close()
	owner.Store(0)
	runtime.UnlockOSThread()
}

func Begin(name string) bool { return BeginV(name, nil, 0) }
func BeginV(name string, open *bool, flags WindowFlags) bool {
	return active() && drawing && backend.begin(name, open, flags)
}
func End() {
	if active() && drawing {
		backend.end()
	}
}
func Text(text string) {
	if active() && drawing {
		backend.text(text)
	}
}
func Button(label string) bool             { return ButtonV(label, Vec2{}) }
func ButtonV(label string, size Vec2) bool { return active() && drawing && backend.button(label, size) }
func TextUnformatted(text string)          { Text(text) }
func Separator() {
	if active() && drawing {
		backend.separator()
	}
}
func SameLine() {
	if active() && drawing {
		backend.sameLine()
	}
}
func SetNextWindowSize(size Vec2) {
	if active() && drawing {
		backend.nextSize(size)
	}
}
func Checkbox(label string, v *bool) bool {
	return active() && drawing && v != nil && backend.check(label, v)
}

// Pointer feeds the offscreen surface's touch position before drawing a frame.
func Pointer(x, y float32, down bool) {
	if active() {
		backend.pointer(x, y, down)
	}
}

func CreateTextureNrgba(img *image.NRGBA) *Texture {
	if !active() || img == nil || img.Bounds().Empty() {
		return nil
	}
	w, h := img.Bounds().Dx(), img.Bounds().Dy()
	if w > 4096 || h > 4096 {
		return nil
	}
	packed := pixelbuffer.Packed(img)
	if packed == nil {
		return nil
	}
	id := backend.texture(packed, w, h)
	runtime.KeepAlive(img)
	if id == 0 {
		return nil
	}
	return &Texture{ID: newScriptTexture(id, generation), Width: w, Height: h}
}
func (t *Texture) Delete() {
	if t != nil && active() && t.ID.id != 0 && t.ID.generation == generation {
		backend.delete(t.ID.id)
		t.ID = TextureRef{}
	}
}
func Image(ref TextureRef, size Vec2) {
	if active() && drawing && (ref.generation == 0 || ref.generation == generation) {
		backend.image(ref.TexID(), size)
	}
}

// ReadFrame returns a copy of the rendered offscreen frame with a top-left origin.
func ReadFrame() *image.NRGBA {
	if !active() || drawing {
		return nil
	}
	img := image.NewNRGBA(image.Rect(0, 0, width, height))
	if !backend.pixels(img.Pix) {
		return nil
	}
	row := make([]byte, img.Stride)
	for y := 0; y < height/2; y++ {
		a, b := y*img.Stride, (height-1-y)*img.Stride
		copy(row, img.Pix[a:a+img.Stride])
		copy(img.Pix[a:a+img.Stride], img.Pix[b:b+img.Stride])
		copy(img.Pix[b:b+img.Stride], row)
	}
	return img
}
