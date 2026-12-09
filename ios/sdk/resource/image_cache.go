package resource

import (
	"bytes"
	"image"
	"image/draw"
	_ "image/png"
	"strings"
	"sync"

	_ "gomaton.dev/sdk/images/bmp"
)

// 每张图片独立延迟解码；名称别名共享此对象，替换资源包时整体换新。
type imageResource struct {
	data    []byte
	once    sync.Once
	decoded *image.NRGBA
}

// ImageNRGBA 返回内部只读图像，仅首次使用该资源时解码；失败也缓存为 nil。
// 调用方不得修改返回的图像，向脚本公开时须复制。
func ImageNRGBA(name string) *image.NRGBA {
	state := active.Load()
	if state == nil {
		return nil
	}
	entry := state.images[strings.TrimPrefix(key(name), "images/")]
	if entry == nil {
		return nil
	}
	entry.once.Do(func() {
		cfg, _, err := image.DecodeConfig(bytes.NewReader(entry.data))
		if err != nil || cfg.Width <= 0 || cfg.Height <= 0 || cfg.Height > 33554432/cfg.Width {
			return
		}
		img, _, err := image.Decode(bytes.NewReader(entry.data))
		if err != nil {
			return
		}
		if nrgba, ok := img.(*image.NRGBA); ok {
			entry.decoded = nrgba
		} else {
			result := image.NewNRGBA(img.Bounds())
			draw.Draw(result, result.Bounds(), img, img.Bounds().Min, draw.Src)
			entry.decoded = result
		}
	})
	return entry.decoded
}
