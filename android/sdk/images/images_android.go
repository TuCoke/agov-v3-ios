//go:build android

// Package images 截图、找色、找图。坐标为屏幕像素;区域 (x1,y1,x2,y2) 中 x2/y2<=0 表示到屏幕边缘。
//
// 颜色:"RRGGBB";偏色 "RRGGBB-DRDGDB";多选 "A|B"。多点找色见各函数。
// sim/thresh 0..1,越大越严。找不到返回 (-1,-1) 或 Match.Found=false。
//
// 实现：Go 抓帧(优先桥的 in-process 截屏,回退 screencap)+ 解析颜色串；
// 找图在【images 包自带的 C 文件】里做(match.c，金字塔 + ZNCC)，
// 不链接 OpenCV、不经过 libagovkit —— 与 AutoGo 2.x 的 images 包一致。
package images

import "gomaton.dev/sdk/internal/displayid"

/*
#cgo CFLAGS: -O3 -fvisibility=hidden
#cgo LDFLAGS: -lm
#include "match.h"
*/
import "C"

import (
	"fmt"
	"image"
	stdcolor "image/color"
	"time"
	"unsafe"

	"gomaton.dev/sdk/internal/dev"
	"gomaton.dev/sdk/internal/frame"
)

// grabRGB 取一帧紧凑 RGB:优先桥 in-process(快),回退 screencap。
func grabRGB() ([]byte, int, int, bool) {
	rgb, w, h, err := frame.RGB()
	return rgb, w, h, err == nil
}

// Screencap 全屏截图 JPEG。targetW 目标宽(<=0 原始),quality 1..100。
func Screencap(targetW, quality int) []byte { return dev.Screenshot(targetW, quality) }

// Capture 区域截图为 *image.NRGBA(x2/y2<=0 到边);可再用 images 的图像处理函数加工。
func Capture(x1, y1, x2, y2 int) *image.NRGBA {
	return CaptureScreen(x1, y1, x2, y2, 0)
}

// Pixel 取 (x,y) 像素颜色 "RRGGBB";越界返回 ""。
func Pixel(x, y int, displayIDs ...int) string {
	displayId := displayid.First(displayIDs)
	var sample [1]stdcolor.NRGBA
	if !frame.ReadColors(displayId, []image.Point{{X: x, Y: y}}, sample[:]) {
		return ""
	}
	c := sample[0]
	return fmt.Sprintf("%02X%02X%02X", c.R, c.G, c.B)
}

// CmpColor 判断 (x,y) 是否与 color 相似。
func CmpColor(x, y int, color string, sim float32, displayIDs ...int) bool {
	displayId := displayid.First(displayIDs)
	var sample [1]stdcolor.NRGBA
	if !frame.ReadColors(displayId, []image.Point{{X: x, Y: y}}, sample[:]) {
		return false
	}
	return sampleMatches(sample[0], parseList(color), simBase(float64(sim)))
}

// FindColor 区域内找第一个相似像素,返回像素坐标;找不到 (-1,-1)。
func FindColor(x1, y1, x2, y2 int, color string, sim float32, dir int, displayIDs ...int) (int, int) {
	displayId := displayid.First(displayIDs)
	points, _ := scanRGBA(displayId, x1, y1, x2, y2, parseList(color), simBase(float64(sim)), dir, nil, false, false)
	return firstMatch(points)
}

// CountColor 统计区域内相似像素数。
func CountColor(x1, y1, x2, y2 int, color string, sim float64) int {
	_, count := scanRGBA(0, x1, y1, x2, y2, parseList(color), simBase(sim), 0, nil, false, true)
	return count
}

// DetectsMultiColors 绝对多点比色:所有点都命中各自颜色才为 true。
func DetectsMultiColors(colors string, sim float32, displayIDs ...int) bool {
	displayId := displayid.First(displayIDs)
	xs, ys, specs := parseAbsMulti(colors)
	if len(xs) == 0 {
		return false
	}
	base := simBase(float64(sim))
	points := make([]image.Point, len(xs))
	samples := make([]stdcolor.NRGBA, len(xs))
	for i := range points {
		points[i] = image.Pt(xs[i], ys[i])
	}
	if !frame.ReadColors(displayId, points, samples) {
		return false
	}
	for i := range xs {
		if !sampleMatches(samples[i], specs[i], base) {
			return false
		}
	}
	return true
}

func sampleMatches(c stdcolor.NRGBA, specs []spec, base int) bool {
	abs := func(v int) int {
		if v < 0 {
			return -v
		}
		return v
	}
	for _, s := range specs {
		if abs(int(c.R)-s.R) <= s.Dr+base && abs(int(c.G)-s.G) <= s.Dg+base && abs(int(c.B)-s.B) <= s.Db+base {
			return true
		}
	}
	return false
}

// FindMultiColors 相对多点找色:找锚点且各偏移点命中 → 返回锚点像素坐标;找不到 (-1,-1)。
func FindMultiColors(x1, y1, x2, y2 int, colors string, sim float32, dir int, displayIDs ...int) (int, int) {
	displayId := displayid.First(displayIDs)
	anchor, rel := parseRelMulti(colors)
	points, _ := scanRGBA(displayId, x1, y1, x2, y2, anchor, simBase(float64(sim)), dir, rel, false, false)
	return firstMatch(points)
}

// FindMultiColorsAll 相对多点找色找全部,返回所有命中锚点。
func FindMultiColorsAll(x1, y1, x2, y2 int, colors string, sim float32, dir int, displayIDs ...int) []Point {
	displayId := displayid.First(displayIDs)
	anchor, rel := parseRelMulti(colors)
	points, _ := scanRGBA(displayId, x1, y1, x2, y2, anchor, simBase(float64(sim)), dir, rel, true, false)
	return points
}

// matchGrayC 调 images 包自带的 C 实现(match.c)。scaled=true 时做 0.5~1.5 多尺度。
func matchGrayC(gray []byte, w, h int, tg []byte, tw, th int, thresh float64, scaled bool) Match {
	if w <= 0 || h <= 0 || tw <= 2 || th <= 2 || len(gray) < w*h || len(tg) < tw*th {
		return Match{}
	}
	var out [3]C.float
	mode := C.int(0)
	if scaled {
		mode = 1
	}
	C.ag_match((*C.uint8_t)(unsafe.Pointer(&gray[0])), C.int(w), C.int(h), C.int(w),
		(*C.uint8_t)(unsafe.Pointer(&tg[0])), C.int(tw), C.int(th), C.int(tw),
		(*C.uint8_t)(nil), mode, C.float(0.5), C.float(1.5), C.int(11), &out[0])
	x, y, s := int(out[0]), int(out[1]), float64(out[2])
	return Match{Found: s >= thresh, X: x, Y: y, Score: s}
}

// decodeTpl 解码模板图(PNG/JPEG)为紧凑灰度缓冲 + 宽高。
func decodeTpl(tpl []byte) ([]byte, int, int, bool) {
	img := Decode(tpl)
	if img == nil {
		return nil, 0, 0, false
	}
	w, h := img.Rect.Dx(), img.Rect.Dy()
	g := make([]byte, w*h)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			o := img.PixOffset(img.Rect.Min.X+x, img.Rect.Min.Y+y)
			r, gg, b := int(img.Pix[o]), int(img.Pix[o+1]), int(img.Pix[o+2])
			g[y*w+x] = byte((r*299 + gg*587 + b*114) / 1000)
		}
	}
	return g, w, h, true
}

// FindImage 全屏找模板图(PNG/JPEG 字节),thresh 常用 0.8。
func findGrayTemplate(tpl []byte, thresh float64) Match {
	gray, w, h, err := CaptureGray()
	if err != nil {
		return Match{}
	}
	tg, tw, th, ok := decodeTpl(tpl)
	if !ok {
		return Match{}
	}
	return matchGrayC(gray, w, h, tg, tw, th, thresh, false)
}

// FindImageScaled 多尺度找图(模板与屏上尺寸不一致时,慢一些)。
func FindImageScaled(tpl []byte, thresh float64) Match {
	gray, w, h, err := CaptureGray()
	if err != nil {
		return Match{}
	}
	tg, tw, th, ok := decodeTpl(tpl)
	if !ok {
		return Match{}
	}
	return matchGrayC(gray, w, h, tg, tw, th, thresh, true)
}

// WaitImage 反复找图直到命中或超时(timeoutMs)。
func WaitImage(tpl []byte, thresh float64, timeoutMs int) Match {
	deadline := time.Now().Add(time.Duration(timeoutMs) * time.Millisecond)
	for {
		if m := findGrayTemplate(tpl, thresh); m.Found || !time.Now().Before(deadline) {
			return m
		}
		time.Sleep(300 * time.Millisecond)
	}
}

// CaptureGray 抓一帧灰度图（与 FindImage 同一套抓屏链路：优先桥，回退 screencap）。
// 适合"先抓一帧、多处匹配"的场景，避免每个 Find* 都重新抓屏。
func CaptureGray() ([]byte, int, int, error) { return frame.Gray() }

// MatchGray 在已有灰度图上做模板匹配（PNG/JPEG 模板字节，thresh 常用 0.8）。
// 不抓屏，纯匹配；适合缓存帧、批量匹配或多模板扫描。
func MatchGray(gray []byte, w, h int, tpl []byte, thresh float64) Match {
	tg, tw, th, ok := decodeTpl(tpl)
	if !ok {
		return Match{}
	}
	return matchGrayC(gray, w, h, tg, tw, th, thresh, false)
}
