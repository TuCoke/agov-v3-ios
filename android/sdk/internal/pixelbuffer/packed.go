package pixelbuffer

import "image"

// Packed returns borrowed pixels for tightly packed images, otherwise a row copy.
// The caller must consume synchronously and must not retain the borrowed slice.
func Packed(im *image.NRGBA) []byte {
	if im == nil || im.Rect.Empty() {
		return nil
	}
	w, h := im.Rect.Dx(), im.Rect.Dy()
	if w > 4096 || h > 4096 || im.Stride < w*4 || uint64(im.Stride)*uint64(h-1)+uint64(w)*4 > uint64(len(im.Pix)) {
		return nil
	}
	if im.Stride == w*4 {
		return im.Pix[:w*h*4]
	}
	pixels := make([]byte, w*h*4)
	for y := 0; y < h; y++ {
		copy(pixels[y*w*4:(y+1)*w*4], im.Pix[y*im.Stride:y*im.Stride+w*4])
	}
	return pixels
}
