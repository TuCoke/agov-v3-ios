// Package yolo 目标检测(YOLO,ncnn 推理)。cgo 薄封装,真身在 libyolo.so(二进制)。
// 用法:NewWithError(param, bin, labelsPath, targetSize, conf, nms) → Detect(区域)/DetectFromImage/Close。
// 模型为 ncnn 的 .param/.bin;放项目 resources/models/yolo/,用 files.Path 取路径。
package yolo

import (

	/*
	   #include <stdlib.h>
	   #cgo LDFLAGS: -lyolo
	   typedef struct { int x, y, w, h, cls; float score; } YoloBox;
	   int  yolo_load(const char* paramPath, const char* binPath, int targetSize);
	   int  yolo_detect(const unsigned char* rgb, int width, int height, float prob_thr, float nms_thr, YoloBox* out, int maxOut);
	   void yolo_close();
	   extern void* yolo_model_new(const char*, const char*, int, int*) __attribute__((weak));
	   extern int yolo_model_detect(void*, const unsigned char*, int, int, float, float, YoloBox*, int) __attribute__((weak));
	   extern void yolo_model_close(void*) __attribute__((weak));
	   extern void* yolo_model_new_config(const char*,const char*,int,int,int,int*) __attribute__((weak));
	   static void* configured(const char* p,const char* b,int size,int version,int threads,int* rc) { if(!yolo_model_new_config){*rc=-7;return 0;}return yolo_model_new_config(p,b,size,version,threads,rc); }
	   static int has_model_abi(void) { return yolo_model_new && yolo_model_detect && yolo_model_close; }
	   static void* model_new(const char* p, const char* b, int size, int* rc) { return yolo_model_new(p,b,size,rc); }
	   static int model_detect(void* model, const unsigned char* rgb, int w, int h, float conf, float nms, YoloBox* out, int max) {
	       return model ? yolo_model_detect(model,rgb,w,h,conf,nms,out,max) : yolo_detect(rgb,w,h,conf,nms,out,max);
	   }
	   static void model_close(void* model) { yolo_model_close(model); }
	*/

	"image"

	"sync"
	"unsafe"
)

// Yolo 一个已加载的检测器。
type Yolo struct {
	mu        sync.Mutex
	handle    unsafe.Pointer
	closed    bool
	labels    []string
	conf, nms float32
}

var (
	modelMu     sync.Mutex
	activeModel *Yolo
)

// New 加载一个 ncnn YOLO 模型(param + bin)——用自己的模型就把这两个路径指到自己的文件。
//
//   - labelsPath:类别文件,每行一个类名;传空用内置 COCO80(yolov8n 预训练顺序)。
//   - targetSize:模型输入边长,yolov8 默认 640;按你的模型给。
//   - conf / nms:置信度阈值与 NMS 阈值,默认 0.25 / 0.45。
//
// 加载失败返回 error(带底层 rc 与 param 路径)。
//
//	y, err := yolo.NewWithError(
//		files.Path("models/yolo/best.param"),
//		files.Path("models/yolo/best.bin"),
//		files.Path("models/yolo/labels.txt"), // 空则用 COCO80
//		640, 0.25, 0.45)
func NewWithError(paramPath, binPath, labelsPath string, targetSize int, conf, nms float32) (*Yolo, error) {
	var r0 *Yolo
	var r1 error
	return r0, r1
}

// loadLabels 从文件按行读类别名(每行一个,忽略空行);读不到返回 nil。

// Detect 在屏幕像素区域内检测(x2/y2<=0 到边;坐标换算回全屏)。
func (y *Yolo) Detect(x1, y1, x2, y2, displayId int) []Result { var r0 []Result; return r0 }

// DetectFromImage 从图像对象检测(不截屏)。
func (y *Yolo) DetectFromImage(img *image.NRGBA) []Result { var r0 []Result; return r0 }

// Close 释放模型。
func (y *Yolo) Close() {}

func New(version string, cpuThreadNum int, paramPath, binPath, labels string) *Yolo {
	var r0 *Yolo
	return r0
}
