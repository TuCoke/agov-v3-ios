//go:build ios

package imgui

/*
#include "includes/cimgui_ios.h"
#include "includes/cimgui.h"
*/
import "C"
import (
	"gomaton.dev/sdk/internal/framebuffer"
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
	if width <= 0 || height <= 0 || width > 2147483647 || height > 2147483647 {
		return nil
	}

	size := framebuffer.SourceSize(width, height, img.Stride)
	if size == 0 || len(pix) < size {
		return nil
	}
	if img.Stride != width*4 {
		pix = framebuffer.Pack(pix, width, height, img.Stride)
	}
	texID := C.cimgui_ios_create_texture(
		unsafe.Pointer(&pix[0]),
		C.int(width), C.int(height),
		C.int(C.CIMGUI_IOS_TEXTURE_RGBA),
	)
	if texID == 0 {
		return nil
	}

	ref := TextureRef{CData: &C.ImTextureRef{_TexID: C.ImTextureID(texID)}}
	return &Texture{
		ID:     ref,
		Width:  width,
		Height: height,
	}
}

func (t *Texture) Delete() {
	if t != nil && t.ID.CData != nil && t.ID.CData._TexID != 0 {
		C.cimgui_ios_delete_texture(C.uint64_t(t.ID.CData._TexID))
		t.ID.CData._TexID = 0
	}
}
