// Code generated from Android ARM64 Go export data. DO NOT EDIT.
package imgui

import pkg2 "image/color"
import pkg1 "unsafe"

type Color struct {
	FieldValue Vec4 ""
}

func (*Color) FromC(colAny pkg1.Pointer) *Color                 { panic("Android SDK") }
func (Color) ToC() _Ctype_ImColor                               { panic("Android SDK") }
func (Color) Pack() uint32                                      { panic("Android SDK") }
func (Color) Color() pkg2.Color                                 { panic("Android SDK") }
func NewColor(r float32, g float32, b float32, a float32) Color { panic("Android SDK") }
func NewColorFromColor(c pkg2.Color) Color                      { panic("Android SDK") }
func NewColorFromPacked(v uint32) Color                         { panic("Android SDK") }
func NewVec2(x float32, y float32) Vec2                         { panic("Android SDK") }
func NewVec4(r float32, g float32, b float32, a float32) Vec4   { panic("Android SDK") }

type Rect struct {
	Min Vec2 ""
	Max Vec2 ""
}

func (*Rect) FromC(rectAny pkg1.Pointer) *Rect { panic("Android SDK") }
func (*Rect) ToC() _Ctype_ImRect               { panic("Android SDK") }

type Vec2 struct {
	X float32 ""
	Y float32 ""
}

func (*Vec2) FromC(vec2Any pkg1.Pointer) *Vec2 { panic("Android SDK") }
func (Vec2) ToC() _Ctype_ImVec2                { panic("Android SDK") }

type Vec4 struct {
	X float32 ""
	Y float32 ""
	Z float32 ""
	W float32 ""
}

func (*Vec4) FromC(vec4Any pkg1.Pointer) *Vec4 { panic("Android SDK") }
func (Vec4) ToC() _Ctype_ImVec4                { panic("Android SDK") }

type Wchar uint32
