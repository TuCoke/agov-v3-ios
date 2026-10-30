// Package ppocr 端上文字识别(OCR),对标 AutoGo ppocr 包。
// 后端 = PP-OCRv5 mobile(DBNet 检测 + CRNN 识别)跑在 ncnn 上,自编 libppocr.so(复用 YOLO 的 ncnn)。
// 编译需 ncnn/opencv 头与 -lppocr(见 CGO_LDFLAGS / agent/ppocr/native/build.bat)。
package ppocr

import (

	/*
	   #include <stdlib.h>
	   int   ppocr_load(const char* detParam, const char* detBin, const char* recParam, const char* recBin, int targetSize);
	   char* ppocr_detect(const unsigned char* rgb, int width, int height);
	   char* ppocr_annotate(unsigned char* rgb, int width, int height);
	   void  ppocr_free(char* p);
	   void  ppocr_close();
	*/

	"sync"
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
func Load(detParam, detBin, recParam, recBin string, targetSize int) error { var r0 error; return r0 }

// Loaded 是否已加载模型。
func Loaded() bool { var r0 bool; return r0 }

// Detect 对 RGB(w*h*3)整屏做 OCR,返回所有文字块。串行(ncnn 实例非并发安全)。
func Detect(rgb []byte, w, h int) ([]Result, error) { var r0 []Result; var r1 error; return r0, r1 }

// Annotate 与 Detect 相同,但额外把标注框+序号:置信度画到 rgb 上(就地修改)。供实时可视化。
func Annotate(rgb []byte, w, h int) ([]Result, error) { var r0 []Result; var r1 error; return r0, r1 }

// Close 释放模型。
func Close() {}
