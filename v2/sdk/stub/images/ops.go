// 图像处理补全（对标 AutoGo 2.x images 包里的阈值/自适应阈值/从图像找图）。
package images

import (
	"image"
	"image/color"
)

// FindImageFromImage 在给定 NRGBA 图像里找模板（不抓屏）。
func FindImageFromImage(img *image.NRGBA, tpl []byte, thresh float64) Match { var r0 Match; return r0 }

// ApplyThreshold 阈值化（typ: binary / binary_inv / trunc / tozero / tozero_inv）。
func ApplyThreshold(img *image.NRGBA, thresh, maxVal int, typ string) *image.Gray {
	var r0 *image.Gray
	return r0
}

// binary

// ApplyBinarization 二值化（binary 的简写）。
func ApplyBinarization(img *image.NRGBA, thresh int) *image.Gray { var r0 *image.Gray; return r0 }

// ApplyAdaptiveThreshold computes a local mean or Gaussian threshold on the grayscale image.
func ApplyAdaptiveThreshold(img *image.NRGBA, maxValue float64, adaptiveMethod, thresholdType string, blockSize int, c float64) *image.Gray {
	var r0 *image.Gray
	return r0
}

// GetColorCountInRegion 区域内命中该颜色的像素数（CountColor 的直白别名）。
func GetColorCountInRegion(x1, y1, x2, y2 int, color string, sim float32, displayId int) int {
	var r0 int
	return r0
}

// EncodeToBase64 把图像编码成 base64（EncodeBase64 的别名）。
func EncodeToBase64(img *image.NRGBA, format string, quality int) string { var r0 string; return r0 }

// ColorAt 取像素颜色（NRGBA 简写）。
func ColorAt(img *image.NRGBA, x, y int) color.NRGBA { var r0 color.NRGBA; return r0 }

// FindColorFromImage returns the first matching pixel relative to the image origin.
func FindColorFromImage(img *image.NRGBA, color string, sim float64) (int, int) {
	var r0 int
	var r1 int
	return r0, r1
}
