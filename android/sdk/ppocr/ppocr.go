package ppocr

/*
#include "ppocr.h"
#include <stdlib.h>
#cgo android,arm64 LDFLAGS: -lppocr -lncnn
#cgo android,amd64 LDFLAGS: -lppocr -lncnn
#cgo android,386 LDFLAGS: -lppocr -lncnn
#cgo ios,arm64 LDFLAGS: -lppocr -lncnn
*/
import "C"
import (
	"encoding/json"
	"image"
	"strings"
	"sync"
	"unsafe"

	"gomaton.dev/sdk/core"
	"gomaton.dev/sdk/images"
	"gomaton.dev/sdk/internal/workbudget"
)

type Ppocr struct {
	handle  unsafe.Pointer
	mutex   sync.Mutex
	version int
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

func New(version string) *Ppocr {
	v := 5
	if strings.ToLower(version) == "v2" {
		v = 2
	}
	e := &Ppocr{version: v}

	e.handle = C.ppocr_new(C.int(v))
	if e.handle == nil {
		return nil
	}

	ret := C.ppocr_load(e.handle, C.int(1))
	if int(ret) != 0 {
		C.ppocr_close(e.handle)
		return nil
	}

	return e
}

func (p *Ppocr) Ocr(x1, y1, x2, y2 int, colorStr string, displayId ...int) []Result {
	p.mutex.Lock()
	defer p.mutex.Unlock()
	if p.handle == nil {
		return nil
	}
	w, h, ok := core.CopyScreenRegionInto(core.ResolveDisplayID(displayId...), x1, y1, x2, y2, &p.pixBuf)
	if !ok || w <= 0 || h <= 0 || len(p.pixBuf) == 0 {
		return nil
	}
	return p.ocrPixelsLocked(p.pixBuf, w, h, x1, y1, colorStr)
}

func (p *Ppocr) OcrFromImage(img *image.NRGBA, colorStr string) []Result {
	return p.ocr(img, 0, 0, colorStr)
}

func (p *Ppocr) OcrFromBase64(b64 string, colorStr string) []Result {
	return p.ocr(images.ReadFromBase64(b64), 0, 0, colorStr)
}

func (p *Ppocr) OcrFromPath(path string, colorStr string) []Result {
	return p.ocr(images.ReadFromPath(path), 0, 0, colorStr)
}

func (p *Ppocr) ocr(img *image.NRGBA, x1, y1 int, colorStr string) []Result {
	p.mutex.Lock()
	defer p.mutex.Unlock()

	if p.handle == nil || img == nil || len(img.Pix) == 0 {
		return nil
	}
	return p.ocrPixelsLocked(img.Pix, img.Rect.Dx(), img.Rect.Dy(), x1, y1, colorStr)
}

func (p *Ppocr) ocrPixelsLocked(pix []byte, width, height, x1, y1 int, colorStr string) []Result {
	if p.handle == nil || len(pix) == 0 || width <= 0 || height <= 0 {
		return nil
	}
	defer workbudget.Enter()()

	colorStr = strings.ReplaceAll(colorStr, "-", ",")

	if colorStr != "" && !strings.Contains(colorStr, ",") {
		colorStr = colorStr + ",050505"
	}

	cColorStr := C.CString(colorStr)
	defer C.free(unsafe.Pointer(cColorStr))

	result := C.ppocr_ocr(
		p.handle,
		(*C.uchar)(unsafe.Pointer(&pix[0])),
		C.int(width),
		C.int(height),
		cColorStr,
	)
	goResult := C.GoString(result)
	C.free(unsafe.Pointer(result))

	var results []Result
	err := json.Unmarshal([]byte(goResult), &results)
	if err != nil {
		return nil
	}

	var validResults []Result
	for _, r := range results {
		if strings.TrimSpace(r.Label) == "" {
			continue
		}
		r.X += x1
		r.Y += y1
		r.CenterX = r.X + r.Width/2
		r.CenterY = r.Y + r.Height/2
		validResults = append(validResults, r)
	}

	return validResults
}

// Close 释放引擎资源
func (p *Ppocr) Close() {
	p.mutex.Lock()
	defer p.mutex.Unlock()
	if p.handle != nil {
		C.ppocr_close(p.handle)
		p.handle = nil
	}
	p.pixBuf = nil
}
