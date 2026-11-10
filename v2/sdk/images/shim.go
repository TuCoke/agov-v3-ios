// 纯 Go 的找色/阈值/裁剪实现放在 imaging 包，这里只做转发。
//
// 【为什么拆包】这个包里有 cgo（模板匹配调 OpenCV），
// 而 iOS 侧只要纯算法部分；把纯算法放独立包，iOS 才能直接 import 而不带 cgo。
package images

import "autogov1/v2/sdk/imaging"

func Pixel(rgb []byte, w, h, x, y int) string { return imaging.Pixel(rgb, w, h, x, y) }

func CmpColor(rgb []byte, w, h, x, y int, colorStr string, sim float64) bool {
	return imaging.CmpColor(rgb, w, h, x, y, colorStr, sim)
}

func FindColor(rgb []byte, w, h, x1, y1, x2, y2 int, colorStr string, sim, dir float64) (int, int) {
	return imaging.FindColor(rgb, w, h, x1, y1, x2, y2, colorStr, sim, dir)
}

func GetColorCountInRegion(rgb []byte, w, h, x1, y1, x2, y2 int, colorStr string, sim float64) int {
	return imaging.GetColorCountInRegion(rgb, w, h, x1, y1, x2, y2, colorStr, sim)
}

func DetectsMultiColors(rgb []byte, w, h int, colors string, sim float64) bool {
	return imaging.DetectsMultiColors(rgb, w, h, colors, sim)
}

func FindMultiColors(rgb []byte, w, h, x1, y1, x2, y2 int, colors string, sim, dir float64) (int, int) {
	return imaging.FindMultiColors(rgb, w, h, x1, y1, x2, y2, colors, sim, dir)
}

func FindMultiColorsAll(rgb []byte, w, h, x1, y1, x2, y2 int, colors string, sim, dir float64) [][2]int {
	return imaging.FindMultiColorsAll(rgb, w, h, x1, y1, x2, y2, colors, sim, dir)
}

func Grayscale(rgb []byte, w, h int) []byte { return imaging.Grayscale(rgb, w, h) }

func Threshold(gray []byte, thresh, maxVal int, typ string) []byte {
	return imaging.Threshold(gray, thresh, maxVal, typ)
}

func Binarize(gray []byte, threshold int) []byte { return imaging.Binarize(gray, threshold) }

func AdaptiveThreshold(gray []byte, w, h, maxValue int, method, typ string, blockSize, c int) []byte {
	return imaging.AdaptiveThreshold(gray, w, h, maxValue, method, typ, blockSize, c)
}

func CropGray(gray []byte, w, h, x1, y1, x2, y2 int) ([]byte, int, int) {
	return imaging.CropGray(gray, w, h, x1, y1, x2, y2)
}