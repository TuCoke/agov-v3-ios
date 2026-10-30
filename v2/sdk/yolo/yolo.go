// Package yolo 目标检测(仿 AutoGo yolo 包的 API 形状)。
// 后端 = ncnn(与 AutoGo 一致);模型为 ncnn 的 .param/.bin。
// 编译需 ncnn 头/库,经 CGO_CPPFLAGS/CGO_LDFLAGS 传入(见 run.bat / 构建脚本)。
package yolo

/*
#include <stdlib.h>
typedef struct { int x, y, w, h, cls; float score; } YoloBox;
int  yolo_load(const char* paramPath, const char* binPath, int targetSize);
int  yolo_detect(const unsigned char* rgb, int width, int height, float prob_thr, float nms_thr, YoloBox* out, int maxOut);
void yolo_close();
*/
import "C"

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"unsafe"
)

// Result 检测结果(仿 AutoGo yolo.Result)。X/Y/Width/Height 为原图像素,Center 为中心点。
type Result struct {
	X, Y, Width, Height int
	Label               string
	Score               float64
	CenterX, CenterY    int
}

// Yolo 是一个已加载的检测器实例。
type Yolo struct {
	labels    []string
	conf, nms float32
	loaded    bool
}

// New 加载 ncnn 模型。labelsPath 可空(空则用内置 COCO80)。targetSize 一般 640。
func New(paramPath, binPath, labelsPath string, targetSize int, conf, nms float32) (*Yolo, error) {
	cp := C.CString(paramPath)
	cb := C.CString(binPath)
	defer C.free(unsafe.Pointer(cp))
	defer C.free(unsafe.Pointer(cb))
	if rc := C.yolo_load(cp, cb, C.int(targetSize)); rc != 0 {
		return nil, fmt.Errorf("加载 ncnn 模型失败 rc=%d (param=%s)", int(rc), paramPath)
	}
	y := &Yolo{conf: conf, nms: nms, loaded: true, labels: cocoLabels}
	if labelsPath != "" {
		if ls := loadLabels(labelsPath); len(ls) > 0 {
			y.labels = ls
		}
	}
	return y, nil
}

// DetectRGB 对 RGB 缓冲(w*h*3)做检测。
func (y *Yolo) DetectRGB(rgb []byte, w, h int) []Result {
	if !y.loaded || w <= 0 || h <= 0 || len(rgb) < w*h*3 {
		return nil
	}
	const maxOut = 128
	out := make([]C.YoloBox, maxOut)
	n := int(C.yolo_detect(
		(*C.uchar)(unsafe.Pointer(&rgb[0])), C.int(w), C.int(h),
		C.float(y.conf), C.float(y.nms),
		(*C.YoloBox)(unsafe.Pointer(&out[0])), C.int(maxOut)))
	if n <= 0 {
		return nil
	}
	res := make([]Result, 0, n)
	for i := 0; i < n; i++ {
		b := out[i]
		label := fmt.Sprintf("cls%d", int(b.cls))
		if int(b.cls) >= 0 && int(b.cls) < len(y.labels) {
			label = y.labels[int(b.cls)]
		}
		res = append(res, Result{
			X: int(b.x), Y: int(b.y), Width: int(b.w), Height: int(b.h),
			Label: label, Score: float64(b.score),
			CenterX: int(b.x) + int(b.w)/2, CenterY: int(b.y) + int(b.h)/2,
		})
	}
	return res
}

// Close 释放模型。
func (y *Yolo) Close() {
	C.yolo_close()
	y.loaded = false
}

func loadLabels(path string) []string {
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()
	var out []string
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		if s := strings.TrimSpace(sc.Text()); s != "" {
			out = append(out, s)
		}
	}
	return out
}

// COCO 80 类(与 yolov8n 预训练模型一致)。
var cocoLabels = []string{
	"person", "bicycle", "car", "motorcycle", "airplane", "bus", "train", "truck", "boat", "traffic light",
	"fire hydrant", "stop sign", "parking meter", "bench", "bird", "cat", "dog", "horse", "sheep", "cow",
	"elephant", "bear", "zebra", "giraffe", "backpack", "umbrella", "handbag", "tie", "suitcase", "frisbee",
	"skis", "snowboard", "sports ball", "kite", "baseball bat", "baseball glove", "skateboard", "surfboard",
	"tennis racket", "bottle", "wine glass", "cup", "fork", "knife", "spoon", "bowl", "banana", "apple",
	"sandwich", "orange", "broccoli", "carrot", "hot dog", "pizza", "donut", "cake", "chair", "couch",
	"potted plant", "bed", "dining table", "toilet", "tv", "laptop", "mouse", "remote", "keyboard", "cell phone",
	"microwave", "oven", "toaster", "sink", "refrigerator", "book", "clock", "vase", "scissors", "teddy bear",
	"hair drier", "toothbrush",
}
