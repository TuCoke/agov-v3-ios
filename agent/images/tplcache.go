package images

import (
	"crypto/sha1"
	"sync"
)

// grayTpl 是解码并转灰度后的模板(缓存值)。
type grayTpl struct {
	gray []byte
	w, h int
}

// tplCache 按模板 PNG 字节的 sha1 缓存其灰度结果,避免高频找图每次都 pngToGray(改进#3)。
// 模板种类有限,sync.Map 足够。
var tplCache sync.Map // map[string]*grayTpl

// GrayTemplate 返回模板 PNG 的灰度缓冲(带缓存)。命中缓存则零解码。
func GrayTemplate(tplPNG []byte) ([]byte, int, int, error) {
	key := string(sha1sum(tplPNG))
	if v, ok := tplCache.Load(key); ok {
		t := v.(*grayTpl)
		return t.gray, t.w, t.h, nil
	}
	gray, w, h, err := pngToGray(tplPNG)
	if err != nil {
		return nil, 0, 0, err
	}
	tplCache.Store(key, &grayTpl{gray: gray, w: w, h: h})
	return gray, w, h, nil
}

func sha1sum(b []byte) []byte {
	s := sha1.Sum(b)
	return s[:]
}
