// Package yolo 目标检测(YOLO,ncnn 推理)。cgo 薄封装,真身在 libyolo.so(二进制)。
// 用法:New(param, bin, labelsPath, targetSize, conf, nms) → Detect(区域)/DetectFromImage/Close。
// 模型为 ncnn 的 .param/.bin;放项目 resources/models/yolo/,用 files.Path 取路径。
package yolo

/*
#include <stdlib.h>
#cgo LDFLAGS: -lyolo
typedef struct { int x, y, w, h, cls; float score; } YoloBox;
int  yolo_load(const char* paramPath, const char* binPath, int targetSize);
int  yolo_detect(const unsigned char* rgb, int width, int height, float prob_thr, float nms_thr, YoloBox* out, int maxOut);
void yolo_close();
*/
import "C"

import (
	"bufio"
	"fmt"
	"image"
	"os"
	"strings"
	"unsafe"

	"gomaton.dev/sdk/internal/dev"
)

// Yolo 一个已加载的检测器。
type Yolo struct {
	labels    []string
	conf, nms float32
	loaded    bool
}

// New 加载一个 ncnn YOLO 模型(param + bin)——用自己的模型就把这两个路径指到自己的文件。
//
//   - labelsPath:类别文件,每行一个类名;传空用内置 COCO80(yolov8n 预训练顺序)。
//   - targetSize:模型输入边长,yolov8 默认 640;按你的模型给。
//   - conf / nms:置信度阈值与 NMS 阈值,默认 0.25 / 0.45。
//
// 加载失败返回 error(带底层 rc 与 param 路径)。
//
//	y, err := yolo.New(
//		files.Path("models/yolo/best.param"),
//		files.Path("models/yolo/best.bin"),
//		files.Path("models/yolo/labels.txt"), // 空则用 COCO80
//		640, 0.25, 0.45)
func New(paramPath, binPath, labelsPath string, targetSize int, conf, nms float32) (*Yolo, error) {
	cp, cb := C.CString(paramPath), C.CString(binPath)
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
	if y == nil || !y.loaded || w <= 0 || h <= 0 || len(rgb) < w*h*3 {
		return nil
	}
	const maxOut = 128
	out := make([]C.YoloBox, maxOut)
	n := int(C.yolo_detect((*C.uchar)(unsafe.Pointer(&rgb[0])), C.int(w), C.int(h),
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
func (y *Yolo) Detect(x1, y1, x2, y2 int) []Result {
	rgb, w, h, err := dev.ScreencapRGB()
	if err != nil {
		return nil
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
	buf, cw, ch := rgb, w, h
	if x1 != 0 || y1 != 0 || x2 != w || y2 != h {
		cw, ch = x2-x1, y2-y1
		buf = make([]byte, cw*ch*3)
		for y := 0; y < ch; y++ {
			copy(buf[y*cw*3:(y+1)*cw*3], rgb[((y1+y)*w+x1)*3:((y1+y)*w+x2)*3])
		}
	}
	res := y.detectRGB(buf, cw, ch)
	for i := range res {
		res[i].X += x1
		res[i].Y += y1
		res[i].CenterX += x1
		res[i].CenterY += y1
	}
	return res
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
	if y != nil && y.loaded {
		C.yolo_close()
		y.loaded = false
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
