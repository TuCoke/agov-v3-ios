package images

import (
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
	var r0 []byte
	var r1 int
	var r2 int
	var r3 error
	return r0, r1, r2, r3
}
