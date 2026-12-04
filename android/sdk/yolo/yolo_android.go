//go:build android

// Package yolo 目标检测(YOLO,ncnn 推理)。cgo 薄封装,真身在 libyolo.so(二进制)。
// 用法:NewWithError(param, bin, labelsPath, targetSize, conf, nms) → Detect(区域)/DetectFromImage/Close。
// 模型为 ncnn 的 .param/.bin;放项目 resources/models/yolo/,用 files.Path 取路径。
package yolo

import "gomaton.dev/sdk/internal/displayid"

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
import "C"

import (
	"bufio"
	"fmt"
	"image"
	"os"
	"strings"
	"sync"
	"unsafe"

	"gomaton.dev/sdk/images"
	"gomaton.dev/sdk/internal/frame"
)

// Yolo 一个已加载的检测器。
type Yolo struct {
	nextImage *image.NRGBA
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
	return openModel(paramPath, binPath, labelsPath, targetSize, conf, nms, 0, 0)
}

func openModel(paramPath, binPath, labelsPath string, targetSize int, conf, nms float32, version, threads int) (*Yolo, error) {
	labels := cocoLabels
	if labelsPath != "" {
		if ls := loadLabels(labelsPath); len(ls) > 0 {
			labels = ls
		}
	}
	cp, cb := C.CString(paramPath), C.CString(binPath)
	defer C.free(unsafe.Pointer(cp))
	defer C.free(unsafe.Pointer(cb))
	y := &Yolo{conf: conf, nms: nms, labels: labels}
	var rc C.int
	if version != 0 {
		y.handle = C.configured(cp, cb, C.int(targetSize), C.int(version), C.int(threads), &rc)
	} else if C.has_model_abi() != 0 {
		y.handle = C.model_new(cp, cb, C.int(targetSize), &rc)
	} else {
		modelMu.Lock()
		defer modelMu.Unlock()
		if activeModel != nil {
			return nil, fmt.Errorf("yolo: native library supports only one model")
		}
		rc = C.yolo_load(cp, cb, C.int(targetSize))
		if rc == 0 {
			activeModel = y
		}
	}
	if rc != 0 {
		return nil, fmt.Errorf("加载 ncnn 模型失败 rc=%d (param=%s)", int(rc), paramPath)
	}
	return y, nil
}

// loadLabels 从文件按行读类别名(每行一个,忽略空行);读不到返回 nil。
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

func (y *Yolo) detectRGB(rgb []byte, w, h int) []Result {
	if y == nil {
		return nil
	}
	y.mu.Lock()
	defer y.mu.Unlock()
	if y.closed || w <= 0 || h <= 0 || w > len(rgb)/3/h {
		return nil
	}
	if y.handle == nil {
		modelMu.Lock()
		defer modelMu.Unlock()
		if activeModel != y {
			return nil
		}
	}
	const maxOut = 128
	out := make([]C.YoloBox, maxOut)
	n := int(C.model_detect(y.handle, (*C.uchar)(unsafe.Pointer(&rgb[0])), C.int(w), C.int(h),
		C.float(y.conf), C.float(y.nms), (*C.YoloBox)(unsafe.Pointer(&out[0])), C.int(maxOut)))
	if n <= 0 {
		return nil
	}
	res := make([]Result, 0, n)
	for i := 0; i < n; i++ {
		b := out[i]
		label := "cls" + itoa(int(b.cls))
		if int(b.cls) >= 0 && int(b.cls) < len(y.labels) {
			label = y.labels[int(b.cls)]
		}
		res = append(res, Result{X: int(b.x), Y: int(b.y), Width: int(b.w), Height: int(b.h),
			Label: label, Score: float64(b.score),
			CenterX: int(b.x) + int(b.w)/2, CenterY: int(b.y) + int(b.h)/2})
	}
	return res
}

// Detect 在屏幕像素区域内检测(x2/y2<=0 到边;坐标换算回全屏)。
func (y *Yolo) Detect(x1, y1, x2, y2 int, displayIDs ...int) []Result {
	displayId := displayid.First(displayIDs)
	if y == nil {
		return nil
	}
	y.mu.Lock()
	img := y.nextImage
	y.nextImage = nil
	y.mu.Unlock()
	var rgb []byte
	var w, h int
	if img != nil {
		w, h = img.Rect.Dx(), img.Rect.Dy()
	} else {
		var err error
		rgb, w, h, err = frame.DisplayRGB(displayId)
		if err != nil {
			return nil
		}
	}
	if x2 <= 0 || x2 > w {
		x2 = w
	}
	if y2 <= 0 || y2 > h {
		y2 = h
	}
	if x1 < 0 {
		x1 = 0
	}
	if y1 < 0 {
		y1 = 0
	}
	if x1 >= x2 || y1 >= y2 {
		return nil
	}
	if img != nil {
		roi := image.Rect(x1, y1, x2, y2).Add(img.Rect.Min)
		res := y.DetectFromImage(img.SubImage(roi).(*image.NRGBA))
		offsetResults(res, x1, y1)
		return res
	}
	buf, cw, ch := rgb, w, h
	if x1 != 0 || y1 != 0 || x2 != w || y2 != h {
		cw, ch = x2-x1, y2-y1
		buf = make([]byte, cw*ch*3)
		for y := 0; y < ch; y++ {
			copy(buf[y*cw*3:(y+1)*cw*3], rgb[((y1+y)*w+x1)*3:((y1+y)*w+x2)*3])
		}
	}
	res := y.detectRGB(buf, cw, ch)
	offsetResults(res, x1, y1)
	return res
}

func offsetResults(res []Result, x1, y1 int) {
	for i := range res {
		res[i].X += x1
		res[i].Y += y1
		res[i].CenterX += x1
		res[i].CenterY += y1
	}
}

// DetectFromImage 从图像对象检测(不截屏)。
func (y *Yolo) DetectFromImage(img *image.NRGBA) []Result {
	if img == nil {
		return nil
	}
	w, h := img.Rect.Dx(), img.Rect.Dy()
	rgb := make([]byte, w*h*3)
	for yy := 0; yy < h; yy++ {
		for xx := 0; xx < w; xx++ {
			o := img.PixOffset(img.Rect.Min.X+xx, img.Rect.Min.Y+yy)
			i := (yy*w + xx) * 3
			rgb[i], rgb[i+1], rgb[i+2] = img.Pix[o], img.Pix[o+1], img.Pix[o+2]
		}
	}
	return y.detectRGB(rgb, w, h)
}

// Close 释放模型。
func (y *Yolo) Close() {
	if y == nil {
		return
	}
	y.mu.Lock()
	defer y.mu.Unlock()
	if y.closed {
		return
	}
	y.closed = true
	y.nextImage = nil
	if y.handle != nil {
		C.model_close(y.handle)
		y.handle = nil
		return
	}
	modelMu.Lock()
	defer modelMu.Unlock()
	if activeModel == y {
		C.yolo_close()
		activeModel = nil
	}
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var b [20]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		b[i] = '-'
	}
	return string(b[i:])
}

func New(version string, cpuThreadNum int, paramPath, binPath, labels string) *Yolo {
	var modelVersion int
	switch version {
	case "v5":
		modelVersion = 5
	case "v8":
		modelVersion = 8
	default:
		return nil
	}
	if cpuThreadNum < 0 {
		return nil
	}
	model, _ := openModel(paramPath, binPath, labels, 640, .25, .45, modelVersion, cpuThreadNum)
	return model
}

func (y *Yolo) DetectFromBase64(data string) []Result {
	return y.DetectFromImage(images.ReadFromBase64(data))
}
func (y *Yolo) DetectFromPath(path string) []Result {
	return y.DetectFromImage(images.ReadFromPath(path))
}

func (y *Yolo) SetImage(img *image.NRGBA) {
	if y == nil {
		return
	}
	y.mu.Lock()
	defer y.mu.Unlock()
	if !y.closed {
		y.nextImage = img
	}
}
