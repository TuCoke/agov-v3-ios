package images

/*
#cgo CFLAGS: -O3 -fvisibility=hidden
#include "match.h"
*/
import "C"

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"gomaton.dev/sdk/resource"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"unsafe"

	"gomaton.dev/sdk/core"
	"gomaton.dev/sdk/images/bmp"
	"gomaton.dev/sdk/images/imaging"
	"gomaton.dev/sdk/internal/workbudget"
)

type colorInfo struct {
	x, y   int
	c2, c3 color.NRGBA
}

type Point struct {
	X int
	Y int
}

type matchRect struct {
	left   int
	top    int
	right  int
	bottom int
}

// opRange2D 表示遍历的范围和步进方向
type opRange2D struct {
	x1, x2, y1, y2, stepX, stepY int
}

func init() {
	core.ImagesInit()
}

func CaptureScreen(x1, y1, x2, y2 int, displayId ...int) *image.NRGBA {
	return core.ScreenSnapshot(x1, y1, x2, y2, core.ResolveDisplayID(displayId...))
}

func screenPixel(x, y, id int) (color.NRGBA, bool) {
	var pixel [1]color.NRGBA
	ok := core.ReadScreenColors(id, []image.Point{image.Pt(x, y)}, pixel[:])
	return pixel[0], ok
}
func Pixel(x, y int, displayId ...int) string {

	c, ok := screenPixel(x, y, core.ResolveDisplayID(displayId...))
	if !ok {
		return ""
	}
	return fmt.Sprintf("%02X%02X%02X", c.R, c.G, c.B)
}

func CmpColor(x, y int, colorStr string, sim float32, displayId ...int) bool {
	core.WaitIfPaused()
	colorStr = strings.ReplaceAll(colorStr, "[", "")
	colorStr = strings.ReplaceAll(colorStr, "]", "")
	colorStr = strings.ReplaceAll(colorStr, "#", "")
	colorStr = strings.ReplaceAll(colorStr, " ", "")
	colorStr = strings.ReplaceAll(colorStr, `"`, "")

	c1, ok := screenPixel(x, y, core.ResolveDisplayID(displayId...))
	if !ok {
		return false
	}

	arr := strings.Split(colorStr, "|")
	for _, str := range arr {
		c2, c3 := str2color(str, sim)
		if isColorMatch(c1, c2, c3) {
			return true
		}
	}

	return false
}

func screenSubView(src *image.NRGBA, x1, y1, x2, y2 int) (*image.NRGBA, int, int) {
	if src == nil {
		return nil, 0, 0
	}
	width1 := src.Rect.Dx()
	height1 := src.Rect.Dy()
	if x2 == 0 || x2 > width1 {
		x2 = width1
	}
	if y2 == 0 || y2 > height1 {
		y2 = height1
	}
	if x1 < 0 || y1 < 0 || x2 > width1 || y2 > height1 || x1 >= x2 || y1 >= y2 {
		return nil, 0, 0
	}
	w, h := x2-x1, y2-y1
	start := y1*src.Stride + x1*4
	end := (y2-1)*src.Stride + x2*4
	if start < 0 || end > len(src.Pix) {
		return nil, 0, 0
	}
	return &image.NRGBA{
		Pix:    src.Pix[start:end],
		Stride: src.Stride,
		Rect:   image.Rect(0, 0, w, h),
	}, x1, y1
}

func FindColor(x1, y1, x2, y2 int, colorStr string, sim float32, dir int, displayId ...int) (int, int) {
	core.WaitIfPaused()
	var c2s, c3s []color.NRGBA
	arr := strings.Split(colorStr, "|")
	for _, str := range arr {
		c2, c3 := str2color(str, sim)
		c2s = append(c2s, c2)
		c3s = append(c3s, c3)
	}

	rx, ry := -1, -1
	core.WithScreenFrame(core.ResolveDisplayID(displayId...), func(src *image.NRGBA) {
		view, ox, oy := screenSubView(src, x1, y1, x2, y2)
		if view == nil {
			return
		}
		width := view.Rect.Dx()
		height := view.Rect.Dy()
		rng := genRange(dir, 0, 0, width, height)
		pix := view.Pix
		stride := view.Stride
		for i := rng.y1; i != rng.y2; i += rng.stepY {
			rowBase := i * stride
			for j := rng.x1; j != rng.x2; j += rng.stepX {
				idx := rowBase + j*4
				c1 := color.NRGBA{R: pix[idx], G: pix[idx+1], B: pix[idx+2], A: pix[idx+3]}
				for t := 0; t < len(c2s); t++ {
					if isColorMatch(c1, c2s[t], c3s[t]) {
						rx, ry = j+ox, i+oy
						return
					}
				}
			}
		}
	})
	return rx, ry
}

func GetColorCountInRegion(x1, y1, x2, y2 int, colorStr string, sim float32, displayId ...int) int {
	core.WaitIfPaused()
	colorStr = strings.ReplaceAll(colorStr, "[", "")
	colorStr = strings.ReplaceAll(colorStr, "]", "")
	colorStr = strings.ReplaceAll(colorStr, "#", "")
	colorStr = strings.ReplaceAll(colorStr, " ", "")
	colorStr = strings.ReplaceAll(colorStr, `"`, "")
	var c2s, c3s []color.NRGBA
	arr := strings.Split(colorStr, "|")
	for _, str := range arr {
		c2, c3 := str2color(str, sim)
		c2s = append(c2s, c2)
		c3s = append(c3s, c3)
	}
	s := 0
	core.WithScreenFrame(core.ResolveDisplayID(displayId...), func(src *image.NRGBA) {
		view, _, _ := screenSubView(src, x1, y1, x2, y2)
		if view == nil {
			return
		}
		width := view.Rect.Dx()
		height := view.Rect.Dy()
		pix := view.Pix
		stride := view.Stride
		for i := 0; i < height; i++ {
			rowBase := i * stride
			for j := 0; j < width; j++ {
				idx := rowBase + j*4
				c1 := color.NRGBA{R: pix[idx], G: pix[idx+1], B: pix[idx+2], A: pix[idx+3]}
				for t := 0; t < len(c2s); t++ {
					if isColorMatch(c1, c2s[t], c3s[t]) {
						s++
						break
					}
				}
			}
		}
	})
	return s
}

func DetectsMultiColors(colors string, sim float32, displayId ...int) bool {
	core.WaitIfPaused()
	colors = strings.ReplaceAll(colors, "[", "")
	colors = strings.ReplaceAll(colors, "]", "")
	colors = strings.ReplaceAll(colors, "#", "")
	colors = strings.ReplaceAll(colors, " ", "")
	colors = strings.ReplaceAll(colors, `"`, "")
	// 解析颜色字符串
	arr := strings.Split(colors, ",")
	if len(arr) < 3 || len(arr)%3 != 0 {
		return false
	}

	points := make([]image.Point, len(arr)/3)
	for i := range points {
		points[i].X, _ = strconv.Atoi(arr[3*i])
		points[i].Y, _ = strconv.Atoi(arr[3*i+1])
	}
	samples := make([]color.NRGBA, len(points))
	if !core.ReadScreenColors(core.ResolveDisplayID(displayId...), points, samples) {
		return false
	}
	for i, c1 := range samples {
		c2, c3 := str2color(arr[3*i+2], sim)
		if !isColorMatch(c1, c2, c3) {
			return false
		}
	}

	return true
}

// DetectsMultiColorsFromResource 使用资源中的点阵参数进行多点比色。
//
// 参数：
//   - name: compare-colors.txt 中等号左侧的资源名称。
//   - displayId: 可选，默认 0（主屏幕）。
//
// 返回值：
//   - bool: 所有点符合颜色要求时返回 true；资源缺失、记录无效或不匹配时返回 false。
//
// 颜色坐标和相似度使用保存的资源参数，匹配逻辑与 DetectsMultiColors 一致。
func DetectsMultiColorsFromResource(name string, displayId ...int) bool {
	core.WaitIfPaused()
	entry, ok := resource.CompareColors(name)
	if !ok {
		return false
	}
	return DetectsMultiColors(entry.Colors, entry.Sim, displayId...)
}

func FindMultiColors(x1, y1, x2, y2 int, colors string, sim float32, dir int, displayId ...int) (int, int) {
	core.WaitIfPaused()
	points := findMultiColors(x1, y1, x2, y2, colors, sim, dir, core.ResolveDisplayID(displayId...), 1)
	if len(points) == 0 {
		return -1, -1
	}
	return points[0].X, points[0].Y
}

// FindMultiColorsFromResource 使用资源中的点阵参数进行多点找色。
//
// 参数：
//   - name: find-colors.txt 中等号左侧的资源名称。
//   - displayId: 可选，默认 0（主屏幕）。
//
// 返回值：
//   - (int, int): 找到的第一个基准点坐标；资源缺失、记录无效或未找到时返回 (-1, -1)。
//
// 查找范围、颜色序列、相似度和方向均使用保存的资源参数，匹配逻辑与 FindMultiColors 一致。
func FindMultiColorsFromResource(name string, displayId ...int) (int, int) {
	core.WaitIfPaused()
	entry, ok := resource.FindColors(name)
	if !ok {
		return -1, -1
	}
	return FindMultiColors(entry.X1, entry.Y1, entry.X2, entry.Y2, entry.Colors, entry.Sim, entry.Dir, displayId...)
}

func FindMultiColorsAll(x1, y1, x2, y2 int, colors string, sim float32, dir int, displayId ...int) []Point {
	core.WaitIfPaused()
	return findMultiColors(x1, y1, x2, y2, colors, sim, dir, core.ResolveDisplayID(displayId...), 0)
}

func findMultiColors(x1, y1, x2, y2 int, colors string, sim float32, dir, displayId, limit int) []Point {
	colors = strings.ReplaceAll(colors, "[", "")
	colors = strings.ReplaceAll(colors, "]", "")
	colors = strings.ReplaceAll(colors, "#", "")
	colors = strings.ReplaceAll(colors, " ", "")
	colors = strings.ReplaceAll(colors, `"`, "")

	arr := strings.Split(colors, ",")
	if len(arr) < 4 || len(arr)%3 != 1 {
		return nil
	}

	baseColor, baseTolerance := str2color(arr[0], sim)
	infos := parseRemainingColors(arr[1:], sim)
	minOffsetX, maxOffsetX, minOffsetY, maxOffsetY := calcColorBounds(infos)

	var points []Point
	core.WithScreenFrame(displayId, func(src *image.NRGBA) {
		img, ox, oy := screenSubView(src, x1, y1, x2, y2)
		if img == nil {
			return
		}
		width := img.Rect.Dx()
		height := img.Rect.Dy()
		rng := genRange(dir, 0, 0, width, height)
		var matchedRects []matchRect
		pix := img.Pix
		stride := img.Stride

		for i := rng.y1; i != rng.y2; i += rng.stepY {
			rowBase := i * stride
			for j := rng.x1; j != rng.x2; j += rng.stepX {
				if isPointInMatchedRects(j, i, matchedRects) {
					continue
				}
				idx := rowBase + j*4
				c1 := color.NRGBA{R: pix[idx], G: pix[idx+1], B: pix[idx+2], A: pix[idx+3]}
				if isColorMatch(c1, baseColor, baseTolerance) {
					if compareColorsInSequence(img, j, i, infos) {
						points = append(points, Point{X: j + ox, Y: i + oy})
						matchedRects = append(matchedRects, matchRect{
							left:   j + minOffsetX,
							top:    i + minOffsetY,
							right:  j + maxOffsetX,
							bottom: i + maxOffsetY,
						})
						if limit > 0 && len(points) >= limit {
							return
						}
					}
				}
			}
		}
	})
	return points
}

func isPointInMatchedRects(x, y int, rects []matchRect) bool {
	for _, rect := range rects {
		if x >= rect.left && x <= rect.right && y >= rect.top && y <= rect.bottom {
			return true
		}
	}
	return false
}

func calcColorBounds(infos []colorInfo) (minX, maxX, minY, maxY int) {
	for _, info := range infos {
		if info.x < minX {
			minX = info.x
		}
		if info.x > maxX {
			maxX = info.x
		}
		if info.y < minY {
			minY = info.y
		}
		if info.y > maxY {
			maxY = info.y
		}
	}
	return minX, maxX, minY, maxY
}

// ReadFromResource 从资源读取图片，返回独立副本；名称可省略扩展名。
func ReadFromResource(name string) *image.NRGBA {
	img := resource.ImageNRGBA(name)
	if img == nil {
		return nil
	}
	return &image.NRGBA{
		Pix:    append([]byte(nil), img.Pix...),
		Stride: img.Stride,
		Rect:   img.Rect,
	}
}

func ReadFromPath(path string) *image.NRGBA {
	file, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer file.Close()
	img, _, err := image.Decode(file)
	if err != nil {
		return nil
	}
	return ToNrgba(img)
}

func ToNrgba(img image.Image) *image.NRGBA {
	if nrgba, ok := img.(*image.NRGBA); ok {
		return nrgba
	}
	bounds := img.Bounds()
	nrgbaImg := image.NewNRGBA(bounds)
	var wg sync.WaitGroup
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		wg.Add(1)
		go func(y int) {
			defer wg.Done()
			for x := bounds.Min.X; x < bounds.Max.X; x++ {
				srcColor := img.At(x, y)
				r, g, b, a := srcColor.RGBA()
				i := (y-bounds.Min.Y)*nrgbaImg.Stride + (x-bounds.Min.X)*4
				nrgbaImg.Pix[i] = uint8(r >> 8)
				nrgbaImg.Pix[i+1] = uint8(g >> 8)
				nrgbaImg.Pix[i+2] = uint8(b >> 8)
				nrgbaImg.Pix[i+3] = uint8(a >> 8)
			}
		}(y)
	}
	wg.Wait()
	return nrgbaImg
}

func ReadFromBase64(base64Str string) *image.NRGBA {
	data, err := base64.StdEncoding.DecodeString(base64Str)
	if err != nil {
		return nil
	}
	reader := bytes.NewReader(data)
	img, _, err := image.Decode(reader)
	if err != nil {
		return nil
	}
	return ToNrgba(img)
}

func ReadFromBytes(data []byte) *image.NRGBA {
	reader := bytes.NewReader(data)
	img, _, err := image.Decode(reader)
	if err != nil {
		return nil
	}
	return ToNrgba(img)
}

func Save(img *image.NRGBA, path string, quality int) bool {
	ext := strings.ToLower(filepath.Ext(path))
	ext = strings.ReplaceAll(ext, ".", "")
	data := EncodeToBytes(img, ext, quality)
	if data != nil {
		return os.WriteFile(path, data, 0644) == nil
	}
	return false
}

func EncodeToBase64(img *image.NRGBA, fromat string, quality int) string {
	data := EncodeToBytes(img, fromat, quality)
	if data != nil {
		return base64.StdEncoding.EncodeToString(data)
	}
	return ""
}

func EncodeToBytes(img *image.NRGBA, fromat string, quality int) []byte {
	var err error
	var buf bytes.Buffer
	fromat = strings.ToLower(fromat)
	switch fromat {
	case "png":
		err = png.Encode(&buf, img)
	case "jpg", "jpeg":
		options := &jpeg.Options{Quality: quality}
		err = jpeg.Encode(&buf, img, options)
	case "bmp":
		err = bmp.Encode(&buf, img)
	default:
		err = os.ErrInvalid
	}
	if err == nil {
		return buf.Bytes()
	}
	return nil
}

func Clip(img *image.NRGBA, x1, y1, x2, y2 int) *image.NRGBA {
	bounds := img.Bounds()
	if x1 < bounds.Min.X {
		x1 = bounds.Min.X
	}
	if y1 < bounds.Min.Y {
		y1 = bounds.Min.Y
	}
	if x2 > bounds.Max.X || x2 == 0 {
		x2 = bounds.Max.X
	}
	if y2 > bounds.Max.Y || y2 == 0 {
		y2 = bounds.Max.Y
	}
	width := x2 - x1
	height := y2 - y1
	if width <= 0 || height <= 0 {
		return image.NewNRGBA(image.Rect(0, 0, 0, 0))
	}
	newImg := image.NewNRGBA(image.Rect(0, 0, width, height))
	rowBytes := width * 4
	srcXOff := (x1 - bounds.Min.X) * 4
	for y := 0; y < height; y++ {
		srcIdx := (y1-bounds.Min.Y+y)*img.Stride + srcXOff
		dstIdx := y * newImg.Stride
		copy(newImg.Pix[dstIdx:dstIdx+rowBytes], img.Pix[srcIdx:srcIdx+rowBytes])
	}
	return newImg
}

func Resize(img *image.NRGBA, width, height int) *image.NRGBA {
	resizedImg := imaging.Resize(img, width, height, imaging.Lanczos)
	resizedNRGBA := image.NewNRGBA(resizedImg.Bounds())
	copy(resizedNRGBA.Pix, resizedImg.Pix)
	return resizedNRGBA
}

func Rotate(img *image.NRGBA, degree int) *image.NRGBA {
	rotatedImg := imaging.Rotate(img, float64(-degree), color.Transparent)
	return rotatedImg
}

func nrgbaLuma(r, g, b uint8) uint8 {
	// Matches Go's color.GrayModel BT.601 conversion without interface boxing.
	return uint8((19595*uint32(r) + 38470*uint32(g) + 7471*uint32(b) + 1<<15) >> 16)
}

func Grayscale(img *image.NRGBA) *image.Gray {
	bounds := img.Bounds()
	grayImg := image.NewGray(bounds)
	w := bounds.Dx()
	h := bounds.Dy()
	for y := 0; y < h; y++ {
		srcRow := y * img.Stride
		dstRow := y * grayImg.Stride
		for x := 0; x < w; x++ {
			off := srcRow + x*4
			grayImg.Pix[dstRow+x] = nrgbaLuma(img.Pix[off], img.Pix[off+1], img.Pix[off+2])
		}
	}
	return grayImg
}

func ApplyThreshold(img *image.NRGBA, threshold, maxVal int, typ string) *image.Gray {
	bounds := img.Bounds()
	grayImg := image.NewGray(bounds)
	w := bounds.Dx()
	h := bounds.Dy()
	for y := 0; y < h; y++ {
		srcRow := y * img.Stride
		dstRow := y * grayImg.Stride
		for x := 0; x < w; x++ {
			off := srcRow + x*4
			pixel := nrgbaLuma(img.Pix[off], img.Pix[off+1], img.Pix[off+2])
			var newPixel uint8
			switch typ {
			case "BINARY":
				if int(pixel) > threshold {
					newPixel = uint8(maxVal)
				} else {
					newPixel = 0
				}
			case "BINARY_INV":
				if int(pixel) > threshold {
					newPixel = 0
				} else {
					newPixel = uint8(maxVal)
				}
			case "TRUNC":
				if int(pixel) > threshold {
					newPixel = uint8(threshold)
				} else {
					newPixel = pixel
				}
			case "TOZERO":
				if int(pixel) > threshold {
					newPixel = pixel
				} else {
					newPixel = 0
				}
			case "TOZERO_INV":
				if int(pixel) > threshold {
					newPixel = 0
				} else {
					newPixel = pixel
				}
			default:
				newPixel = pixel
			}
			grayImg.Pix[dstRow+x] = newPixel
		}
	}
	return grayImg
}

func ApplyAdaptiveThreshold(img *image.NRGBA, maxValue float64, adaptiveMethod string, thresholdType string, blockSize int, C float64) *image.Gray {
	bounds := img.Bounds()
	grayImg := Grayscale(img) // 先将图像灰度化
	dstImg := image.NewGray(bounds)
	var wg sync.WaitGroup
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		wg.Add(1)
		go func(y int) {
			defer wg.Done()
			for x := bounds.Min.X; x < bounds.Max.X; x++ {
				var sum, sumWeight, mean float64
				for j := -blockSize / 2; j <= blockSize/2; j++ {
					for i := -blockSize / 2; i <= blockSize/2; i++ {
						xx := x + i
						yy := y + j
						if xx >= bounds.Min.X && xx < bounds.Max.X && yy >= bounds.Min.Y && yy < bounds.Max.Y {
							pixel := grayImg.GrayAt(xx, yy).Y
							if adaptiveMethod == "GAUSSIAN_C" {
								weight := math.Exp(-(float64(i*i + j*j)) / (2.0 * float64(blockSize*blockSize)))
								sum += float64(pixel) * weight
								sumWeight += weight
							} else {
								sum += float64(pixel)
								sumWeight += 1.0
							}
						}
					}
				}

				if adaptiveMethod == "GAUSSIAN_C" {
					mean = sum / sumWeight
				} else {
					mean = sum / (float64(blockSize) * float64(blockSize))
				}

				threshold := mean - C
				pixel := grayImg.GrayAt(x, y).Y

				var newPixel uint8
				switch thresholdType {
				case "BINARY":
					if float64(pixel) > threshold {
						newPixel = uint8(maxValue)
					} else {
						newPixel = 0
					}
				case "BINARY_INV":
					if float64(pixel) > threshold {
						newPixel = 0
					} else {
						newPixel = uint8(maxValue)
					}
				}

				dstImg.SetGray(x, y, color.Gray{Y: newPixel})
			}
		}(y)
	}
	wg.Wait()
	return dstImg
}

func ApplyBinarization(img *image.NRGBA, threshold int) *image.Gray {
	bounds := img.Bounds()
	grayImg := image.NewGray(bounds)
	w := bounds.Dx()
	h := bounds.Dy()
	for y := 0; y < h; y++ {
		srcRow := y * img.Stride
		dstRow := y * grayImg.Stride
		for x := 0; x < w; x++ {
			off := srcRow + x*4
			if int(nrgbaLuma(img.Pix[off], img.Pix[off+1], img.Pix[off+2])) > threshold {
				grayImg.Pix[dstRow+x] = 255
			} else {
				grayImg.Pix[dstRow+x] = 0
			}
		}
	}
	return grayImg
}

func compareColorsInSequence(img *image.NRGBA, x, y int, infos []colorInfo) bool {
	width := img.Rect.Dx()
	height := img.Rect.Dy()
	pix := img.Pix
	stride := img.Stride
	for _, info := range infos {
		offsetX := x + info.x
		offsetY := y + info.y
		if offsetX < 0 || offsetY < 0 || offsetX >= width || offsetY >= height {
			return false
		}
		idx := offsetY*stride + offsetX*4
		c1 := color.NRGBA{R: pix[idx], G: pix[idx+1], B: pix[idx+2], A: pix[idx+3]}
		if !isColorMatch(c1, info.c2, info.c3) {
			return false
		}
	}
	return true
}

// 解析偏移和颜色为 colorInfo 切片
func parseRemainingColors(arr []string, sim float32) []colorInfo {
	var infos []colorInfo
	for i := 0; i < len(arr); i += 3 {
		offsetX, _ := strconv.Atoi(arr[i])
		offsetY, _ := strconv.Atoi(arr[i+1])
		c2, c3 := str2color(arr[i+2], sim)
		infos = append(infos, colorInfo{x: offsetX, y: offsetY, c2: c2, c3: c3})
	}
	return infos
}

func getPixFromData(pixData *[]byte, dataWidth, x, y int) color.NRGBA {
	idx := (y*dataWidth + x) * 4
	return color.NRGBA{
		R: (*pixData)[idx],
		G: (*pixData)[idx+1],
		B: (*pixData)[idx+2],
		A: (*pixData)[idx+3],
	}
}

// 判断两个颜色是否相似 基础颜色 要判断的颜色 偏色
func isColorMatch(c1, c2, c3 color.NRGBA) bool {
	return absDiff(c1.R, c2.R) <= c3.R && absDiff(c1.G, c2.G) <= c3.G && absDiff(c1.B, c2.B) <= c3.B
}

// 计算两个 uint8 之间的差值
func absDiff(a, b uint8) uint8 {
	if a > b {
		return a - b
	}
	return b - a
}

// 返回基础颜色和偏色,如果有相似度则返回的偏色为和相似度计算之后的偏色值
func str2color(colorStr string, sim float32) (color.NRGBA, color.NRGBA) {
	var tolerance uint8
	if sim > 0 {
		tolerance = uint8((1.0 - sim) * 255)
	}
	arr := strings.Split(colorStr, "-")
	s := arr[0]
	r, _ := strconv.ParseUint(s[0:2], 16, 8)
	g, _ := strconv.ParseUint(s[2:4], 16, 8)
	b, _ := strconv.ParseUint(s[4:6], 16, 8)
	color1 := color.NRGBA{uint8(r), uint8(g), uint8(b), 255}
	var color2 color.NRGBA
	if len(arr) > 1 {
		s := arr[1]
		r, _ := strconv.ParseUint(s[0:2], 16, 8)
		g, _ := strconv.ParseUint(s[2:4], 16, 8)
		b, _ := strconv.ParseUint(s[4:6], 16, 8)
		color2 = color.NRGBA{uint8(r) + tolerance, uint8(g) + tolerance, uint8(b) + tolerance, 255}
	} else {
		color2 = color.NRGBA{tolerance, tolerance, tolerance, 255}
	}
	return color1, color2
}

// 生成遍历的范围和步进方向
func genRange(dir, x1, y1, x2, y2 int) opRange2D {
	var rng opRange2D
	switch dir {
	case 0: // 从左到右，从上到下
		rng = opRange2D{x1, x2, y1, y2, 1, 1}
	case 1: // 从右到左，从上到下
		rng = opRange2D{x2 - 1, x1 - 1, y1, y2, -1, 1}
	case 2: // 从左到右，从下到上
		rng = opRange2D{x1, x2, y2 - 1, y1 - 1, 1, -1}
	case 3: // 从右到左，从下到上
		rng = opRange2D{x2 - 1, x1 - 1, y2 - 1, y1 - 1, -1, -1}
	}
	return rng
}

const (
	maxTemplateCacheEntries = 128
	maxTemplateCacheBytes   = 16 << 20
	maxPooledScoreElems     = 4 << 20 // 16 MiB float32
)

var (
	templateCacheMu    sync.RWMutex
	templateCache      = make(map[[32]byte]*image.NRGBA)
	templateCacheOrder [][32]byte
	templateCacheBytes int
	scoreBufPool       sync.Pool
)

func decodeTemplateCached(b []byte) *image.NRGBA {
	if len(b) == 0 {
		return nil
	}
	key := sha256.Sum256(b)
	templateCacheMu.RLock()
	cached := templateCache[key]
	templateCacheMu.RUnlock()
	if cached != nil {
		return cached
	}
	decoded := ReadFromBytes(b)
	if decoded == nil || len(decoded.Pix) > maxTemplateCacheBytes {
		return decoded
	}
	templateCacheMu.Lock()
	if existing := templateCache[key]; existing != nil {
		templateCacheMu.Unlock()
		return existing
	}
	for len(templateCacheOrder) >= maxTemplateCacheEntries || templateCacheBytes+len(decoded.Pix) > maxTemplateCacheBytes {
		if len(templateCacheOrder) == 0 {
			break
		}
		oldest := templateCacheOrder[0]
		templateCacheOrder = templateCacheOrder[1:]
		if victim := templateCache[oldest]; victim != nil {
			templateCacheBytes -= len(victim.Pix)
			delete(templateCache, oldest)
		}
	}
	templateCache[key] = decoded
	templateCacheOrder = append(templateCacheOrder, key)
	templateCacheBytes += len(decoded.Pix)
	templateCacheMu.Unlock()
	return decoded
}

// FindImage returns the best non-scaled template match in a screen region.
func FindImage(x1, y1, x2, y2 int, template *[]byte, isGray, isTransparent bool, sim float32, displayId ...int) (int, int) {
	core.WaitIfPaused()
	if template == nil || len(*template) == 0 || math.IsNaN(float64(sim)) {
		return -1, -1
	}
	decoded := decodeTemplateCached(*template)
	if decoded == nil {
		return -1, -1
	}
	var pts []Point
	core.WithScreenFrame(core.ResolveDisplayID(displayId...), func(src *image.NRGBA) {
		view, ox, oy := screenSubView(src, x1, y1, x2, y2)
		if view != nil {
			pts = matchDecodedImage(view, ox, oy, decoded, isGray, isTransparent, sim, false)
		}
	})
	return firstMatch(pts)
}

// FindImageFromResource uses the same matcher with a preloaded image resource.
func FindImageFromResource(x1, y1, x2, y2 int, name string, isGray, isTransparent bool, sim float32, displayId ...int) (int, int) {
	core.WaitIfPaused()
	template := resource.ImageNRGBA(name)
	if template == nil {
		return -1, -1
	}
	var pts []Point
	core.WithScreenFrame(core.ResolveDisplayID(displayId...), func(src *image.NRGBA) {
		view, ox, oy := screenSubView(src, x1, y1, x2, y2)
		if view != nil {
			pts = matchDecodedImage(view, ox, oy, template, isGray, isTransparent, sim, false)
		}
	})
	return firstMatch(pts)
}

// FindImageFromImage searches in memory; coordinates are relative to the image origin.
func FindImageFromImage(img *image.NRGBA, template *[]byte, isGray, isTransparent bool, sim float32) (int, int) {
	core.WaitIfPaused()
	return firstMatch(matchImage(img, 0, 0, template, isGray, isTransparent, sim, false))
}

// FindImageAll returns non-overlapping matches in descending similarity order.
func FindImageAll(x1, y1, x2, y2 int, template *[]byte, isGray, isTransparent bool, sim float32, displayId ...int) []Point {
	core.WaitIfPaused()
	if template == nil || len(*template) == 0 || math.IsNaN(float64(sim)) {
		return nil
	}
	decoded := decodeTemplateCached(*template)
	if decoded == nil {
		return nil
	}
	var pts []Point
	core.WithScreenFrame(core.ResolveDisplayID(displayId...), func(src *image.NRGBA) {
		view, ox, oy := screenSubView(src, x1, y1, x2, y2)
		if view != nil {
			pts = matchDecodedImage(view, ox, oy, decoded, isGray, isTransparent, sim, true)
		}
	})
	return pts
}

func firstMatch(p []Point) (int, int) {
	if len(p) == 0 {
		return -1, -1
	}
	return p[0].X, p[0].Y
}

func matchLayout(im *image.NRGBA) bool {
	if im == nil {
		return false
	}
	w, h := im.Rect.Dx(), im.Rect.Dy()
	return w > 0 && h > 0 && w <= math.MaxInt32/4 && h <= math.MaxInt32 && im.Stride >= 4*w && im.Stride <= math.MaxInt32 && len(im.Pix) >= 4*w && h-1 <= (len(im.Pix)-4*w)/im.Stride
}

func matchImage(img *image.NRGBA, ox, oy int, b *[]byte, gray, key bool, sim float32, all bool) []Point {
	if !matchLayout(img) || b == nil || len(*b) == 0 || math.IsNaN(float64(sim)) {
		return nil
	}
	return matchDecodedImage(img, ox, oy, decodeTemplateCached(*b), gray, key, sim, all)
}

// 资源找图直接复用只读模板，普通字节模板走 SHA256 缓存解码，score 缓冲区复用 sync.Pool。
func matchDecodedImage(img *image.NRGBA, ox, oy int, t *image.NRGBA, gray, key bool, sim float32, all bool) []Point {
	if !matchLayout(img) || !matchLayout(t) || math.IsNaN(float64(sim)) {
		return nil
	}
	w, h, tw, th := img.Rect.Dx(), img.Rect.Dy(), t.Rect.Dx(), t.Rect.Dy()
	nx, ny := w-tw+1, h-th+1
	if nx <= 0 || ny <= 0 || int64(nx)*int64(ny) > math.MaxInt32/4 || int64(tw)*int64(th) > math.MaxInt32/4 {
		return nil
	}
	defer workbudget.Enter()()
	var g, k C.int
	if gray {
		g = 1
	}
	if key {
		k = 1
	}
	need := nx * ny
	var scores []float32
	if pooled, ok := scoreBufPool.Get().(*[]float32); ok && cap(*pooled) >= need {
		scores = (*pooled)[:need]
		defer scoreBufPool.Put(pooled)
	} else {
		scores = make([]float32, need)
		if need <= maxPooledScoreElems {
			buf := scores
			defer scoreBufPool.Put(&buf)
		}
	}
	threshold := float32(.5) + sim*.5
	if C.ag_match((*C.uint8_t)(unsafe.Pointer(&img.Pix[0])), C.int(w), C.int(h), C.int(img.Stride), (*C.uint8_t)(unsafe.Pointer(&t.Pix[0])), C.int(tw), C.int(th), C.int(t.Stride), g, k, (*C.float)(unsafe.Pointer(&scores[0]))) == 0 {
		return nil
	}
	if !all {
		best := -1
		for i, v := range scores {
			if v >= threshold && (best < 0 || v > scores[best]) {
				best = i
			}
		}
		if best < 0 {
			return nil
		}
		return []Point{{X: ox + best%nx, Y: oy + best/nx}}
	}
	var indices []int
	for i, v := range scores {
		if v >= threshold {
			indices = append(indices, i)
		}
	}
	sort.Slice(indices, func(i, j int) bool {
		a, b := indices[i], indices[j]
		if scores[a] == scores[b] {
			return a < b
		}
		return scores[a] > scores[b]
	})
	var out []Point
	for _, i := range indices {
		if math.IsInf(float64(scores[i]), -1) {
			continue
		}
		x, y := i%nx, i/nx
		out = append(out, Point{X: ox + x, Y: oy + y})
		l, r := max(0, x-tw+1), min(nx, x+tw)
		for row := max(0, y-th+1); row < min(ny, y+th); row++ {
			s := scores[row*nx+l : row*nx+r]
			for j := range s {
				s[j] = float32(math.Inf(-1))
			}
		}
	}
	return out
}
