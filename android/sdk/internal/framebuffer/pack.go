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
