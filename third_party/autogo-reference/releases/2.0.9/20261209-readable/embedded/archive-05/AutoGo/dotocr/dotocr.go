package dotocr

import (
	image "image"
)

// SetDict 加载原始字库内容并返回唯一句柄，不再需要为字库指定名称。
//
// 参数：
//   - content：原始字库文本，每行一条模板记录，支持字库工具生成的注释头、BOM 和 CRLF 换行。
//
// 返回值：
// 当前进程内有效的正整数句柄；内容为空、格式无效、超过 4 MB 或句柄耗尽时返回 -1。
func SetDict(content string) (r0 int) { return }

// SetDictFromResource 从资源字库文件加载原始内容并返回唯一句柄。资源位于项目的 resources/autogo.rc 中。
//
// 参数：
//   - filename：TXT 字库资源文件名；传入空字符串时加载默认的 fonts.txt。
//
// 返回值：
// 当前进程内有效的正整数句柄；资源缺失、内容为空或格式无效时返回 -1。
func SetDictFromResource(filename string) (r0 int) { return }

// Ocr 在屏幕指定区域中进行 OCR 文字识别。
//
// 参数：
//   - x1：区域左上角的 x 坐标。
//   - y1：区域左上角的 y 坐标。
//   - x2：区域右下角的 x 坐标，为 0 时使用屏幕最大宽度。
//   - y2：区域右下角的 y 坐标，为 0 时使用屏幕最大高度。
//   - threshold：阈值字符串，例如 "ffffff-101010"。
//   - sim：匹配相似度阈值，范围为 0.0 到 1.0。
//   - asJSON：是否以 JSON 数组字符串返回结果。
//   - dictHandle：SetDict 或 SetDictFromResource 返回的有效字库句柄。
//   - displayId：可选，默认 0（主屏幕），虚拟屏传对应的屏幕 ID。
//
// 返回值：
// 识别结果字符串；无效句柄、无效图像或没有匹配结果时返回空字符串。asJSON 为 true 时返回原有 JSON 数组格式。
func Ocr(x1, y1, x2, y2 int, threshold string, sim float32, asJSON bool, dictHandle int, displayId ...int) (r0 string) {
	return
}

// OcrFromImage 在图像对象中进行 OCR 文字识别。
//
// 参数：
//   - img：待处理的图像对象。
//   - threshold：阈值字符串，例如 "ffffff-101010"。
//   - sim：匹配相似度阈值，范围为 0.0 到 1.0。
//   - asJSON：是否以 JSON 数组字符串返回结果。
//   - dictHandle：SetDict 或 SetDictFromResource 返回的有效字库句柄。
//
// 返回值：
// 识别结果字符串；无效句柄、无效图像或没有匹配结果时返回空字符串。asJSON 为 true 时返回原有 JSON 数组格式。
func OcrFromImage(img *image.NRGBA, threshold string, sim float32, asJSON bool, dictHandle int) (r0 string) {
	return
}

// OcrFromBase64 在Base64 图像数据中进行 OCR 文字识别。
//
// 参数：
//   - b64：Base64 编码的图像数据。
//   - threshold：阈值字符串，例如 "ffffff-101010"。
//   - sim：匹配相似度阈值，范围为 0.0 到 1.0。
//   - asJSON：是否以 JSON 数组字符串返回结果。
//   - dictHandle：SetDict 或 SetDictFromResource 返回的有效字库句柄。
//
// 返回值：
// 识别结果字符串；无效句柄、无效图像或没有匹配结果时返回空字符串。asJSON 为 true 时返回原有 JSON 数组格式。
func OcrFromBase64(b64 string, threshold string, sim float32, asJSON bool, dictHandle int) (r0 string) {
	return
}

// OcrFromPath 在图像文件中进行 OCR 文字识别。
//
// 参数：
//   - path：图像文件路径。
//   - threshold：阈值字符串，例如 "ffffff-101010"。
//   - sim：匹配相似度阈值，范围为 0.0 到 1.0。
//   - asJSON：是否以 JSON 数组字符串返回结果。
//   - dictHandle：SetDict 或 SetDictFromResource 返回的有效字库句柄。
//
// 返回值：
// 识别结果字符串；无效句柄、无效图像或没有匹配结果时返回空字符串。asJSON 为 true 时返回原有 JSON 数组格式。
func OcrFromPath(path string, threshold string, sim float32, asJSON bool, dictHandle int) (r0 string) {
	return
}

// FindStr 在屏幕指定区域中查找指定字符串的位置。
//
// 参数：
//   - x1：区域左上角的 x 坐标。
//   - y1：区域左上角的 y 坐标。
//   - x2：区域右下角的 x 坐标，为 0 时使用屏幕最大宽度。
//   - y2：区域右下角的 y 坐标，为 0 时使用屏幕最大高度。
//   - text：要查找的字符串。
//   - threshold：阈值字符串，例如 "ffffff-101010"。
//   - sim：匹配相似度阈值，范围为 0.0 到 1.0。
//   - dictHandle：SetDict 或 SetDictFromResource 返回的有效字库句柄。
//   - displayId：可选，默认 0（主屏幕），虚拟屏传对应的屏幕 ID。
//
// 返回值：
// 匹配位置的坐标 (x, y)；无效句柄、无效图像或未找到时返回 (-1, -1)。
func FindStr(x1, y1, x2, y2 int, text, threshold string, sim float32, dictHandle int, displayId ...int) (r0 int, r1 int) {
	return
}

// FindStrFromImage 在图像对象中查找指定字符串的位置。
//
// 参数：
//   - img：待处理的图像对象。
//   - text：要查找的字符串。
//   - threshold：阈值字符串，例如 "ffffff-101010"。
//   - sim：匹配相似度阈值，范围为 0.0 到 1.0。
//   - dictHandle：SetDict 或 SetDictFromResource 返回的有效字库句柄。
//
// 返回值：
// 匹配位置的坐标 (x, y)；无效句柄、无效图像或未找到时返回 (-1, -1)。
func FindStrFromImage(img *image.NRGBA, text, threshold string, sim float32, dictHandle int) (r0 int, r1 int) {
	return
}

// FindStrFromBase64 在Base64 图像数据中查找指定字符串的位置。
//
// 参数：
//   - b64：Base64 编码的图像数据。
//   - text：要查找的字符串。
//   - threshold：阈值字符串，例如 "ffffff-101010"。
//   - sim：匹配相似度阈值，范围为 0.0 到 1.0。
//   - dictHandle：SetDict 或 SetDictFromResource 返回的有效字库句柄。
//
// 返回值：
// 匹配位置的坐标 (x, y)；无效句柄、无效图像或未找到时返回 (-1, -1)。
func FindStrFromBase64(b64 string, text, threshold string, sim float32, dictHandle int) (r0 int, r1 int) {
	return
}

// FindStrFromPath 在图像文件中查找指定字符串的位置。
//
// 参数：
//   - path：图像文件路径。
//   - text：要查找的字符串。
//   - threshold：阈值字符串，例如 "ffffff-101010"。
//   - sim：匹配相似度阈值，范围为 0.0 到 1.0。
//   - dictHandle：SetDict 或 SetDictFromResource 返回的有效字库句柄。
//
// 返回值：
// 匹配位置的坐标 (x, y)；无效句柄、无效图像或未找到时返回 (-1, -1)。
func FindStrFromPath(path string, text, threshold string, sim float32, dictHandle int) (r0 int, r1 int) {
	return
}

type glyph struct {
}

type dictionary struct {
}

type hit struct {
}
