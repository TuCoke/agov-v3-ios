package imgui

import (
	"image"
	"unsafe"
)

type Texture struct {
	ID     TextureRef
	Width  int
	Height int
}

func CreateTextureNrgba(img *image.NRGBA) *Texture {
	if img == nil {
		return nil
	}

	pix := img.Pix
	if len(pix) == 0 {
		return nil
	}

	width := img.Bounds().Dx()
	height := img.Bounds().Dy()
	if width <= 0 || height <= 0 {
		return nil
	}

	texID := platformCreateTexture(unsafe.Pointer(&pix[0]), width, height)
	if texID == 0 {
		return nil
	}

	tid := TextureID(texID)
	return &Texture{
		ID:     *NewTextureRefTextureID(tid),
		Width:  width,
		Height: height,
	}
}

func (t *Texture) Delete() {
	if t != nil {
		platformDeleteTexture(t.ID.TexID())
	}
}
