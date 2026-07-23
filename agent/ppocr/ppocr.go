// Package ppocr 端上文字识别(OCR),对标 AutoGo ppocr 包。
// 后端 = PP-OCRv5 mobile(DBNet 检测 + CRNN 识别)跑在 ncnn 上,自编 libppocr.so(复用 YOLO 的 ncnn)。
// 编译需 ncnn/opencv 头与 -lppocr(见 CGO_LDFLAGS / agent/ppocr/native/build.bat)。
package ppocr

/*
#include <stdlib.h>
int   ppocr_load(const char* detParam, const char* detBin, const char* recParam, const char* recBin, int targetSize);
char* ppocr_detect(const unsigned char* rgb, int width, int height);
char* ppocr_annotate(unsigned char* rgb, int width, int height);
void  ppocr_free(char* p);
void  ppocr_close();
*/
import "C"

import (
	"encoding/json"
	"fmt"
	"sync"
	"unsafe"
)

// Result 一条文字识别结果。Text=识别文字;CX/CY=文本框中心归一化 0..1(点击用);X/Y/W/H=像素包围盒。
type Result struct {
	Text   string
	Score  float64
	CX, CY float64
	X, Y   int
	W, H   int
}

// 兼容 JSON tag(结构体 tag 不能一 tag 多字段,单独定义解析用结构)。
type rawResult struct {
	Text  string  `json:"text"`
	Score float64 `json:"score"`
	CX    float64 `json:"cx"`
	CY    float64 `json:"cy"`
	X     int     `json:"x"`
	Y     int     `json:"y"`
	W     int     `json:"w"`
	H     int     `json:"h"`
}

var (
	mu     sync.Mutex
	loaded bool
)

// Load 加载 det/rec ncnn 模型(懒加载,首次 OCR 时调)。targetSize 一般 640。
func Load(detParam, detBin, recParam, recBin string, targetSize int) error {
	mu.Lock()
	defer mu.Unlock()
	if loaded {
		return nil
	}
	cdp, cdb := C.CString(detParam), C.CString(detBin)
	crp, crb := C.CString(recParam), C.CString(recBin)
	defer C.free(unsafe.Pointer(cdp))
	defer C.free(unsafe.Pointer(cdb))
	defer C.free(unsafe.Pointer(crp))
	defer C.free(unsafe.Pointer(crb))
	if rc := C.ppocr_load(cdp, cdb, crp, crb, C.int(targetSize)); rc != 0 {
		return fmt.Errorf("ppocr 模型加载失败 rc=%d", int(rc))
	}
	loaded = true
	return nil
}

// Loaded 是否已加载模型。
func Loaded() bool { mu.Lock(); defer mu.Unlock(); return loaded }

// Detect 对 RGB(w*h*3)整屏做 OCR,返回所有文字块。串行(ncnn 实例非并发安全)。
func Detect(rgb []byte, w, h int) ([]Result, error) {
	if !Loaded() {
		return nil, fmt.Errorf("ppocr 未加载模型")
	}
	if len(rgb) < w*h*3 || w <= 0 || h <= 0 {
		return nil, fmt.Errorf("rgb 缓冲过小")
	}
	mu.Lock()
	cptr := C.ppocr_detect((*C.uchar)(unsafe.Pointer(&rgb[0])), C.int(w), C.int(h))
	mu.Unlock()
	if cptr == nil {
		return nil, fmt.Errorf("ppocr_detect 返回空")
	}
	jsonStr := C.GoString(cptr)
	C.ppocr_free(cptr)

	var raws []rawResult
	if err := json.Unmarshal([]byte(jsonStr), &raws); err != nil {
		return nil, fmt.Errorf("解析 OCR 结果失败: %v", err)
	}
	out := make([]Result, 0, len(raws))
	for _, r := range raws {
		out = append(out, Result{Text: r.Text, Score: r.Score, CX: r.CX, CY: r.CY, X: r.X, Y: r.Y, W: r.W, H: r.H})
	}
	return out, nil
}

// Annotate 与 Detect 相同,但额外把标注框+序号:置信度画到 rgb 上(就地修改)。供实时可视化。
func Annotate(rgb []byte, w, h int) ([]Result, error) {
	if !Loaded() {
		return nil, fmt.Errorf("ppocr 未加载模型")
	}
	if len(rgb) < w*h*3 || w <= 0 || h <= 0 {
		return nil, fmt.Errorf("rgb 缓冲过小")
	}
	mu.Lock()
	cptr := C.ppocr_annotate((*C.uchar)(unsafe.Pointer(&rgb[0])), C.int(w), C.int(h))
	mu.Unlock()
	if cptr == nil {
		return nil, fmt.Errorf("ppocr_annotate 返回空")
	}
	jsonStr := C.GoString(cptr)
	C.ppocr_free(cptr)
	var raws []rawResult
	if err := json.Unmarshal([]byte(jsonStr), &raws); err != nil {
		return nil, fmt.Errorf("解析 OCR 结果失败: %v", err)
	}
	out := make([]Result, 0, len(raws))
	for _, r := range raws {
		out = append(out, Result{Text: r.Text, Score: r.Score, CX: r.CX, CY: r.CY, X: r.X, Y: r.Y, W: r.W, H: r.H})
	}
	return out, nil
}

// Close 释放模型。
func Close() {
	mu.Lock()
	defer mu.Unlock()
	if loaded {
		C.ppocr_close()
		loaded = false
	}
}
