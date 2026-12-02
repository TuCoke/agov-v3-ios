//go:build android

// Package ocr 端上文字识别(PP-OCRv5,ncnn 推理,不联网)。cgo 薄封装,真身在 libppocr.so(二进制)。
// 用前先 Load 模型目录(det.param/det.bin/rec.param/rec.bin);缺省用项目 resources/models/ocr。
package ocr

/*
#include <stdlib.h>
#cgo LDFLAGS: -lppocr
int   ppocr_load(const char* detParam, const char* detBin, const char* recParam, const char* recBin, int targetSize);
char* ppocr_detect(const unsigned char* rgb, int width, int height);
void  ppocr_free(char* p);
void  ppocr_close();
*/
import "C"

import (
	"encoding/json"
	"fmt"
	"image"
	"path/filepath"
	"strings"
	"sync"
	"time"
	"unsafe"

	"gomaton.dev/sdk/files"
	"gomaton.dev/sdk/internal/frame"
)

var (
	mu     sync.Mutex
	loaded bool
)

type raw struct {
	Text  string  `json:"text"`
	Score float64 `json:"score"`
	X     int     `json:"x"`
	Y     int     `json:"y"`
	W     int     `json:"w"`
	H     int     `json:"h"`
}

// Load 加载模型目录;modelDir 为空用 resources/models/ocr;重复调用无副作用。
func Load(modelDir string) error {
	mu.Lock()
	defer mu.Unlock()
	if loaded {
		return nil
	}
	if modelDir == "" {
		modelDir = filepath.Join(files.ResDir(), "models", "ocr")
	}
	p := func(n string) *C.char { return C.CString(filepath.Join(modelDir, n)) }
	dp, db, rp, rb := p("det.param"), p("det.bin"), p("rec.param"), p("rec.bin")
	defer C.free(unsafe.Pointer(dp))
	defer C.free(unsafe.Pointer(db))
	defer C.free(unsafe.Pointer(rp))
	defer C.free(unsafe.Pointer(rb))
	if rc := C.ppocr_load(dp, db, rp, rb, 640); rc != 0 {
		return fmt.Errorf("ppocr 模型加载失败 rc=%d", int(rc))
	}
	loaded = true
	return nil
}

// Loaded 模型是否已加载。
func Loaded() bool { mu.Lock(); defer mu.Unlock(); return loaded }

func detect(rgb []byte, w, h int) []raw {
	if len(rgb) < w*h*3 || w <= 0 || h <= 0 {
		return nil
	}
	mu.Lock()
	cptr := C.ppocr_detect((*C.uchar)(unsafe.Pointer(&rgb[0])), C.int(w), C.int(h))
	mu.Unlock()
	if cptr == nil {
		return nil
	}
	s := C.GoString(cptr)
	C.ppocr_free(cptr)
	var rs []raw
	_ = json.Unmarshal([]byte(s), &rs)
	return rs
}

// Region 识别像素区域内的文字(坐标换算回全屏);x2/y2<=0 到边。
func Region(x1, y1, x2, y2 int) []Result {
	if !Loaded() {
		return nil
	}
	rgb, w, h, err := frame.RGB()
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
	if x1 >= x2 || y1 >= y2 {
		return nil
	}
	buf, cw, ch := rgb, w, h
	if x1 != 0 || y1 != 0 || x2 != w || y2 != h {
		cw, ch = x2-x1, y2-y1
		buf = make([]byte, cw*ch*3)
		for y := 0; y < ch; y++ {
			copy(buf[y*cw*3:(y+1)*cw*3], rgb[((y1+y)*w+x1)*3:((y1+y)*w+x2)*3])
		}
	}
	return detectRegion(buf, cw, ch, x1, y1, w, h)
}

// FromImage runs OCR on an existing image without capturing the screen again.
func FromImage(img *image.NRGBA) []Result {
	if img == nil || img.Bounds().Empty() || !Loaded() {
		return nil
	}
	w, h := img.Bounds().Dx(), img.Bounds().Dy()
	rgb := frame.ImageRGB(img)
	return detectRegion(rgb, w, h, 0, 0, w, h)
}

func detectRegion(buf []byte, cw, ch, x1, y1, w, h int) []Result {
	rs := detect(buf, cw, ch)
	out := make([]Result, 0, len(rs))
	for _, r := range rs {
		x, y := r.X+x1, r.Y+y1
		out = append(out, Result{Text: r.Text, Score: r.Score, X: x, Y: y, W: r.W, H: r.H,
			CX: (float64(x) + float64(r.W)/2) / float64(w),
			CY: (float64(y) + float64(r.H)/2) / float64(h)})
	}
	return out
}

// Screen 识别整屏文字。
func Screen() []Result { return Region(0, 0, 0, 0) }

// FindText 整屏找包含 text 的第一条结果。
func FindText(text string) (Result, bool) {
	for _, r := range Screen() {
		if strings.Contains(r.Text, text) {
			return r, true
		}
	}
	return Result{}, false
}

// WaitText 反复识别直到出现包含 text 的文字或超时(timeoutMs)。
func WaitText(text string, timeoutMs int) (Result, bool) {
	deadline := time.Now().Add(time.Duration(timeoutMs) * time.Millisecond)
	for {
		if r, ok := FindText(text); ok || !time.Now().Before(deadline) {
			return r, ok
		}
		time.Sleep(300 * time.Millisecond)
	}
}

// Close 释放模型。
func Close() {
	mu.Lock()
	defer mu.Unlock()
	if loaded {
		C.ppocr_close()
		loaded = false
	}
}
