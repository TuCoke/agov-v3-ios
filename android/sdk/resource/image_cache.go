package resource

// Adapted from the AutoGo 2.0.9 runtime resource/image_cache.go. This helper
// belongs to the runtime; the IDE facade remains unchanged.
import (
	"bytes"
	_ "gomaton.dev/sdk/images/bmp"
	"image"
	"image/draw"
	_ "image/png"
	"strings"
	"sync"
)

type imageResource struct {
	data    []byte
	once    sync.Once
	decoded *image.NRGBA
}

// ImageNRGBA is read-only inside the SDK. Public image getters must copy it.
func ImageNRGBA(name string) *image.NRGBA {
	state := active.Load()
	if state == nil {
		return nil
	}
	name = strippedImageName(name)
	data := state.images[name]
	entry := state.decoded[data]
	if entry == nil {
		return nil
	}
	entry.once.Do(func() {
		config, _, err := image.DecodeConfig(bytes.NewReader(entry.data))
		if err != nil || config.Width <= 0 || config.Height <= 0 || config.Width > 8192 || config.Height > 8192 {
			return
		}
		size := uint64(config.Width) * uint64(config.Height) * 4
		if size > imageLimit {
			return
		}
		for {
			old := state.decodedBytes.Load()
			if old+size > archiveLimit {
				return
			}
			if state.decodedBytes.CompareAndSwap(old, old+size) {
				break
			}
		}
		success := false
		defer func() {
			if !success {
				state.decodedBytes.Add(^uint64(size - 1))
			}
		}()
		decoded, _, err := image.Decode(bytes.NewReader(entry.data))
		if err != nil {
			return
		}
		if decoded.Bounds().Dx() != config.Width || decoded.Bounds().Dy() != config.Height {
			return
		}
		if im, ok := decoded.(*image.NRGBA); ok {
			entry.decoded = im
		} else {
			im := image.NewNRGBA(decoded.Bounds())
			draw.Draw(im, im.Bounds(), decoded, decoded.Bounds().Min, draw.Src)
			entry.decoded = im
		}
		success = true
	})
	return entry.decoded
}

func strippedImageName(name string) string { return strings.TrimPrefix(key(name), "images/") }
