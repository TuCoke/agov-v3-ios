package imgui

func VertexBufferLayout() (entrySize int, posOffset int, uvOffset int, colOffset int) { return }

func IndexBufferLayout() (entrySize int) { return }

type GlyphRange uintptr

func NewGlyphRange() GlyphRange { var r0 GlyphRange; return r0 }

func (gr GlyphRange) Handle() *imguiNative_ImVector_ImWchar {
	var r0 *imguiNative_ImVector_ImWchar
	return r0
}

func (gr GlyphRange) Destroy() {}

func (gr GlyphRange) Data() *Wchar { var r0 *Wchar; return r0 }

func (fa FontAtlas) FontCount() int { var r0 int; return r0 }

type imguiNative_ImVector_ImWchar struct{}
