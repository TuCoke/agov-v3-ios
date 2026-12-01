// 图像处理补全（对标 AutoGo 2.x images 包里的阈值/自适应阈值/从图像找图）。
package images

import (
	"image"
	"image/color"
	"math"
	"strings"

	"gomaton.dev/sdk/internal/frame"
)

// FindImageFromImage 在给定 NRGBA 图像里找模板（不抓屏）。
func FindImageFromImage(img *image.NRGBA, tpl []byte, thresh float64) Match {
	if img == nil {
		return Match{}
	}
	g := Grayscale(img)
	tg, tw, th, ok := decodeTpl(tpl)
	if !ok {
		return Match{}
	}
	return matchGrayC(g.Pix, g.Rect.Dx(), g.Rect.Dy(), tg, tw, th, thresh, false)
}

// ApplyThreshold 阈值化（typ: binary / binary_inv / trunc / tozero / tozero_inv）。
func ApplyThreshold(img *image.NRGBA, thresh, maxVal int, typ string) *image.Gray {
	if img == nil {
		return nil
	}
	g := Grayscale(img)
	w, h := g.Rect.Dx(), g.Rect.Dy()
	out := image.NewGray(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			v := int(g.Pix[y*g.Stride+x])
			switch typ {
			case "binary_inv":
				if v > thresh {
					v = 0
				} else {
					v = maxVal
				}
			case "trunc":
				if v > thresh {
					v = thresh
				}
			case "tozero":
				if v <= thresh {
					v = 0
				}
			case "tozero_inv":
				if v > thresh {
					v = 0
				}
			default: // binary
				if v > thresh {
					v = maxVal
				} else {
					v = 0
				}
			}
			out.Pix[y*out.Stride+x] = uint8(clamp255(v))
		}
	}
	return out
}

// ApplyBinarization 二值化（binary 的简写）。
func ApplyBinarization(img *image.NRGBA, thresh int) *image.Gray {
	return ApplyThreshold(img, thresh, 255, "binary")
}

// ApplyAdaptiveThreshold computes a local mean or Gaussian threshold on the grayscale image.
func ApplyAdaptiveThreshold(img *image.NRGBA, maxValue float64, adaptiveMethod, thresholdType string, blockSize int, c float64) *image.Gray {
	if img == nil || blockSize < 3 || blockSize%2 == 0 {
		return nil
	}
	g := Grayscale(img)
	out := image.NewGray(g.Bounds())
	if g.Bounds().Empty() {
		return out
	}
	var weights []float64
	switch strings.ToUpper(adaptiveMethod) {
	case "MEAN_C", "MEAN":
		weights = make([]float64, blockSize)
		for i := range weights {
			weights[i] = 1 / float64(blockSize)
		}
	case "GAUSSIAN_C", "GAUSSIAN":
		weights = gaussianWeights(blockSize)
	default:
		return nil
	}
	inverse := false
	switch strings.ToUpper(thresholdType) {
	case "BINARY":
	case "BINARY_INV":
		inverse = true
	default:
		return nil
	}
	w, h := g.Rect.Dx(), g.Rect.Dy()
	horizontal := make([]float64, w*h)
	radius := blockSize / 2
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			for i, k := range weights {
				horizontal[y*w+x] += k * float64(g.Pix[y*g.Stride+min(w-1, max(0, x+i-radius))])
			}
		}
	}
	value := uint8(math.RoundToEven(math.Min(255, math.Max(0, maxValue))))
	delta := math.Ceil(c)
	if inverse {
		delta = math.Floor(c)
	}
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			var local float64
			for i, k := range weights {
				local += k * horizontal[min(h-1, max(0, y+i-radius))*w+x]
			}
			above := float64(g.Pix[y*g.Stride+x])-math.RoundToEven(local) > -delta
			if above != inverse {
				out.Pix[y*out.Stride+x] = value
			}
		}
	}
	return out
}

// GetColorCountInRegion 区域内命中该颜色的像素数（CountColor 的直白别名）。
func GetColorCountInRegion(x1, y1, x2, y2 int, color string, sim float32, displayId int) int {
	rgb, w, h, err := frame.DisplayRGB(displayId)
	if err != nil {
		return 0
	}
	return countColor(rgb, w, h, x1, y1, x2, y2, parseList(color), simBase(float64(sim)))
}

// EncodeToBase64 把图像编码成 base64（EncodeBase64 的别名）。
func EncodeToBase64(img *image.NRGBA, format string, quality int) string {
	return EncodeBase64(img, format, quality)
}

// ColorAt 取像素颜色（NRGBA 简写）。
func ColorAt(img *image.NRGBA, x, y int) color.NRGBA {
	if img == nil || !(image.Point{x, y}).In(img.Rect) {
		return color.NRGBA{}
	}
	return img.NRGBAAt(x, y)
}

func clamp255(v int) int {
	if v < 0 {
		return 0
	}
	if v > 255 {
		return 255
	}
	return v
}

// FindColorFromImage returns the first matching pixel relative to the image origin.
func FindColorFromImage(img *image.NRGBA, color string, sim float64) (int, int) {
	if img == nil || img.Bounds().Empty() {
		return -1, -1
	}
	w, h := img.Bounds().Dx(), img.Bounds().Dy()
	return findColor(frame.ImageRGB(img), w, h, 0, 0, w, h, parseList(color), simBase(sim), 0)
}

func gaussianWeights(size int) []float64 {
	var weights []float64
	switch size {
	case 3:
		weights = []float64{1, 2, 1}
	case 5:
		weights = []float64{1, 4, 6, 4, 1}
	case 7:
		weights = []float64{2, 7, 14, 18, 14, 7, 2}
	case 9:
		weights = []float64{4, 13, 30, 51, 60, 51, 30, 13, 4}
	default:
		weights = make([]float64, size)
		sigma := 0.3*(float64(size-1)/2-1) + 0.8
		for i := range weights {
			x := float64(i - size/2)
			weights[i] = math.Exp(-x * x / (2 * sigma * sigma))
		}
	}
	sum := 0.
	for _, k := range weights {
		sum += k
	}
	for i := range weights {
		weights[i] /= sum
	}
	return weights
}
