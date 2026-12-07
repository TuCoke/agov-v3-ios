//go:build android

// 找色（C 实现随包内联）：对标 AutoGo 2.x 把像素算法直接编进 SDK 二进制的做法，
// 不再链接 libagovkit.so。Go 侧只做参数编组。
package images

/*
#include "agovkit.h"
*/
import "C"

import (
	"gomaton.dev/sdk/internal/frame"
	"image"
	"unsafe"
)

func scanRGBA(id, x1, y1, x2, y2 int, anchor []spec, base, dir int, rel []relPt, all, countOnly bool) (points []Point, count int) {
	ca := cspecs(anchor)
	dx, dy, off, cnt, rs := flatRel(rel)
	ok := frame.WithPixels(id, func(im *image.NRGBA) {
		w, h := im.Rect.Dx(), im.Rect.Dy()
		limit := 1
		if all {
			limit = min(w*h, 256)
		}
		for {
			var output []C.int
			var target *C.int
			mode := C.int(0)
			if countOnly {
				mode = 1
			} else {
				output = make([]C.int, limit*2)
				target = &output[0]
			}
			n := int(C.kit_scan_rgba(rgbPtr(im.Pix), C.int(w), C.int(h), C.int(im.Stride), C.int(x1), C.int(y1), C.int(x2), C.int(y2), specPtr(ca), C.int(len(ca)), C.int(base), C.int(dir), intPtr(dx), intPtr(dy), intPtr(off), intPtr(cnt), specPtr(rs), C.int(len(rel)), target, C.int(limit), mode))
			if countOnly {
				count = n
				return
			}
			if all && n == limit && limit < w*h {
				limit = min(limit*2, w*h)
				continue
			}
			for i := 0; i < n; i++ {
				points = append(points, Point{int(output[i*2]), int(output[i*2+1])})
			}
			count = n
			return
		}
	})
	if !ok {
		return nil, 0
	}
	return
}

func findColorInImage(im *image.NRGBA, specs []spec, base int) (int, int) {
	if !matchLayout(im) {
		return -1, -1
	}
	cs := cspecs(specs)
	out := [2]C.int{-1, -1}
	C.kit_scan_rgba(rgbPtr(im.Pix), C.int(im.Rect.Dx()), C.int(im.Rect.Dy()), C.int(im.Stride), 0, 0, C.int(im.Rect.Dx()), C.int(im.Rect.Dy()), specPtr(cs), C.int(len(cs)), C.int(base), 0, nil, nil, nil, nil, nil, 0, &out[0], 1, 0)
	return int(out[0]), int(out[1])
}

// spec 一个颜色候选（基色 + 每通道偏色）。
type spec struct{ R, G, B, Dr, Dg, Db int }

// relPt 相对多点找色的一个偏移点。
type relPt struct {
	Dx, Dy int
	Specs  []spec
}

func cspecs(s []spec) []C.kit_spec {
	out := make([]C.kit_spec, len(s))
	for i, v := range s {
		out[i] = C.kit_spec{r: C.int(v.R), g: C.int(v.G), b: C.int(v.B),
			dr: C.int(v.Dr), dg: C.int(v.Dg), db: C.int(v.Db)}
	}
	return out
}

func specPtr(cs []C.kit_spec) *C.kit_spec {
	if len(cs) == 0 {
		return nil
	}
	return &cs[0]
}

func rgbPtr(b []byte) *C.uchar {
	if len(b) == 0 {
		return nil
	}
	return (*C.uchar)(unsafe.Pointer(&b[0]))
}

func intPtr(a []C.int) *C.int {
	if len(a) == 0 {
		return nil
	}
	return &a[0]
}

// cmpColor (x,y) 是否命中任一候选色。
func cmpColor(rgb []byte, w, h, x, y int, specs []spec, base int) bool {
	cs := cspecs(specs)
	return C.kit_cmp(rgbPtr(rgb), C.int(w), C.int(h), C.int(x), C.int(y),
		specPtr(cs), C.int(len(cs)), C.int(base)) != 0
}

// findColor 区域内按 dir 找首个命中像素。
func findColor(rgb []byte, w, h, x1, y1, x2, y2 int, specs []spec, base, dir int) (int, int) {
	cs := cspecs(specs)
	var ox, oy C.int
	C.kit_find(rgbPtr(rgb), C.int(w), C.int(h), C.int(x1), C.int(y1), C.int(x2), C.int(y2),
		specPtr(cs), C.int(len(cs)), C.int(base), C.int(dir), &ox, &oy)
	return int(ox), int(oy)
}

// countColor 区域内命中像素数。
func countColor(rgb []byte, w, h, x1, y1, x2, y2 int, specs []spec, base int) int {
	cs := cspecs(specs)
	return int(C.kit_count(rgbPtr(rgb), C.int(w), C.int(h), C.int(x1), C.int(y1), C.int(x2), C.int(y2),
		specPtr(cs), C.int(len(cs)), C.int(base)))
}

// flatRel 把 []relPt 摊平成扁平数组（避免 cgo 嵌套指针）。
func flatRel(rel []relPt) (dx, dy, off, cnt []C.int, specs []C.kit_spec) {
	for _, r := range rel {
		dx = append(dx, C.int(r.Dx))
		dy = append(dy, C.int(r.Dy))
		off = append(off, C.int(len(specs)))
		cnt = append(cnt, C.int(len(r.Specs)))
		specs = append(specs, cspecs(r.Specs)...)
	}
	return
}

// findMultiColor 相对多点找色，返回首个锚点。
func findMultiColor(rgb []byte, w, h, x1, y1, x2, y2 int, anchor []spec, base, dir int, rel []relPt) (int, int) {
	ca := cspecs(anchor)
	dx, dy, off, cnt, rspecs := flatRel(rel)
	var ox, oy C.int
	C.kit_find_multi(rgbPtr(rgb), C.int(w), C.int(h), C.int(x1), C.int(y1), C.int(x2), C.int(y2),
		specPtr(ca), C.int(len(ca)), C.int(base), C.int(dir),
		intPtr(dx), intPtr(dy), intPtr(off), intPtr(cnt), specPtr(rspecs), C.int(len(rel)), &ox, &oy)
	return int(ox), int(oy)
}

// findMultiColorAll 相对多点找色找全部。
func findMultiColorAll(rgb []byte, w, h, x1, y1, x2, y2 int, anchor []spec, base int, rel []relPt, dir int) []Point {
	maxOut := min(w*h, 256)
	ca := cspecs(anchor)
	dx, dy, off, cnt, rspecs := flatRel(rel)
	for {
		buf := make([]C.int, maxOut*2)
		n := int(C.kit_find_multi_all(rgbPtr(rgb), C.int(w), C.int(h), C.int(x1), C.int(y1), C.int(x2), C.int(y2),
			specPtr(ca), C.int(len(ca)), C.int(base), C.int(dir),
			intPtr(dx), intPtr(dy), intPtr(off), intPtr(cnt), specPtr(rspecs), C.int(len(rel)),
			&buf[0], C.int(maxOut)))
		if n == maxOut && maxOut < w*h {
			maxOut = min(maxOut*2, w*h)
			continue
		}
		out := make([]Point, n)
		for i := 0; i < n; i++ {
			out[i] = Point{int(buf[i*2]), int(buf[i*2+1])}
		}
		return out
	}
}
