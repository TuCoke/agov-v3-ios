// Package images 截图、找色、找图。坐标为屏幕像素;区域 (x1,y1,x2,y2) 中 x2/y2<=0 表示到屏幕边缘。
//
// 颜色:"RRGGBB";偏色 "RRGGBB-DRDGDB";多选 "A|B"。多点找色见各函数。
// sim/thresh 0..1,越大越严。找不到返回 (-1,-1) 或 Match.Found=false。
//
// 实现是【胶水】:Go 抓帧(优先桥的 in-process 截屏,回退 screencap)+ 解析颜色串,
// 像素循环与模板匹配在 libagovkit.so(闭源二进制)里做。
package images

import (
	"fmt"
	"image"
	"time"

	"autogov.dev/sdk/internal/bridge"
	"autogov.dev/sdk/internal/dev"
	"autogov.dev/sdk/internal/kit"
)

// grabRGB 取一帧紧凑 RGB:优先桥 in-process(快),回退 screencap。
func grabRGB() ([]byte, int, int, bool) {
	if rgba, w, h, ok := bridge.GrabFrame(); ok {
		rgb := make([]byte, w*h*3)
		for i := 0; i < w*h; i++ {
			rgb[i*3], rgb[i*3+1], rgb[i*3+2] = rgba[i*4], rgba[i*4+1], rgba[i*4+2]
		}
		return rgb, w, h, true
	}
	rgb, w, h, err := dev.ScreencapRGB()
	return rgb, w, h, err == nil
}

// Screencap 全屏截图 JPEG。targetW 目标宽(<=0 原始),quality 1..100。
func Screencap(targetW, quality int) []byte { return dev.Screenshot(targetW, quality) }

// Capture 区域截图为 *image.NRGBA(x2/y2<=0 到边);可再用 images 的图像处理函数加工。
func Capture(x1, y1, x2, y2 int) *image.NRGBA {
	rgb, w, h, ok := grabRGB()
	if !ok {
		return nil
	}
	if x2 <= 0 || x2 > w {
		x2 = w
	}
	if y2 <= 0 || y2 > h {
		y2 = h
	}
	if x1 < 0 {
		x1 = 0
	}
	if y1 < 0 {
		y1 = 0
	}
	if x1 >= x2 || y1 >= y2 {
		return nil
	}
	out := image.NewNRGBA(image.Rect(0, 0, x2-x1, y2-y1))
	for y := y1; y < y2; y++ {
		for x := x1; x < x2; x++ {
			i := (y*w + x) * 3
			o := out.PixOffset(x-x1, y-y1)
			out.Pix[o], out.Pix[o+1], out.Pix[o+2], out.Pix[o+3] = rgb[i], rgb[i+1], rgb[i+2], 255
		}
	}
	return out
}

// Pixel 取 (x,y) 像素颜色 "RRGGBB";越界返回 ""。
func Pixel(x, y int) string {
	rgb, w, h, ok := grabRGB()
	if !ok || x < 0 || y < 0 || x >= w || y >= h {
		return ""
	}
	i := (y*w + x) * 3
	return fmt.Sprintf("%02X%02X%02X", rgb[i], rgb[i+1], rgb[i+2])
}

// CmpColor 判断 (x,y) 是否与 color 相似。
func CmpColor(x, y int, color string, sim float64) bool {
	rgb, w, h, ok := grabRGB()
	if !ok {
		return false
	}
	return kit.Cmp(rgb, w, h, x, y, parseList(color), simBase(sim))
}

// FindColor 区域内找第一个相似像素,返回像素坐标;找不到 (-1,-1)。
func FindColor(x1, y1, x2, y2 int, color string, sim float64) (int, int) {
	rgb, w, h, ok := grabRGB()
	if !ok {
		return -1, -1
	}
	return kit.Find(rgb, w, h, x1, y1, x2, y2, parseList(color), simBase(sim), 0)
}

// CountColor 统计区域内相似像素数。
func CountColor(x1, y1, x2, y2 int, color string, sim float64) int {
	rgb, w, h, ok := grabRGB()
	if !ok {
		return 0
	}
	return kit.Count(rgb, w, h, x1, y1, x2, y2, parseList(color), simBase(sim))
}

// DetectsMultiColors 绝对多点比色:所有点都命中各自颜色才为 true。
func DetectsMultiColors(colors string, sim float64) bool {
	rgb, w, h, ok := grabRGB()
	if !ok {
		return false
	}
	xs, ys, specs := parseAbsMulti(colors)
	if len(xs) == 0 {
		return false
	}
	base := simBase(sim)
	for i := range xs {
		if !kit.Cmp(rgb, w, h, xs[i], ys[i], specs[i], base) {
			return false
		}
	}
	return true
}

// FindMultiColors 相对多点找色:找锚点且各偏移点命中 → 返回锚点像素坐标;找不到 (-1,-1)。
func FindMultiColors(x1, y1, x2, y2 int, colors string, sim float64) (int, int) {
	rgb, w, h, ok := grabRGB()
	if !ok {
		return -1, -1
	}
	anchor, rel := parseRelMulti(colors)
	return kit.FindMulti(rgb, w, h, x1, y1, x2, y2, anchor, simBase(sim), 0, rel)
}

// FindMultiColorsAll 相对多点找色找全部,返回所有命中锚点。
func FindMultiColorsAll(x1, y1, x2, y2 int, colors string, sim float64) [][2]int {
	rgb, w, h, ok := grabRGB()
	if !ok {
		return nil
	}
	anchor, rel := parseRelMulti(colors)
	return kit.FindMultiAll(rgb, w, h, x1, y1, x2, y2, anchor, simBase(sim), rel, 0)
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
func FindImage(tpl []byte, thresh float64) Match {
	gray, w, h, err := dev.ScreencapGray()
	if err != nil {
		return Match{}
	}
	tg, tw, th, ok := decodeTpl(tpl)
	if !ok {
		return Match{}
	}
	x, y, sc, found := kit.MatchGray(gray, w, h, tg, tw, th, thresh)
	return Match{Found: found, X: x, Y: y, Score: sc}
}

// FindImageScaled 多尺度找图(模板与屏上尺寸不一致时,慢一些)。
func FindImageScaled(tpl []byte, thresh float64) Match {
	gray, w, h, err := dev.ScreencapGray()
	if err != nil {
		return Match{}
	}
	tg, tw, th, ok := decodeTpl(tpl)
	if !ok {
		return Match{}
	}
	x, y, sc, found := kit.MatchGrayScaled(gray, w, h, tg, tw, th, thresh)
	return Match{Found: found, X: x, Y: y, Score: sc}
}

// WaitImage 反复找图直到命中或超时(timeoutMs)。
func WaitImage(tpl []byte, thresh float64, timeoutMs int) Match {
	deadline := time.Now().Add(time.Duration(timeoutMs) * time.Millisecond)
	for {
		if m := FindImage(tpl, thresh); m.Found || !time.Now().Before(deadline) {
			return m
		}
		time.Sleep(300 * time.Millisecond)
	}
}
