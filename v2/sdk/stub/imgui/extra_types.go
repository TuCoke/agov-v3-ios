package imgui

import (
	"image/color"
	"unsafe"
)

type (
	Wchar imguiNative_uint
)

func (i *Vec2) FromC(vec2Any unsafe.Pointer) *Vec2 { var r0 *Vec2; return r0 }

func (i Vec2) ToC() imguiNative_ImVec2 { var r0 imguiNative_ImVec2; return r0 }

type Vec4 struct {
	X float32
	Y float32
	Z float32
	W float32
}

func NewVec4(r, g, b, a float32) Vec4 { var r0 Vec4; return r0 }

func (i *Vec4) FromC(vec4Any unsafe.Pointer) *Vec4 { var r0 *Vec4; return r0 }

func (i Vec4) ToC() imguiNative_ImVec4 { var r0 imguiNative_ImVec4; return r0 }

type Color struct {
	FieldValue Vec4
}

func NewColor(r, g, b, a float32) Color { var r0 Color; return r0 }

func NewColorFromPacked(v uint32) Color { var r0 Color; return r0 }

func NewColorFromColor(c color.Color) Color { var r0 Color; return r0 }

func (i *Color) FromC(colAny unsafe.Pointer) *Color { var r0 *Color; return r0 }

func (i Color) ToC() imguiNative_ImColor { var r0 imguiNative_ImColor; return r0 }

func (i Color) Pack() uint32 { var r0 uint32; return r0 }

func (i Color) Color() color.Color { var r0 color.Color; return r0 }

type Rect struct {
	Min Vec2
	Max Vec2
}

func (i *Rect) FromC(rectAny unsafe.Pointer) *Rect { var r0 *Rect; return r0 }

func (r *Rect) ToC() imguiNative_ImRect { var r0 imguiNative_ImRect; return r0 }

type imguiNative_uint uint32

type imguiNative_ImVec2 struct{}

type imguiNative_ImVec4 struct{}

type imguiNative_ImColor struct{}

type imguiNative_ImRect struct{}
