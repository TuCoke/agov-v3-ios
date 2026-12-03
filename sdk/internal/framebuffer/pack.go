// Package framebuffer copies four-byte native screen pixels.
package framebuffer

import "math"

// SourceSize excludes padding after the final visible row.
func SourceSize(width, height, stride int) int {
	if width <= 0 || height <= 0 || width > math.MaxInt/4 {
		return 0
	}
	row := width * 4
	if stride < row || height-1 > (math.MaxInt-row)/stride {
		return 0
	}
	return (height-1)*stride + row
}

// Pack returns owned, tightly packed pixels in their original channel order.
func Pack(src []byte, width, height, stride int) []byte {
	size := SourceSize(width, height, stride)
	if size == 0 || size > len(src) {
		return nil
	}
	row := width * 4
	dst := make([]byte, row*height)
	if row == stride {
		copy(dst, src)
		return dst
	}
	for y := 0; y < height; y++ {
		copy(dst[y*row:(y+1)*row], src[y*stride:y*stride+row])
	}
	return dst
}

// BGRAToNRGBA converts owned premultiplied Quartz pixels in place, skipping row padding.
func BGRAToNRGBA(p []byte, w, h, stride int) {
	for y := 0; y < h; y++ {
		row := p[y*stride : y*stride+w*4]
		for x := 0; x < len(row); x += 4 {
			b, g, r, a := row[x], row[x+1], row[x+2], row[x+3]
			if a == 0 {
				b, g, r = 0, 0, 0
			} else if a != 255 {
				b, g, r = straight(b, a), straight(g, a), straight(r, a)
			}
			row[x], row[x+1], row[x+2] = r, g, b
		}
	}
}
func straight(channel, alpha byte) byte {
	return byte(min(255, (int(channel)*255+int(alpha)/2)/int(alpha)))
}
