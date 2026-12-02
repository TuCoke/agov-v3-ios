//go:build android && (!android || !cgo)

package imgui

type TextureRef struct {
	id         TextureID
	generation uint64
}

func (t TextureRef) TexID() TextureID { return t.id }

func newScriptTexture(id TextureID, gen uint64) TextureRef { return TextureRef{id, gen} }
