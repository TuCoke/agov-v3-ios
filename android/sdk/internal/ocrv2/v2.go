//go:build android

package ocrv2

/*
#include <stdlib.h>
#cgo LDFLAGS: -lppocr
extern void* ppocr_v2_new(const char*,const char*,const char*,const char*,const char*,int*) __attribute__((weak));
extern char* ppocr_v2_detect(void*,const unsigned char*,int,int) __attribute__((weak));
extern void ppocr_v2_close(void*) __attribute__((weak));
void ppocr_free(char*);
static void* model_new(const char* dp,const char* db,const char* rp,const char* rb,const char* dict,int* rc) {
    if (!ppocr_v2_new || !ppocr_v2_detect || !ppocr_v2_close) { *rc = -100; return NULL; }
    return ppocr_v2_new(dp,db,rp,rb,dict,rc);
}
static char* model_detect(void* model,const unsigned char* rgb,int w,int h) {
    return ppocr_v2_detect(model,rgb,w,h);
}
static void model_close(void* model) { ppocr_v2_close(model); }
*/
import "C"

import (
	"encoding/json"
	"fmt"
	"image"
	"os"
	"path/filepath"
	"sync"
	"unsafe"

	"gomaton.dev/sdk/internal/frame"
	"gomaton.dev/sdk/ocr"
)

type Model struct {
	mu     sync.Mutex
	handle unsafe.Pointer
}

func Open(dir string) (*Model, error) {
	names := []string{"det.param", "det.bin", "rec.param", "rec.bin", "ppocr_keys_v1.txt"}
	paths := make([]*C.char, len(names))
	for i, name := range names {
		path := filepath.Join(dir, name)
		info, err := os.Stat(path)
		if err != nil {
			return nil, fmt.Errorf("ppocr v2: %w", err)
		}
		if !info.Mode().IsRegular() || info.Size() == 0 {
			return nil, fmt.Errorf("ppocr v2: invalid model file %s", path)
		}
		paths[i] = C.CString(path)
		defer C.free(unsafe.Pointer(paths[i]))
	}
	var rc C.int
	handle := C.model_new(paths[0], paths[1], paths[2], paths[3], paths[4], &rc)
	if rc == -100 {
		return nil, fmt.Errorf("ppocr v2: installed libppocr.so lacks the v2 model ABI")
	}
	if handle == nil {
		return nil, fmt.Errorf("ppocr v2: unable to load model files in %s (code %d)", dir, rc)
	}
	return &Model{handle: handle}, nil
}

func (m *Model) Detect(img *image.NRGBA) []ocr.Result {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.handle == nil || img == nil || img.Bounds().Empty() {
		return nil
	}
	rgb := frame.ImageRGB(img)
	w, h := img.Bounds().Dx(), img.Bounds().Dy()
	result := C.model_detect(m.handle, (*C.uchar)(unsafe.Pointer(&rgb[0])), C.int(w), C.int(h))
	if result == nil {
		return nil
	}
	defer C.ppocr_free(result)
	var items []ocr.Result
	if err := json.Unmarshal([]byte(C.GoString(result)), &items); err != nil {
		return nil
	}
	return items
}

func (m *Model) Close() {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.handle != nil {
		C.model_close(m.handle)
		m.handle = nil
	}
}
