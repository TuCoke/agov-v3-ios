package imgui

/*
#include "includes/cimgui_ios.h"
*/
import "C"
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

	texID := C.cimgui_ios_create_texture(
		unsafe.Pointer(&pix[0]),
		C.int(width), C.int(height),
		C.int(C.CIMGUI_IOS_TEXTURE_RGBA),
	)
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
		C.cimgui_ios_delete_texture(C.uint64_t(t.ID.TexID()))
	}
}
