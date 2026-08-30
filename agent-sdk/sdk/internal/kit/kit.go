// Package kit —— SDK 内部胶手:cgo 调 libagovkit.so(找色/模板找图/注入的闭源原生实现)。
// 这是整个 sdk 里唯一的 cgo;像素算法在 .so 二进制里,Go 只做参数编组与调用。
// 链接参数(-lagovkit -lopencv_java4 -llog)由 agov build 的 CGO_LDFLAGS 外部提供。
package kit

/*
#include <stdlib.h>
typedef struct { int r, g, b, dr, dg, db; } kit_spec;
int kit_cmp(const unsigned char* rgb, int w, int h, int x, int y, const kit_spec* specs, int n, int base);
int kit_find(const unsigned char* rgb, int w, int h, int x1, int y1, int x2, int y2,
             const kit_spec* specs, int n, int base, int dir, int* ox, int* oy);
int kit_count(const unsigned char* rgb, int w, int h, int x1, int y1, int x2, int y2,
              const kit_spec* specs, int n, int base);
int kit_find_multi(const unsigned char* rgb, int w, int h, int x1, int y1, int x2, int y2,
                   const kit_spec* anchor, int nAnchor, int base, int dir,
                   const int* relDx, const int* relDy, const int* relOff, const int* relCnt,
                   const kit_spec* relSpecs, int nRel, int* ox, int* oy);
int kit_find_multi_all(const unsigned char* rgb, int w, int h, int x1, int y1, int x2, int y2,
                       const kit_spec* anchor, int nAnchor, int base,
                       const int* relDx, const int* relDy, const int* relOff, const int* relCnt,
                       const kit_spec* relSpecs, int nRel, int* outXY, int maxOut);
int cv_match_pyramid(const unsigned char* img, int iw, int ih,
                     const unsigned char* tpl, int tw, int th,
                     int f, int* ox, int* oy, double* oscore);
int cv_match_scaled(const unsigned char* img, int iw, int ih,
                    const unsigned char* tpl, int tw, int th,
                    double smin, double smax, int steps, int f,
                    int* ox, int* oy, double* oscore);
int  inj_open(const char* dev, int mx, int my);
int  inj_probe(void);
int  inj_down(double nx, double ny);
int  inj_move(double nx, double ny);
int  inj_up(void);
void inj_close(void);
*/
import "C"

import "unsafe"

// Spec 一个颜色候选(基色 + 每通道偏色)。
type Spec struct{ R, G, B, Dr, Dg, Db int }

// RelPt 相对多点找色的一个偏移点。
type RelPt struct {
	Dx, Dy int
	Specs  []Spec
}

func cspecs(specs []Spec) []C.kit_spec {
	out := make([]C.kit_spec, len(specs))
	for i, s := range specs {
		out[i] = C.kit_spec{r: C.int(s.R), g: C.int(s.G), b: C.int(s.B),
			dr: C.int(s.Dr), dg: C.int(s.Dg), db: C.int(s.Db)}
	}
	return out
}

func specPtr(cs []C.kit_spec) *C.kit_spec {
	if len(cs) == 0 {
		return nil
	}
	return &cs[0]
}

func bytePtr(b []byte) *C.uchar {
	if len(b) == 0 {
		return nil
	}
	return (*C.uchar)(unsafe.Pointer(&b[0]))
}

// Cmp (x,y) 是否命中任一候选色。
func Cmp(rgb []byte, w, h, x, y int, specs []Spec, base int) bool {
	cs := cspecs(specs)
	return C.kit_cmp(bytePtr(rgb), C.int(w), C.int(h), C.int(x), C.int(y), specPtr(cs), C.int(len(cs)), C.int(base)) != 0
}

// Find 区域内按 dir 找首个命中像素,返回坐标;找不到 (-1,-1)。
func Find(rgb []byte, w, h, x1, y1, x2, y2 int, specs []Spec, base, dir int) (int, int) {
	cs := cspecs(specs)
	var ox, oy C.int
	C.kit_find(bytePtr(rgb), C.int(w), C.int(h), C.int(x1), C.int(y1), C.int(x2), C.int(y2),
		specPtr(cs), C.int(len(cs)), C.int(base), C.int(dir), &ox, &oy)
	return int(ox), int(oy)
}

// Count 区域内命中像素数。
func Count(rgb []byte, w, h, x1, y1, x2, y2 int, specs []Spec, base int) int {
	cs := cspecs(specs)
	return int(C.kit_count(bytePtr(rgb), C.int(w), C.int(h), C.int(x1), C.int(y1), C.int(x2), C.int(y2),
		specPtr(cs), C.int(len(cs)), C.int(base)))
}

// flatRel 把 []RelPt 摊平成扁平数组(避免 cgo 嵌套指针)。
func flatRel(rel []RelPt) (dx, dy, off, cnt []C.int, specs []C.kit_spec) {
	for _, r := range rel {
		dx = append(dx, C.int(r.Dx))
		dy = append(dy, C.int(r.Dy))
		off = append(off, C.int(len(specs)))
		cnt = append(cnt, C.int(len(r.Specs)))
		specs = append(specs, cspecs(r.Specs)...)
	}
	return
}

func intPtr(a []C.int) *C.int {
	if len(a) == 0 {
		return nil
	}
	return &a[0]
}

// FindMulti 相对多点找色,返回首个锚点;找不到 (-1,-1)。
func FindMulti(rgb []byte, w, h, x1, y1, x2, y2 int, anchor []Spec, base, dir int, rel []RelPt) (int, int) {
	ca := cspecs(anchor)
	dx, dy, off, cnt, rspecs := flatRel(rel)
	var ox, oy C.int
	C.kit_find_multi(bytePtr(rgb), C.int(w), C.int(h), C.int(x1), C.int(y1), C.int(x2), C.int(y2),
		specPtr(ca), C.int(len(ca)), C.int(base), C.int(dir),
		intPtr(dx), intPtr(dy), intPtr(off), intPtr(cnt), specPtr(rspecs), C.int(len(rel)), &ox, &oy)
	return int(ox), int(oy)
}

// FindMultiAll 相对多点找色找全部,返回命中锚点列表(上限 maxOut)。
func FindMultiAll(rgb []byte, w, h, x1, y1, x2, y2 int, anchor []Spec, base int, rel []RelPt, maxOut int) [][2]int {
	if maxOut <= 0 {
		maxOut = 4096
	}
	ca := cspecs(anchor)
	dx, dy, off, cnt, rspecs := flatRel(rel)
	buf := make([]C.int, maxOut*2)
	n := int(C.kit_find_multi_all(bytePtr(rgb), C.int(w), C.int(h), C.int(x1), C.int(y1), C.int(x2), C.int(y2),
		specPtr(ca), C.int(len(ca)), C.int(base),
		intPtr(dx), intPtr(dy), intPtr(off), intPtr(cnt), specPtr(rspecs), C.int(len(rel)),
		&buf[0], C.int(maxOut)))
	out := make([][2]int, n)
	for i := 0; i < n; i++ {
		out[i] = [2]int{int(buf[i*2]), int(buf[i*2+1])}
	}
	return out
}

// MatchGray 灰度模板匹配(金字塔),返回命中中心、置信、是否达阈值。
func MatchGray(gray []byte, w, h int, tpl []byte, tw, th int, thresh float64) (x, y int, score float64, found bool) {
	var ox, oy C.int
	var osc C.double
	C.cv_match_pyramid(bytePtr(gray), C.int(w), C.int(h), bytePtr(tpl), C.int(tw), C.int(th), 2, &ox, &oy, &osc)
	return int(ox), int(oy), float64(osc), float64(osc) >= thresh
}

// MatchGrayScaled 多尺度灰度模板匹配(模板与屏上尺寸不一致时)。
func MatchGrayScaled(gray []byte, w, h int, tpl []byte, tw, th int, thresh float64) (x, y int, score float64, found bool) {
	var ox, oy C.int
	var osc C.double
	C.cv_match_scaled(bytePtr(gray), C.int(w), C.int(h), bytePtr(tpl), C.int(tw), C.int(th),
		0.5, 1.5, 11, 2, &ox, &oy, &osc)
	return int(ox), int(oy), float64(osc), float64(osc) >= thresh
}

// ---- /dev/input 注入(桥不可用时的兜底;归一化 0..1)----

func InjOpen(dev string, mx, my int) bool {
	c := C.CString(dev)
	defer C.free(unsafe.Pointer(c))
	return C.inj_open(c, C.int(mx), C.int(my)) == 0
}
func InjProbe() bool         { return C.inj_probe() == 0 }
func InjDown(nx, ny float64) { C.inj_down(C.double(nx), C.double(ny)) }
func InjMove(nx, ny float64) { C.inj_move(C.double(nx), C.double(ny)) }
func InjUp()                 { C.inj_up() }
func InjClose()              { C.inj_close() }
