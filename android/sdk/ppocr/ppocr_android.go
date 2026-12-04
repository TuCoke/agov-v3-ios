//go:build android

// Package ppocr runs PP-OCRv2 or PP-OCRv5 on the device.
package ppocr

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"gomaton.dev/sdk/internal/displayid"
	"image"
	"image/draw"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"

	"gomaton.dev/sdk/files"
	"gomaton.dev/sdk/images"
	"gomaton.dev/sdk/internal/ocrv2"
	"gomaton.dev/sdk/ocr"
	"gomaton.dev/sdk/vdisplay"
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

func New(version string) *Ppocr {
	model, _ := NewWithError(version)
	return model
}

func NewWithError(version string) (*Ppocr, error) {
	if version == "v2" {
		model, err := ocrv2.Open(filepath.Join(files.ResDir(), "models", "ocr-v2"))
		if err != nil {
			return nil, err
		}
		return &Ppocr{v2: model}, nil
	}
	if version != "" && version != "v5" {
		return nil, fmt.Errorf("ppocr: unsupported model version %q", version)
	}
	if err := ocr.Load(""); err != nil {
		return nil, err
	}
	return &Ppocr{}, nil
}

func (p *Ppocr) Ocr(x1, y1, x2, y2 int, color string, displayIDs ...int) []Result {
	displayID := displayid.First(displayIDs)
	if p == nil || p.closed.Load() {
		return nil
	}
	if displayID == 0 {
		if color == "" && p.v2 == nil {
			return results(ocr.Region(x1, y1, x2, y2))
		}
		return offsetResults(p.OcrFromImage(images.Capture(x1, y1, x2, y2), color), image.Pt(max(0, x1), max(0, y1)))
	}
	display := vdisplay.Lookup(displayID)
	if display == nil {
		return nil
	}
	img, err := display.Capture()
	if err != nil {
		return nil
	}
	if x2 <= 0 {
		x2 = img.Bounds().Max.X
	}
	if y2 <= 0 {
		y2 = img.Bounds().Max.Y
	}
	area := (image.Rectangle{Min: image.Pt(x1, y1), Max: image.Pt(x2, y2)}).Intersect(img.Bounds())
	if area.Empty() {
		return nil
	}
	return offsetResults(p.OcrFromImage(img.SubImage(area).(*image.NRGBA), color), area.Min)
}

func offsetResults(found []Result, origin image.Point) []Result {
	for i := range found {
		found[i].X += origin.X
		found[i].Y += origin.Y
		found[i].CenterX += origin.X
		found[i].CenterY += origin.Y
	}
	return found
}

func (p *Ppocr) OcrFromImage(img *image.NRGBA, color string) []Result {
	if p == nil || p.closed.Load() || img == nil || img.Bounds().Empty() {
		return nil
	}
	if color != "" {
		img = colorMask(img, color)
		if img == nil {
			return nil
		}
	}
	if p.v2 != nil {
		return results(p.v2.Detect(img))
	}
	return results(ocr.FromImage(img))
}

// colorMask converts matching text pixels to dark ink on a white background.
func colorMask(img *image.NRGBA, spec string) *image.NRGBA {
	base, tolerance, hasTolerance := strings.Cut(strings.TrimSpace(spec), "-")
	if len(base) != 6 || (hasTolerance && len(tolerance) != 6) {
		return nil
	}
	rgb, err := strconv.ParseUint(base, 16, 24)
	if err != nil {
		return nil
	}
	var delta uint64
	if hasTolerance {
		delta, err = strconv.ParseUint(tolerance, 16, 24)
		if err != nil {
			return nil
		}
	}
	var lo, hi [3]int
	for c := range lo {
		shift := uint(16 - 8*c)
		target, spread := int(rgb>>shift&255), int(delta>>shift&255)
		lo[c], hi[c] = target-spread, target+spread
	}
	w, h := img.Bounds().Dx(), img.Bounds().Dy()
	mask := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		src := img.PixOffset(img.Rect.Min.X, img.Rect.Min.Y+y)
		for x := 0; x < w; x++ {
			i, j := src+x*4, y*mask.Stride+x*4
			ink := img.Pix[i+3] != 0
			for c := range lo {
				v := int(img.Pix[i+c])
				ink = ink && lo[c] <= v && v <= hi[c]
			}
			if !ink {
				mask.Pix[j], mask.Pix[j+1], mask.Pix[j+2] = 255, 255, 255
			}
			mask.Pix[j+3] = 255
		}
	}
	return mask
}

func (p *Ppocr) OcrFromBase64(encoded, color string) []Result {
	raw, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return nil
	}
	return p.decode(raw, color)
}

func (p *Ppocr) OcrFromPath(path, color string) []Result {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	return p.decode(raw, color)
}

func (p *Ppocr) decode(raw []byte, color string) []Result {
	img, _, err := image.Decode(bytes.NewReader(raw))
	if err != nil {
		return nil
	}
	dst := image.NewNRGBA(image.Rect(0, 0, img.Bounds().Dx(), img.Bounds().Dy()))
	draw.Draw(dst, dst.Bounds(), img, img.Bounds().Min, draw.Src)
	return p.OcrFromImage(dst, color)
}

// Close releases this handle and its v2 model. The shared v5 model remains available.
func (p *Ppocr) Close() {
	if p != nil && !p.closed.Swap(true) && p.v2 != nil {
		p.v2.Close()
	}
}

func results(items []ocr.Result) []Result {
	if len(items) == 0 {
		return nil
	}
	out := make([]Result, 0, len(items))
	for _, r := range items {
		out = append(out, Result{X: r.X, Y: r.Y, Width: r.W, Height: r.H, Label: r.Text, Score: r.Score, CenterX: r.X + r.W/2, CenterY: r.Y + r.H/2})
	}
	return out
}
