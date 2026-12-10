package yolo

/*
#include "yolo.h"
#include <stdlib.h>
#cgo android,arm64 LDFLAGS: -lyolo -lncnn
#cgo android,amd64 LDFLAGS: -lyolo -lncnn
#cgo android,386 LDFLAGS: -lyolo -lncnn
#cgo ios,arm64 LDFLAGS: -lyolo -lncnn
*/
import "C"
import (
	"encoding/json"
	"fmt"
	"image"
	"os"
	"strings"
	"sync"
	"unsafe"

	"gomaton.dev/sdk/core"
	"gomaton.dev/sdk/images"
	"gomaton.dev/sdk/internal/workbudget"
)

type Yolo struct {
	pointer *C.Yolo
	mutex   sync.Mutex
	pixBuf  []byte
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
	if !fileCheck(paramPath) || !fileCheck(binPath) {
		return nil
	}

	pointer := C.newYolo()
	if pointer == nil {
		return nil
	}

	cVersion := C.CString(strings.ToLower(version))
	defer C.free(unsafe.Pointer(cVersion))

	cParamPath := C.CString(paramPath)
	defer C.free(unsafe.Pointer(cParamPath))

	cBinPath := C.CString(binPath)
	defer C.free(unsafe.Pointer(cBinPath))

	cLabels := C.CString(labels)
	defer C.free(unsafe.Pointer(cLabels))

	result := C.loadModelYolo(pointer, cVersion, cParamPath, cBinPath, cLabels, C.int(cpuThreadNum))
	goResult := C.GoString(result)
	C.free(unsafe.Pointer(result))
	if goResult != "OK" {
		fmt.Println("yolo:" + goResult)
		C.closeYolo(pointer)
		return nil
	}
	return &Yolo{pointer: pointer}
}

func (y *Yolo) Detect(x1, y1, x2, y2 int, displayId ...int) []Result {
	y.mutex.Lock()
	defer y.mutex.Unlock()
	if y.pointer == nil {
		return nil
	}
	w, h, ok := core.CopyScreenRegionInto(core.ResolveDisplayID(displayId...), x1, y1, x2, y2, &y.pixBuf)
	if !ok || w <= 0 || h <= 0 || len(y.pixBuf) == 0 {
		return nil
	}
	return y.detectPixelsLocked(y.pixBuf, w, h, x1, y1)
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

	if y.pointer == nil || img == nil || len(img.Pix) == 0 {
		return nil
	}
	return y.detectPixelsLocked(img.Pix, img.Rect.Dx(), img.Rect.Dy(), x1, y1)
}

func (y *Yolo) detectPixelsLocked(pix []byte, width, height, x1, y1 int) []Result {
	if y.pointer == nil || len(pix) == 0 || width <= 0 || height <= 0 {
		return nil
	}
	defer workbudget.Enter()()

	result := C.detectYolo(
		y.pointer,
		(*C.uchar)(unsafe.Pointer(&pix[0])),
		C.int(width),
		C.int(height),
		C.float(0.35),
		C.float(0.25),
		C.int(640),
	)
	goResult := C.GoString(result)
	C.free(unsafe.Pointer(result))
	var results []Result
	err := json.Unmarshal([]byte(goResult), &results)
	if err != nil {
		return nil
	}

	var validResults []Result
	for _, result := range results {
		if strings.TrimSpace(result.Label) == "" {
			continue
		}
		result.X += x1
		result.Y += y1
		result.CenterX = result.X + result.Width/2
		result.CenterY = result.Y + result.Height/2
		validResults = append(validResults, result)
	}
	return validResults
}

func (y *Yolo) Close() {
	y.mutex.Lock()
	defer y.mutex.Unlock()
	if y.pointer != nil {
		C.closeYolo(y.pointer)
		y.pointer = nil
	}
	y.pixBuf = nil
}

func fileCheck(path string) bool {
	info, err := os.Stat(path)
	if err != nil || !info.Mode().IsRegular() {
		_, _ = fmt.Fprintln(os.Stderr, "[yolo] 模型文件不可用:"+path)
		return false
	}
	return true
}
