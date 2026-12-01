package imgui

import (
	"unsafe"
)

func (io IO) SetMouseButtonDown(i int, down bool) {}

func (io IO) AddMouseWheelDelta(horizontal, vertical float32) {}

func (d DrawData) CommandLists() []DrawList { var r0 []DrawList; return r0 }

func (d DrawList) GetVertexBuffer() (unsafe.Pointer, int) {
	var r0 unsafe.Pointer
	var r1 int
	return r0, r1
}

func (d DrawList) GetIndexBuffer() (unsafe.Pointer, int) {
	var r0 unsafe.Pointer
	var r1 int
	return r0, r1
}

func (d DrawList) Commands() []DrawCmd { var r0 []DrawCmd; return r0 }

func (d DrawCmd) HasUserCallback() bool { var r0 bool; return r0 }

func (d DrawCmd) CallUserCallback(list DrawList) {}

func (fa FontGlyphRangesBuilder) BuildRanges(ranges GlyphRange) {}
