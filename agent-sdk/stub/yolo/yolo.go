// Package yolo 目标检测(YOLO,ncnn 推理)。cgo 薄封装,真身在 libyolo.so(二进制)。
// API 形态对标 AutoGo:New(version,cpuThreadNum,param,bin,labels) → Detect(区域)/DetectFromImage/Close。
package yolo

import (

	/*
	   #include <stdlib.h>
	   typedef struct { int x, y, w, h, cls; float score; } YoloBox;
	   int  yolo_load(const char* paramPath, const char* binPath, int targetSize);
	   int  yolo_detect(const unsigned char* rgb, int width, int height, float prob_thr, float nms_thr, YoloBox* out, int maxOut);
	   void yolo_close();
	*/

	"image"
)

// Yolo 一个已加载的检测器。
type Yolo struct {
	labels    []string
	conf, nms float32
	loaded    bool
}

// New 加载模型(对标 AutoGo:version 目前仅 v5/v8、cpuThreadNum 暂由底层自定;labels 为逗号分隔的类别名,可空用 COCO80)。
// 加载失败返回 nil。
func New(version string, cpuThreadNum int, paramPath, binPath, labels string) *Yolo {
	var r0 *Yolo
	return r0
}

// Detect 在屏幕像素区域内检测(x2/y2<=0 到边;坐标换算回全屏)。
func (y *Yolo) Detect(x1, y1, x2, y2 int) []Result { var r0 []Result; return r0 }

// DetectFromImage 从图像对象检测(不截屏)。
func (y *Yolo) DetectFromImage(img *image.NRGBA) []Result { var r0 []Result; return r0 }

// Close 释放模型。
func (y *Yolo) Close() {}
