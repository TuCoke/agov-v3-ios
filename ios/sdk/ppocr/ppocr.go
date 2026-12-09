//go:build ios

package ppocr

import "gomaton.dev/sdk/internal/displayid"

/*
#include "ppocr.h"
#include <stdlib.h>
#cgo LDFLAGS: -L${SRCDIR}/../../../out/ios/vision -lagov_ppocr -lncnn -lagov_opencv -lc++ -framework Foundation
*/
import "C"
import (
	"encoding/json"
	"gomaton.dev/sdk/internal/frameview"
	"gomaton.dev/sdk/internal/workbudget"
	"image"
	"strings"
	"sync"
	"unsafe"

	"gomaton.dev/sdk/images"
)

type Ppocr struct {
	handle  unsafe.Pointer
	mutex   sync.Mutex
	version int
	packed  []byte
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

func (p *Ppocr) Ocr(x1, y1, x2, y2 int, colorStr string, displayIDs ...int) []Result {
	displayId := displayid.First(displayIDs)
	return p.ocr(frameview.Read(x1, y1, x2, y2, displayId), x1, y1, colorStr)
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

	if p.handle == nil || img == nil || img.Rect.Empty() {
		return nil
	}
	release := workbudget.Enter()
	defer release()

	colorStr = strings.ReplaceAll(colorStr, "-", ",")

	if colorStr != "" && !strings.Contains(colorStr, ",") {
		colorStr = colorStr + ",050505"
	}

	cColorStr := C.CString(colorStr)
	defer C.free(unsafe.Pointer(cColorStr))

	w, h := img.Rect.Dx(), img.Rect.Dy()
	if w > 8192 || h > 8192 || w*h > 33554432 {
		return nil
	}
	pixels := img.Pix
	if img.Stride != w*4 {
		n := w * h * 4
		if n <= 16<<20 {
			if cap(p.packed) < n {
				p.packed = make([]byte, n)
			}
			pixels = p.packed[:n]
		} else {
			pixels = make([]byte, n)
		}
		for y := 0; y < h; y++ {
			copy(pixels[y*w*4:(y+1)*w*4], img.Pix[y*img.Stride:y*img.Stride+w*4])
		}
	}
	result := C.ppocr_ocr(
		p.handle,
		(*C.uchar)(unsafe.Pointer(&pixels[0])),
		C.int(img.Rect.Dx()),
		C.int(img.Rect.Dy()),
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
	p.packed = nil
	if p.handle != nil {
		C.ppocr_close(p.handle)
		p.handle = nil
	}
}
