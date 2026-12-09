//go:build ios

package yolo

import "gomaton.dev/sdk/internal/displayid"

/*
#include "model.h"
#include <stdlib.h>
#cgo LDFLAGS: -L${SRCDIR}/../../../out/ios/vision -lagov_yolo -lncnn -lc++
*/
import "C"
import (
	"fmt"
	"gomaton.dev/sdk/internal/frameview"
	"gomaton.dev/sdk/internal/workbudget"
	"image"
	"math"
	"os"
	"strings"
	"sync"
	"unsafe"

	"gomaton.dev/sdk/files"
	"gomaton.dev/sdk/images"
)

type Yolo struct {
	pointer unsafe.Pointer
	labels  []string
	mutex   sync.Mutex
	rgb     []byte
	boxes   []C.YoloBox
}

type Result struct {
	X       int     `json:"X"`
	Y       int     `json:"Y"`
	Width   int     `json:"宽"`
	Height  int     `json:"高"`
	Label   string  `json:"标签"`
	Score   float64 `json:"精度"`
	CenterX int     `json:"-"`
	CenterY int     `json:"-"`
}

func New(version string, cpuThreadNum int, paramPath, binPath, labels string) *Yolo {
	fileCheck(paramPath)
	fileCheck(binPath)

	var v int
	switch strings.ToLower(version) {
	case "v5":
		v = 5
	case "v8":
		v = 8
	default:
		return nil
	}
	raw, err := os.ReadFile(labels)
	if err != nil {
		return nil
	}
	names := strings.Split(strings.TrimSpace(strings.TrimPrefix(string(raw), "\ufeff")), "\n")
	for i := range names {
		names[i] = strings.TrimSpace(names[i])
	}
	param := C.CString(paramPath)
	defer C.free(unsafe.Pointer(param))
	bin := C.CString(binPath)
	defer C.free(unsafe.Pointer(bin))
	var status C.int
	if cpuThreadNum < 0 || cpuThreadNum > math.MaxInt32 {
		return nil
	}
	model := C.yolo_model_new_config(param, bin, 640, C.int(v), C.int(cpuThreadNum), &status)
	if model == nil {
		return nil
	}
	return &Yolo{pointer: model, labels: names}
}

func (y *Yolo) Detect(x1, y1, x2, y2 int, displayIDs ...int) []Result {
	displayId := displayid.First(displayIDs)
	return y.detect(frameview.Read(x1, y1, x2, y2, displayId), x1, y1)
}

func (y *Yolo) DetectFromImage(img *image.NRGBA) []Result {
	return y.detect(img, 0, 0)
}

func (y *Yolo) DetectFromBase64(b64 string) []Result {
	return y.detect(images.ReadFromBase64(b64), 0, 0)
}

func (y *Yolo) DetectFromPath(path string) []Result {
	return y.detect(images.ReadFromPath(path), 0, 0)
}

func (y *Yolo) detect(img *image.NRGBA, x1, y1 int) []Result {
	y.mutex.Lock()
	defer y.mutex.Unlock()

	if y.pointer == nil || img == nil || img.Rect.Empty() {
		return nil
	}
	release := workbudget.Enter()
	defer release()
	w, h := img.Rect.Dx(), img.Rect.Dy()
	if w > 8192 || h > 8192 || w*h > 33554432 {
		return nil
	}
	nBytes := w * h * 3
	var rgb []byte
	if nBytes <= 16<<20 {
		if cap(y.rgb) < nBytes {
			y.rgb = make([]byte, nBytes)
		}
		rgb = y.rgb[:nBytes]
	} else {
		rgb = make([]byte, nBytes)
	}
	for row := 0; row < h; row++ {
		for col := 0; col < w; col++ {
			src := row*img.Stride + col*4
			copy(rgb[(row*w+col)*3:(row*w+col)*3+3], img.Pix[src:src+3])
		}
	}
	if y.boxes == nil {
		y.boxes = make([]C.YoloBox, 1024)
	}
	boxes := y.boxes
	n := int(C.yolo_model_detect(y.pointer, (*C.uchar)(unsafe.Pointer(&rgb[0])), C.int(w), C.int(h), 0.25, 0.35, &boxes[0], C.int(len(boxes))))
	if n < 0 || n > len(boxes) {
		return nil
	}
	var results []Result
	for _, box := range boxes[:n] {
		label := int(box.cls)
		if label < 0 || label >= len(y.labels) || y.labels[label] == "" {
			continue
		}
		x, y0 := x1+int(box.x), y1+int(box.y)
		width, height := int(box.w), int(box.h)
		results = append(results, Result{X: x, Y: y0, Width: width, Height: height, CenterX: x + width/2, CenterY: y0 + height/2, Label: y.labels[label], Score: float64(box.score)})
	}
	return results
}

func (y *Yolo) Close() {
	y.mutex.Lock()
	defer y.mutex.Unlock()
	y.rgb = nil
	y.boxes = nil
	if y.pointer != nil {
		C.yolo_model_close(y.pointer)
		y.pointer = nil
	}
}

func fileCheck(path string) {
	if !files.Exists(path) {
		fmt.Fprintln(os.Stderr, "[yolo] 缺少文件:"+path)
		panic("__SCRIPT_STOPPED__")
	}
}
