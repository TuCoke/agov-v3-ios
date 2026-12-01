// Package ppocr runs PP-OCRv2 or PP-OCRv5 on the device.
package ppocr

import (
	"image"

	"sync/atomic"

	"gomaton.dev/sdk/ocr"
)

type v2Model interface {
	Detect(*image.NRGBA) []ocr.Result
	Close()
}

type Ppocr struct {
	closed atomic.Bool
	v2     v2Model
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

func New(version string) *Ppocr { var r0 *Ppocr; return r0 }

func NewWithError(version string) (*Ppocr, error) { var r0 *Ppocr; var r1 error; return r0, r1 }

func (p *Ppocr) Ocr(x1, y1, x2, y2 int, color string, displayID int) []Result {
	var r0 []Result
	return r0
}

func (p *Ppocr) OcrFromImage(img *image.NRGBA, color string) []Result { var r0 []Result; return r0 }

// colorMask converts matching text pixels to dark ink on a white background.

func (p *Ppocr) OcrFromBase64(encoded, color string) []Result { var r0 []Result; return r0 }

func (p *Ppocr) OcrFromPath(path, color string) []Result { var r0 []Result; return r0 }

// Close releases this handle and its v2 model. The shared v5 model remains available.
func (p *Ppocr) Close() {}
