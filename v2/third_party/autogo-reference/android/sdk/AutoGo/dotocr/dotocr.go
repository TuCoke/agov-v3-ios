package dotocr

/*
#include "dotocr.h"
#include <stdlib.h>
#cgo arm64 LDFLAGS: -L../../resources/libs/arm64-v8a -lopencv_core -lopencv_imgproc -ldotocr
#cgo amd64 LDFLAGS: -L../../resources/libs/x86_64 -lopencv_core -lopencv_imgproc -ldotocr
#cgo 386 LDFLAGS: -L../../resources/libs/x86 -lopencv_core -lopencv_imgproc -ldotocr
*/
import "C"

import (
	"bufio"
	"encoding/hex"
	"image"
	"strconv"
	"strings"
	"sync"
	"unicode/utf8"
	"unsafe"

	"github.com/Dasongzi1366/AutoGo/images"
	"github.com/Dasongzi1366/AutoGo/resource"
)

// Handles are process-local and never reused. Native names stay private.
var dictRegistry = struct {
	sync.RWMutex
	next  int
	names map[int]string
}{names: make(map[int]string)}
var nativeDictMu sync.Mutex

func validDictionary(content string) bool {
	if len(content) == 0 || len(content) > 4_000_000 || !utf8.ValidString(content) || strings.ContainsRune(content, 0) {
		return false
	}
	scanner := bufio.NewScanner(strings.NewReader(strings.TrimPrefix(content, "\uFEFF")))
	scanner.Buffer(make([]byte, 4096), 4_000_001)
	records := 0
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.SplitN(line, "$", 6)
		if len(parts) < 5 || strings.TrimSpace(parts[0]) == "" || parts[2] == "" || parts[3] == "" {
			return false
		}
		width, err := strconv.Atoi(parts[4])
		if err != nil || width <= 0 || len(parts[1]) == 0 || len(parts[1])%2 != 0 {
			return false
		}
		pixels := len(parts[1]) / 2 * 8
		height := pixels / width
		if height < 1 || width*height > 1_000_000 {
			return false
		}
		if _, err := hex.DecodeString(parts[1]); err != nil {
			return false
		}
		records++
	}
	return scanner.Err() == nil && records > 0
}

func registerDictionary(content string, register func(string, string)) int {
	if !validDictionary(content) {
		return -1
	}
	content = strings.TrimPrefix(content, "\uFEFF")
	dictRegistry.Lock()
	defer dictRegistry.Unlock()
	if dictRegistry.next == int(^uint(0)>>1) {
		return -1
	}
	dictRegistry.next++
	handle := dictRegistry.next
	name := "__autogo_dotocr_" + strconv.Itoa(handle)
	register(name, content)
	dictRegistry.names[handle] = name
	return handle
}

func dictionaryName(handle int) (string, bool) {
	if handle <= 0 {
		return "", false
	}
	dictRegistry.RLock()
	defer dictRegistry.RUnlock()
	name, ok := dictRegistry.names[handle]
	return name, ok
}

// SetDict 加载字库内容并返回唯一句柄。
//
// 参数：
//   - content: 原始字库文本，每行一条模板记录，可包含字库工具生成的注释头。
//
// 返回值：
//   - int: 当前进程内有效的正整数句柄；内容为空、格式无效或超过大小限制时返回 -1。
//
// 后续 FindStr、Ocr 及其变体通过该句柄选择字库，不再接收字符串名称。
// 底层注册接口没有返回状态，句柄表示已通过 Go 层校验并完成底层注册调用。
func SetDict(content string) int {
	return registerDictionary(content, setNativeDictionary)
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

func setNativeDictionary(name, dict string) {
	nativeDictMu.Lock()
	defer nativeDictMu.Unlock()
	cName := C.CString(name)
	defer C.free(unsafe.Pointer(cName))

	cDict := C.CString(dict)
	defer C.free(unsafe.Pointer(cDict))

	C.dotocr_setDict(cName, cDict)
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
//	displayId: 显示器 ID
//
// 返回值：
//
//	识别结果字符串（纯文本或 JSON 格式）
func Ocr(x1, y1, x2, y2 int, threshold string, sim float32, asJSON bool, dictHandle int, displayId int) string {
	dictName, ok := dictionaryName(dictHandle)
	if !ok {
		return ""
	}

	return ocr(images.CaptureScreen(x1, y1, x2, y2, displayId), x1, y1, threshold, sim, asJSON, dictName)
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
	dictName, ok := dictionaryName(dictHandle)
	if !ok {
		return ""
	}

	return ocr(img, 0, 0, threshold, sim, asJSON, dictName)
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
	dictName, ok := dictionaryName(dictHandle)
	if !ok {
		return ""
	}

	return ocr(images.ReadFromBase64(b64), 0, 0, threshold, sim, asJSON, dictName)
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
	dictName, ok := dictionaryName(dictHandle)
	if !ok {
		return ""
	}

	return ocr(images.ReadFromPath(path), 0, 0, threshold, sim, asJSON, dictName)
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
//	displayId: 显示器 ID
//
// 返回值：
//
//	找到时返回字符串第一个字符的坐标 (x, y)，未找到返回 (-1, -1)
func FindStr(x1, y1, x2, y2 int, text, threshold string, sim float32, dictHandle int, displayId int) (int, int) {
	dictName, ok := dictionaryName(dictHandle)
	if !ok {
		return -1, -1
	}

	return findStr(images.CaptureScreen(x1, y1, x2, y2, displayId), x1, y1, text, threshold, sim, dictName)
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
	dictName, ok := dictionaryName(dictHandle)
	if !ok {
		return -1, -1
	}

	return findStr(img, 0, 0, text, threshold, sim, dictName)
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
	dictName, ok := dictionaryName(dictHandle)
	if !ok {
		return -1, -1
	}

	return findStr(images.ReadFromBase64(b64), 0, 0, text, threshold, sim, dictName)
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
	dictName, ok := dictionaryName(dictHandle)
	if !ok {
		return -1, -1
	}

	return findStr(images.ReadFromPath(path), 0, 0, text, threshold, sim, dictName)
}

func findStr(img *image.NRGBA, x1, y1 int, text, threshold string, sim float32, dictName string) (int, int) {
	if img == nil || len(img.Pix) == 0 || text == "" || threshold == "" {
		return -1, -1
	}

	nativeDictMu.Lock()
	defer nativeDictMu.Unlock()

	cText := C.CString(text)
	defer C.free(unsafe.Pointer(cText))

	cThreshold := C.CString(threshold)
	defer C.free(unsafe.Pointer(cThreshold))

	cDictName := C.CString(dictName)
	defer C.free(unsafe.Pointer(cDictName))

	var x, y C.int
	C.dotocr_findStr(
		(*C.uchar)(unsafe.Pointer(&img.Pix[0])),
		C.int(img.Rect.Dx()),
		C.int(img.Rect.Dy()),
		cThreshold,
		C.float(sim),
		cDictName,
		cText,
		C.int(x1),
		C.int(y1),
		&x,
		&y,
	)
	return int(x), int(y)
}

func ocr(img *image.NRGBA, x1, y1 int, threshold string, sim float32, asJson bool, dictName string) string {
	if img == nil || len(img.Pix) == 0 {
		return ""
	}

	mode := 0
	if asJson {
		mode = 1
	}

	if threshold == "" {
		return ""
	}

	nativeDictMu.Lock()
	defer nativeDictMu.Unlock()

	cThreshold := C.CString(threshold)
	defer C.free(unsafe.Pointer(cThreshold))

	cDictName := C.CString(dictName)
	defer C.free(unsafe.Pointer(cDictName))

	result := C.dotocr_detect(
		(*C.uchar)(unsafe.Pointer(&img.Pix[0])),
		C.int(img.Rect.Dx()),
		C.int(img.Rect.Dy()),
		cThreshold,
		C.float(sim),
		C.int(mode),
		cDictName,
		C.int(x1),
		C.int(y1),
	)

	goResult := C.GoString(result)
	C.free(unsafe.Pointer(result))

	return goResult
}
