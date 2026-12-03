package images

/*
#cgo CFLAGS: -O3 -fvisibility=hidden
#include "match.h"
*/
import "C"

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"github.com/Dasongzi1366/AutoGo/resource"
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
	"time"
	"unsafe"

	"github.com/Dasongzi1366/AutoGo/core"
	"github.com/Dasongzi1366/AutoGo/images/bmp"
	"github.com/Dasongzi1366/AutoGo/images/imaging"
)

type screenCapture struct {
	img        *image.NRGBA // Immutable after publication; never exposed to callers.
	fallback   *image.NRGBA // Requested media reply, not yet published by screenImage.
	main       core.MainScreenState
	capturedAt time.Time // Successful capture completion; cache reads never extend this window.
}

const captureReuseWindow = 15 * time.Millisecond

var (
	capImages    = make(map[int]*screenCapture)
	capMu        sync.RWMutex

)

func init() {
	core.RawFrameSetSink(receiveFrame)
}

// Native delivery is used only for lifecycle events and explicitly requested
// host fallback images. It never takes the per-display acquisition lock held by the requester.
func receiveFrame(src []byte, width, height, stride, displayId int) func() {
	if displayId < 0 {
		return nil
	}
	capMu.Lock()
	if src == nil || width <= 0 || height <= 0 {
		delete(capImages, displayId)
		capMu.Unlock()
		return nil
	}
	if width > len(src)/4 || stride < width*4 || height > len(src)/stride {
		capMu.Unlock()
		return nil
	}
	capture := capImages[displayId]
	if capture == nil {
		capture = &screenCapture{}
		capImages[displayId] = capture
	}
	capMu.Unlock()
	return func() {
		img := image.NewNRGBA(image.Rect(0, 0, width, height))
		for row := 0; row < height; row++ {
			copy(img.Pix[row*img.Stride:(row+1)*img.Stride], src[row*stride:row*stride+img.Stride])
		}
		capMu.Lock()
		if capImages[displayId] == capture {
			capture.fallback = img
		}
		capMu.Unlock()
	}
}

// screenImage acquires one consistent frame per operation. Consumers must only
// read it; subsequent updates replace storage instead of overwriting old pixels.
func screenImage(displayId int) *image.NRGBA {
	if displayId < 0 {
		return nil
	}
	core.Mutex.Lock(displayId)
	defer core.Mutex.Unlock(displayId)
	var retired <-chan struct{}
	if displayId > 0 {
		retired = core.RawFrameGeneration(displayId)
		if retired == nil {
			return nil
		}
	}
	capMu.Lock()
	capture := capImages[displayId]
	if capture == nil {
		capture = &screenCapture{}
		capImages[displayId] = capture
	}
	previous, key := capture.img, capture.main
	// This local fast path does not query native dirty state or remote metadata.
	// Invalidation still wins; each display owns its own completion timestamp.
	select {
	case <-retired:
		delete(capImages, displayId)
		capMu.Unlock()
		return nil
	default:
	}
	if previous != nil && !capture.capturedAt.IsZero() && time.Since(capture.capturedAt) < captureReuseWindow {
		capMu.Unlock()
		return previous
	}
	capMu.Unlock()

	var img *image.NRGBA
	var state core.MainScreenState
	var err error
	if displayId == 0 {
		state = core.MainCaptureState()
		if state.Ready && state.HasDirty && previous != nil && key.HasDirty &&
			state.Dirty == key.Dirty && state.Epoch == key.Epoch && state.Geometry == key.Geometry {
			capMu.RLock()
			current := capImages[0] == capture
			capMu.RUnlock()
			if current {
				return previous
			}
			return nil
		}
		var m core.MainCaptureInfo
		img, m, err = core.CaptureMainScreen()
		// Never bind a post-render dirty count to these pixels. If state changes
		// during render, the next request will conservatively render again.
		state.HasDirty = state.Ready && state.HasDirty && state.Geometry == [4]int{m.Width, m.Height, m.Stride, m.Rotation / 90}
	} else {
		var m core.VirtualCaptureInfo
		img, m, err = core.CaptureVirtualScreen(displayId)
		if err != nil && m.Status == -1 && m.HasSource {
			core.LogE("AutoGoImages", "direct source capture unsupported; requesting host snapshot fallback")
			capMu.Lock()
			capture.fallback = nil
			capMu.Unlock()
			if core.VdisplayCaptureNow(displayId) {
				capMu.Lock()
				if capImages[displayId] == capture {
					img = capture.fallback
					capture.fallback = nil
				}
				capMu.Unlock()
				if img != nil {
					err = nil
				}
			}
		}
	}
	// Compare immutable pixels outside the shared metadata lock so other displays
	// can read their cache or publish while this display checks a large frame.
	changed := img != nil && (previous == nil || previous.Rect != img.Rect || !bytes.Equal(previous.Pix, img.Pix))
	if img != nil && !changed {
		img = previous
	}
	capMu.Lock()
	defer capMu.Unlock()
	if capImages[displayId] != capture {
		return nil
	}
	select {
	case <-retired:
		delete(capImages, displayId)
		return nil
	default:
	}
	if err != nil || img == nil {
		delete(capImages, displayId)
		if err != nil {
			core.LogE("AutoGoImages", err.Error())
		}
		return nil
	}
	capture.img, capture.main, capture.fallback = img, state, nil
	capture.capturedAt = time.Now()
	return img
}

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

type opRange2D struct {
	x1, x2, y1, y2, stepX, stepY int
}

// CaptureScreen synchronously refreshes the selected screen and returns independent
// pixels. For 15 ms after a successful capture, each display reuses its internal
// frame without querying native state. After that, main-screen dirty hits avoid
// render/readback; virtual screens capture because no change token is verified.
// Cache reads do not extend the window. Returned pixels are always independent.
// Failure outside the reuse window returns nil, not old pixels.
func CaptureScreen(x1, y1, x2, y2, displayId int) *image.NRGBA {
	capimg := screenImage(displayId)
	if capimg == nil {
		return nil
	}
	width1 := capimg.Rect.Dx()
	height1 := capimg.Rect.Dy()
	if x2 == 0 || x2 > width1 {
		x2 = width1
	}
	if y2 == 0 || y2 > height1 {
		y2 = height1
	}

	if x1 < 0 || y1 < 0 || x2 > width1 || y2 > height1 || x1 >= x2 || y1 >= y2 {
		return nil
	}

	if x1 == 0 && y1 == 0 && x2 == width1 && y2 == height1 {
		img := image.NewNRGBA(capimg.Rect)
		copy(img.Pix, capimg.Pix)
		return img
	}
	width2 := x2 - x1
	height2 := y2 - y1
	img := image.NewNRGBA(image.Rect(0, 0, width2, height2))
	for y := 0; y < height2; y++ {
		srcOffset := (y1+y)*capimg.Stride + x1*4
		destOffset := y * img.Stride
		copy(img.Pix[destOffset:], capimg.Pix[srcOffset:srcOffset+width2*4])
	}
	return img
}

func Pixel(x, y, displayId int) string {
	capimg := screenImage(displayId)
	if capimg == nil {
		return ""
	}
	c := capimg.At(x, y).(color.NRGBA)
	return fmt.Sprintf("%02X%02X%02X", c.R, c.G, c.B)
}

func CmpColor(x, y int, colorStr string, sim float32, displayId int) bool {
	colorStr = strings.ReplaceAll(colorStr, "[", "")
	colorStr = strings.ReplaceAll(colorStr, "]", "")
	colorStr = strings.ReplaceAll(colorStr, "#", "")
	colorStr = strings.ReplaceAll(colorStr, " ", "")
	colorStr = strings.ReplaceAll(colorStr, `"`, "")
	capimg := screenImage(displayId)
	if capimg == nil {
		return false
	}
	c1 := capimg.At(x, y).(color.NRGBA)

	arr := strings.Split(colorStr, "|")
	for _, str := range arr {
		c2, c3 := str2color(str, sim)
		if isColorMatch(c1, c2, c3) {
			return true
		}
	}

	return false
}

func FindColor(x1, y1, x2, y2 int, colorStr string, sim float32, dir, displayId int) (int, int) {
	img := CaptureScreen(x1, y1, x2, y2, displayId)
	if img == nil {
		return -1, -1
	}

	width := img.Rect.Dx()
	height := img.Rect.Dy()

	var c2s, c3s []color.NRGBA
	arr := strings.Split(colorStr, "|")
	for _, str := range arr {
		c2, c3 := str2color(str, sim)
		c2s = append(c2s, c2)
		c3s = append(c3s, c3)
	}

	// 生成遍历的范围和方向
	rng := genRange(dir, 0, 0, width, height)

	for i := rng.y1; i != rng.y2; i += rng.stepY {
		for j := rng.x1; j != rng.x2; j += rng.stepX {
			c1 := getPixFromData(&img.Pix, width, j, i)
			for t := 0; t < len(c2s); t++ {
				if isColorMatch(c1, c2s[t], c3s[t]) {
					return j + x1, i + y1
				}
			}
		}
	}

	return -1, -1
}

func GetColorCountInRegion(x1, y1, x2, y2 int, colorStr string, sim float32, displayId int) int {
	colorStr = strings.ReplaceAll(colorStr, "[", "")
	colorStr = strings.ReplaceAll(colorStr, "]", "")
	colorStr = strings.ReplaceAll(colorStr, "#", "")
	colorStr = strings.ReplaceAll(colorStr, " ", "")
	colorStr = strings.ReplaceAll(colorStr, `"`, "")
	img := CaptureScreen(x1, y1, x2, y2, displayId)
	if img == nil {
		return 0
	}
	width := img.Rect.Dx()
	height := img.Rect.Dy()
	var c2s, c3s []color.NRGBA
	arr := strings.Split(colorStr, "|")
	for _, str := range arr {
		c2, c3 := str2color(str, sim)
		c2s = append(c2s, c2)
		c3s = append(c3s, c3)
	}
	s := 0
	for i := 0; i < height; i++ {
		for j := 0; j < width; j++ {
			c1 := getPixFromData(&img.Pix, width, j, i)
			for t := 0; t < len(c2s); t++ {
				if isColorMatch(c1, c2s[t], c3s[t]) {
					s++
					break
				}
			}
		}
	}
	return s
}

func DetectsMultiColors(colors string, sim float32, displayId int) bool {
	colors = strings.ReplaceAll(colors, "[", "")
	colors = strings.ReplaceAll(colors, "]", "")
	colors = strings.ReplaceAll(colors, "#", "")
	colors = strings.ReplaceAll(colors, " ", "")
	colors = strings.ReplaceAll(colors, `"`, "")
	arr := strings.Split(colors, ",")
	if len(arr) < 3 || len(arr)%3 != 0 {
		return false
	}
	capimg := screenImage(displayId)
	if capimg == nil {
		return false
	}
	for i := 0; i < len(arr); i += 3 {
		offsetX, _ := strconv.Atoi(arr[i])
		offsetY, _ := strconv.Atoi(arr[i+1])
		c2, c3 := str2color(arr[i+2], sim)
		c1 := capimg.At(offsetX, offsetY).(color.NRGBA)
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
//
// 返回值：
//   - bool: 所有点符合颜色要求时返回 true；资源缺失、记录无效或不匹配时返回 false。
//
// 颜色坐标和相似度使用保存的资源参数，匹配逻辑与 DetectsMultiColors 一致。
// The saved display ID selects the screen to inspect.
func DetectsMultiColorsFromResource(name string) bool {
	p, ok := resource.CompareColors(name)
	if !ok {
		return false
	}
	return DetectsMultiColors(p.Colors, p.Sim, p.DisplayID)
}

func FindMultiColors(x1, y1, x2, y2 int, colors string, sim float32, dir, displayId int) (int, int) {
	points := findMultiColors(x1, y1, x2, y2, colors, sim, dir, displayId, 1)
	if len(points) == 0 {
		return -1, -1
	}
	return points[0].X, points[0].Y
}

// FindMultiColorsFromResource 使用资源中的点阵参数进行多点找色。
//
// 参数：
//   - name: find-colors.txt 中等号左侧的资源名称。
//
// 返回值：
//   - (int, int): 找到的第一个基准点坐标；资源缺失、记录无效或未找到时返回 (-1, -1)。
//
// 查找范围、颜色序列、相似度和方向均使用保存的资源参数，匹配逻辑与 FindMultiColors 一致。
// The saved display ID selects the screen to inspect.
func FindMultiColorsFromResource(name string) (int, int) {
	p, ok := resource.FindColors(name)
	if !ok {
		return -1, -1
	}
	return FindMultiColors(p.X1, p.Y1, p.X2, p.Y2, p.Colors, p.Sim, p.Dir, p.DisplayID)
}

func FindMultiColorsAll(x1, y1, x2, y2 int, colors string, sim float32, dir, displayId int) []Point {
	return findMultiColors(x1, y1, x2, y2, colors, sim, dir, displayId, 0)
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

	img := CaptureScreen(x1, y1, x2, y2, displayId)
	if img == nil {
		return nil
	}

	width := img.Rect.Dx()
	height := img.Rect.Dy()
	rng := genRange(dir, 0, 0, width, height)
	var points []Point
	var matchedRects []matchRect

	for i := rng.y1; i != rng.y2; i += rng.stepY {
		for j := rng.x1; j != rng.x2; j += rng.stepX {
			if isPointInMatchedRects(j, i, matchedRects) {
				continue
			}
			c1 := getPixFromData(&img.Pix, width, j, i)
			if isColorMatch(c1, baseColor, baseTolerance) {
				if compareColorsInSequence(img, j, i, infos) {
					points = append(points, Point{X: j + x1, Y: i + y1})
					matchedRects = append(matchedRects, matchRect{
						left:   j + minOffsetX,
						top:    i + minOffsetY,
						right:  j + maxOffsetX,
						bottom: i + maxOffsetY,
					})
					if limit > 0 && len(points) >= limit {
						return points
					}
				}
			}
		}
	}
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
	newImg := image.NewNRGBA(image.Rect(0, 0, width, height))
	var wg sync.WaitGroup
	for y := 0; y < height; y++ {
		wg.Add(1)
		go func(y int) {
			defer wg.Done()
			for x := 0; x < width; x++ {
				srcIdx := (y1+y)*img.Stride + (x1+x)*4
				dstIdx := y*newImg.Stride + x*4
				copy(newImg.Pix[dstIdx:dstIdx+4], img.Pix[srcIdx:srcIdx+4])
			}
		}(y)
	}
	wg.Wait()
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

func Grayscale(img *image.NRGBA) *image.Gray {
	bounds := img.Bounds()
	grayImg := image.NewGray(bounds)
	var wg sync.WaitGroup
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		wg.Add(1)
		go func(y int) {
			defer wg.Done()
			for x := bounds.Min.X; x < bounds.Max.X; x++ {
				originalColor := img.At(x, y)
				grayColor := color.GrayModel.Convert(originalColor)
				grayImg.Set(x, y, grayColor)
			}
		}(y)
	}
	wg.Wait()
	return grayImg
}

func ApplyThreshold(img *image.NRGBA, threshold, maxVal int, typ string) *image.Gray {
	bounds := img.Bounds()
	grayImg := image.NewGray(bounds)
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			originalColor := color.GrayModel.Convert(img.At(x, y)).(color.Gray)
			pixel := originalColor.Y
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
			grayImg.Set(x, y, color.Gray{Y: newPixel})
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
	var wg sync.WaitGroup
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		wg.Add(1)
		go func(y int) {
			defer wg.Done()
			for x := bounds.Min.X; x < bounds.Max.X; x++ {
				originalColor := color.GrayModel.Convert(img.At(x, y)).(color.Gray)
				pixel := originalColor.Y
				var newPixel uint8
				if int(pixel) > threshold {
					newPixel = uint8(255)
				} else {
					newPixel = 0
				}
				grayImg.SetGray(x, y, color.Gray{Y: newPixel})
			}
		}(y)
	}
	wg.Wait()
	return grayImg
}

func compareColorsInSequence(img *image.NRGBA, x, y int, infos []colorInfo) bool {
	width := img.Rect.Dx()
	height := img.Rect.Dy()
	for _, info := range infos {
		offsetX := x + info.x
		offsetY := y + info.y
		if offsetX < 0 || offsetY < 0 || offsetX >= width || offsetY >= height {
			return false
		}
		c1 := img.At(offsetX, offsetY).(color.NRGBA)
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

// FindImage returns the best non-scaled template match in a screen region.
func FindImage(x1, y1, x2, y2 int, template *[]byte, isGray, isTransparent bool, sim float32, displayId int) (int, int) {
	return firstMatch(matchImage(CaptureScreen(x1, y1, x2, y2, displayId), x1, y1, template, isGray, isTransparent, sim, false))
}

// FindImageFromResource uses the same matcher with a preloaded image resource.
func FindImageFromResource(x1, y1, x2, y2 int, name string, isGray, isTransparent bool, sim float32, displayId int) (int, int) {
	b := resource.Image(name)
	if b == nil {
		return -1, -1
	}
	return FindImage(x1, y1, x2, y2, b, isGray, isTransparent, sim, displayId)
}

// FindImageFromImage searches in memory; coordinates are relative to the image origin.
func FindImageFromImage(img *image.NRGBA, template *[]byte, isGray, isTransparent bool, sim float32) (int, int) {
	return firstMatch(matchImage(img, 0, 0, template, isGray, isTransparent, sim, false))
}

// FindImageAll returns non-overlapping matches in descending similarity order.
func FindImageAll(x1, y1, x2, y2 int, template *[]byte, isGray, isTransparent bool, sim float32, displayId int) []Point {
	return matchImage(CaptureScreen(x1, y1, x2, y2, displayId), x1, y1, template, isGray, isTransparent, sim, true)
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
	t := ReadFromBytes(*b)
	if !matchLayout(t) {
		return nil
	}
	w, h, tw, th := img.Rect.Dx(), img.Rect.Dy(), t.Rect.Dx(), t.Rect.Dy()
	nx, ny := w-tw+1, h-th+1
	if nx <= 0 || ny <= 0 || int64(nx)*int64(ny) > math.MaxInt32/4 || int64(tw)*int64(th) > math.MaxInt32/4 {
		return nil
	}
	var g, k C.int
	if gray {
		g = 1
	}
	if key {
		k = 1
	}
	scores := make([]float32, nx*ny)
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
