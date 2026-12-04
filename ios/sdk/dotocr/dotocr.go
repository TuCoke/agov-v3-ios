//go:build ios

package dotocr

import (
	"gomaton.dev/sdk/internal/displayid"
	"image"
	"strings"

	"gomaton.dev/sdk/images"
	"gomaton.dev/sdk/resource"
)

// SetDict 加载字库内容并返回唯一句柄。
//
// 参数：
//   - content: 原始字库文本，每行一条模板记录，可包含字库工具生成的注释头。
//
// 返回值：
//   - int: 当前进程内有效的正整数句柄；内容为空、格式无效或超过大小限制时返回 -1。
//
// 后续 FindStr、Ocr 及其变体通过该句柄选择字库，不再接收字符串名称。
func SetDict(content string) int {
	return registerDictionary(content)
}

// SetDictFromResource 从资源字库文件加载内容并返回唯一句柄。
//
// 参数：
//   - filename: autogo.rc 中的 TXT 字库文件名；传入空字符串时加载 fonts.txt。
//
// 返回值：
//   - int: 当前进程内有效的正整数句柄；资源缺失、内容为空或格式无效时返回 -1。
//
// 字库内容复用 SetDict 校验和注册；每次成功加载都会创建独立句柄。
func SetDictFromResource(filename string) int {
	if strings.TrimSpace(filename) == "" {
		filename = "fonts.txt"
	}
	content, ok := resource.Text(filename)
	if !ok {
		return -1
	}
	return SetDict(content)
}

// Ocr 从屏幕指定区域进行 OCR 识别
//
// 参数说明：
//
//	x1, y1: 识别区域的左上角坐标
//	x2, y2: 识别区域的右下角坐标
//	threshold: 阈值字符串，例如 "ffffff-101010"
//	sim: 匹配相似度阈值（0.0 ~ 1.0），例如 0.8
//	asJSON: 是否以 json 格式返回
//	dictHandle: SetDict 或 SetDictFromResource 返回的字库句柄
//
// 返回值：
//
//	识别结果字符串（纯文本或 JSON 格式）
func Ocr(x1, y1, x2, y2 int, threshold string, sim float32, asJSON bool, dictHandle int, displayIDs ...int) string {
	displayId := displayid.First(displayIDs)
	dict, ok := lookupDictionary(dictHandle)
	if !ok {
		return ""
	}

	return ocr(images.CaptureScreen(x1, y1, x2, y2, displayId), x1, y1, threshold, sim, asJSON, dict)
}

// OcrFromImage 从图像对象进行 OCR 识别
//
// 参数说明：
//
//	img: NRGBA 格式的图像对象
//	threshold: 阈值字符串
//	sim: 匹配相似度阈值
//	asJSON: 是否以 json 格式返回
//	dictHandle: SetDict 或 SetDictFromResource 返回的字库句柄
//
// 返回值：
//
//	识别结果字符串
func OcrFromImage(img *image.NRGBA, threshold string, sim float32, asJSON bool, dictHandle int) string {
	dict, ok := lookupDictionary(dictHandle)
	if !ok {
		return ""
	}

	return ocr(img, 0, 0, threshold, sim, asJSON, dict)
}

// OcrFromBase64 从 Base64 编码的图像字符串进行 OCR 识别
//
// 参数说明：
//
//	b64: Base64 编码的图像数据
//	threshold: 阈值字符串
//	sim: 匹配相似度阈值
//	asJSON: 是否以 json 格式返回
//	dictHandle: SetDict 或 SetDictFromResource 返回的字库句柄
//
// 返回值：
//
//	识别结果字符串
func OcrFromBase64(b64 string, threshold string, sim float32, asJSON bool, dictHandle int) string {
	dict, ok := lookupDictionary(dictHandle)
	if !ok {
		return ""
	}

	return ocr(images.ReadFromBase64(b64), 0, 0, threshold, sim, asJSON, dict)
}

// OcrFromPath 从图像文件路径进行 OCR 识别
//
// 参数说明：
//
//	path: 图像文件路径
//	threshold: 阈值字符串
//	sim: 匹配相似度阈值
//	asJSON: 是否以 json 格式返回
//	dictHandle: SetDict 或 SetDictFromResource 返回的字库句柄
//
// 返回值：
//
//	识别结果字符串
func OcrFromPath(path string, threshold string, sim float32, asJSON bool, dictHandle int) string {
	dict, ok := lookupDictionary(dictHandle)
	if !ok {
		return ""
	}

	return ocr(images.ReadFromPath(path), 0, 0, threshold, sim, asJSON, dict)
}

// FindStr 在屏幕指定区域中查找指定字符串的位置
//
// 参数说明：
//
//	x1, y1: 查找区域的左上角坐标
//	x2, y2: 查找区域的右下角坐标
//	text: 要查找的字符串
//	threshold: 阈值字符串，例如 "ffffff-101010"
//	sim: 匹配相似度阈值
//	dictHandle: SetDict 或 SetDictFromResource 返回的字库句柄
//
// 返回值：
//
//	找到时返回字符串第一个字符的坐标 (x, y)，未找到返回 (-1, -1)
func FindStr(x1, y1, x2, y2 int, text, threshold string, sim float32, dictHandle int, displayIDs ...int) (int, int) {
	displayId := displayid.First(displayIDs)
	dict, ok := lookupDictionary(dictHandle)
	if !ok {
		return -1, -1
	}

	return findStr(images.CaptureScreen(x1, y1, x2, y2, displayId), x1, y1, text, threshold, sim, dict)
}

// FindStrFromImage 在图像对象中查找指定字符串的位置
//
// 参数说明：
//
//	img: NRGBA 格式的图像对象
//	text: 要查找的字符串
//	threshold: 阈值字符串
//	sim: 匹配相似度阈值
//	dictHandle: SetDict 或 SetDictFromResource 返回的字库句柄
//
// 返回值：
//
//	找到时返回字符串第一个字符的坐标 (x, y)，未找到返回 (-1, -1)
func FindStrFromImage(img *image.NRGBA, text, threshold string, sim float32, dictHandle int) (int, int) {
	dict, ok := lookupDictionary(dictHandle)
	if !ok {
		return -1, -1
	}

	return findStr(img, 0, 0, text, threshold, sim, dict)
}

// FindStrFromBase64 在 Base64 编码的图像中查找指定字符串的位置
//
// 参数说明：
//
//	b64: Base64 编码的图像数据
//	text: 要查找的字符串
//	threshold: 阈值字符串
//	sim: 匹配相似度阈值
//	dictHandle: SetDict 或 SetDictFromResource 返回的字库句柄
//
// 返回值：
//
//	找到时返回字符串第一个字符的坐标 (x, y)，未找到返回 (-1, -1)
func FindStrFromBase64(b64 string, text, threshold string, sim float32, dictHandle int) (int, int) {
	dict, ok := lookupDictionary(dictHandle)
	if !ok {
		return -1, -1
	}

	return findStr(images.ReadFromBase64(b64), 0, 0, text, threshold, sim, dict)
}

// FindStrFromPath 在图像文件中查找指定字符串的位置
//
// 参数说明：
//
//	path: 图像文件路径
//	text: 要查找的字符串
//	threshold: 阈值字符串
//	sim: 匹配相似度阈值
//	dictHandle: SetDict 或 SetDictFromResource 返回的字库句柄
//
// 返回值：
//
//	找到时返回字符串第一个字符的坐标 (x, y)，未找到返回 (-1, -1)
func FindStrFromPath(path string, text, threshold string, sim float32, dictHandle int) (int, int) {
	dict, ok := lookupDictionary(dictHandle)
	if !ok {
		return -1, -1
	}

	return findStr(images.ReadFromPath(path), 0, 0, text, threshold, sim, dict)
}
