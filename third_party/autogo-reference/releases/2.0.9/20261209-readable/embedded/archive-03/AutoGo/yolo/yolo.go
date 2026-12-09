package yolo

/*
#include "yolo.h"
#include <stdlib.h>
#cgo android,arm64 LDFLAGS: -L../../resources/libs/arm64-v8a -lyolo -lncnn
#cgo android,amd64 LDFLAGS: -L../../resources/libs/x86_64 -lyolo -lncnn
#cgo android,386 LDFLAGS: -L../../resources/libs/x86 -lyolo -lncnn
#cgo ios,arm64 LDFLAGS: -L../../resources/libs/ios -lyolo -lncnn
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

	"github.com/Dasongzi1366/AutoGo/images"
)

type Yolo struct {
	pointer *C.Yolo
	mutex   sync.Mutex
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
	return y.detect(images.CaptureScreen(x1, y1, x2, y2, displayId...), x1, y1)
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

	if img == nil {
		return nil
	}

	result := C.detectYolo(
		y.pointer,
		(*C.uchar)(unsafe.Pointer(&img.Pix[0])),
		C.int(img.Rect.Dx()),
		C.int(img.Rect.Dy()),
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
	C.closeYolo(y.pointer)
}

func fileCheck(path string) bool {
	info, err := os.Stat(path)
	if err != nil || !info.Mode().IsRegular() {
		_, _ = fmt.Fprintln(os.Stderr, "[yolo] 模型文件不可用:"+path)
		return false
	}
	return true
}
