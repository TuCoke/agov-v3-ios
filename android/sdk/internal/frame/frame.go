//go:build android

// Package frame provides the shared main-display capture path.
package frame

import (
	"image"

	"gomaton.dev/sdk/internal/bridge"
	"gomaton.dev/sdk/internal/dev"
)

func RGBA() ([]byte, int, int, error) {
	if rgba, w, h, ok := bridge.GrabFrame(); ok {
		return rgba, w, h, nil
	}
	return dev.ScreencapRGBA()
}

func RGB() ([]byte, int, int, error) {
	return displayRGB(0)
}

func Gray() ([]byte, int, int, error) {
	rgba, w, h, err := RGBA()
	if err != nil {
		return nil, 0, 0, err
	}
	gray := make([]byte, w*h)
	for i := range gray {
		r, g, b := int(rgba[i*4]), int(rgba[i*4+1]), int(rgba[i*4+2])
		gray[i] = byte((r*299 + g*587 + b*114) / 1000)
	}
	return gray, w, h, nil
}

// ImageRGB packs the active pixels of an NRGBA image, including a subimage.
func ImageRGB(img *image.NRGBA) []byte {
	w, h := img.Bounds().Dx(), img.Bounds().Dy()
	rgb := make([]byte, w*h*3)
	for y := 0; y < h; y++ {
		offset := img.PixOffset(img.Rect.Min.X, img.Rect.Min.Y+y)
		for x := 0; x < w; x++ {
			i, j := offset+x*4, (y*w+x)*3
			copy(rgb[j:j+3], img.Pix[i:i+3])
		}
	}
	return rgb
}

// DisplayRGB returns tightly packed pixels from the selected display.
func DisplayRGB(id int) ([]byte, int, int, error) {
	return displayRGB(id)
}
