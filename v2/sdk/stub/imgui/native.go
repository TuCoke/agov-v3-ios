package imgui

import (
	"image"

	"sync/atomic"
)

type Vec2 struct{ X, Y float32 }

func NewVec2(x, y float32) Vec2 { var r0 Vec2; return r0 }

type TextureID uint64
type Texture struct {
	ID            TextureRef
	Width, Height int
}

type renderBackend struct {
	init      func(int, int) bool
	close     func()
	thread    func() int64
	start     func(float32)
	finish    func()
	begin     func(string, *bool, WindowFlags) bool
	end       func()
	text      func(string)
	button    func(string, Vec2) bool
	separator func()
	sameLine  func()
	nextSize  func(Vec2)
	check     func(string, *bool) bool
	pointer   func(float32, float32, bool)
	texture   func([]byte, int, int) TextureID
	delete    func(TextureID)
	image     func(TextureID, Vec2)
	pixels    func([]byte) bool
}

var backend renderBackend
var owner atomic.Int64
var stop atomic.Bool
var running, drawing bool
var generation uint64
var width, height int

const defaultWidth, defaultHeight = 800, 480

// Init creates a native offscreen surface owned by the calling goroutine.
func Init() error { var r0 error; return r0 }

func InitOffscreen(w, h int) error { var r0 error; return r0 }

// Run calls loop once per rendered frame until Close is requested.
func Run(loop func()) {}

// RenderFrame draws one frame. Call it on the goroutine that called Init.
func RenderFrame(loop func()) bool { var r0 bool; return r0 }

// Close requests shutdown. The render owner releases the EGL surface.
func Close() {}

func Begin(name string) bool                                 { var r0 bool; return r0 }
func BeginV(name string, open *bool, flags WindowFlags) bool { var r0 bool; return r0 }

func End() {}

func Text(text string) {}

func Button(label string) bool             { var r0 bool; return r0 }
func ButtonV(label string, size Vec2) bool { var r0 bool; return r0 }
func TextUnformatted(text string)          {}
func Separator()                           {}

func SameLine() {}

func SetNextWindowSize(size Vec2) {}

func Checkbox(label string, v *bool) bool { var r0 bool; return r0 }

// Pointer feeds the offscreen surface's touch position before drawing a frame.
func Pointer(x, y float32, down bool) {}

func CreateTextureNrgba(img *image.NRGBA) *Texture { var r0 *Texture; return r0 }

func (t *Texture) Delete() {}

func Image(ref TextureRef, size Vec2) {}

// ReadFrame returns a copy of the rendered offscreen frame with a top-left origin.
func ReadFrame() *image.NRGBA { var r0 *image.NRGBA; return r0 }
