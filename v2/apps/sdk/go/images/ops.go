// 图像处理补全（对标 AutoGo 2.x images 包里的阈值/自适应阈值/从图像找图）。
package images

import (
	"image"
	"image/color"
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

// ApplyAdaptiveThreshold 自适应阈值（method: "mean" / "gaussian"，gaussian 用均值近似）。
func ApplyAdaptiveThreshold(img *image.NRGBA, maxValue int, method string, blockSize, c int) *image.Gray {
	if img == nil {
		return nil
	}
	if blockSize < 3 {
		blockSize = 3
	}
	if blockSize%2 == 0 {
		blockSize++
	}
	g := Grayscale(img)
	w, h := g.Rect.Dx(), g.Rect.Dy()
	// 积分图
	W := w + 1
	sum := make([]int, W*(h+1))
	for y := 0; y < h; y++ {
		rs := 0
		for x := 0; x < w; x++ {
			rs += int(g.Pix[y*g.Stride+x])
			sum[(y+1)*W+(x+1)] = sum[y*W+(x+1)] + rs
		}
	}
	out := image.NewGray(image.Rect(0, 0, w, h))
	r := blockSize / 2
	for y := 0; y < h; y++ {
		y0, y1 := y-r, y+r
		if y0 < 0 {
			y0 = 0
		}
		if y1 >= h {
			y1 = h - 1
		}
		for x := 0; x < w; x++ {
			x0, x1 := x-r, x+r
			if x0 < 0 {
				x0 = 0
			}
			if x1 >= w {
				x1 = w - 1
			}
			area := (x1 - x0 + 1) * (y1 - y0 + 1)
			s := sum[(y1+1)*W+(x1+1)] - sum[y0*W+(x1+1)] - sum[(y1+1)*W+x0] + sum[y0*W+x0]
			mean := s / area
			v := int(g.Pix[y*g.Stride+x])
			if v > mean-c {
				v = maxValue
			} else {
				v = 0
			}
			out.Pix[y*out.Stride+x] = uint8(clamp255(v))
		}
	}
	_ = method
	return out
}

// GetColorCountInRegion 区域内命中该颜色的像素数（CountColor 的直白别名）。
func GetColorCountInRegion(x1, y1, x2, y2 int, color string, sim float64) int {
	return CountColor(x1, y1, x2, y2, color, sim)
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
