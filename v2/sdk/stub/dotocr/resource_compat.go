package dotocr

import (
	"image"

	"sync"
	"sync/atomic"
)

var dictionaries sync.Map
var nextDictionary atomic.Int64

func SetDict(content string) int { var r0 int; return r0 }

// SetDictFromResource loads a point-matrix dictionary entry from resources/agov.rc.
func SetDictFromResource(filename string) int { var r0 int; return r0 }

func FindStr(x1, y1, x2, y2 int, text, threshold string, sim float32, dictHandle, displayId int) (int, int) {
	var r0 int
	var r1 int
	return r0, r1
}

func FindStrFromImage(img *image.NRGBA, text, threshold string, sim float32, dictHandle int) (int, int) {
	var r0 int
	var r1 int
	return r0, r1
}

func FindStrFromBase64(b64, text, threshold string, sim float32, dictHandle int) (int, int) {
	var r0 int
	var r1 int
	return r0, r1
}

func FindStrFromPath(path, text, threshold string, sim float32, dictHandle int) (int, int) {
	var r0 int
	var r1 int
	return r0, r1
}

func Ocr(x1, y1, x2, y2 int, threshold string, sim float32, asJSON bool, dictHandle, displayId int) string {
	var r0 string
	return r0
}

func OcrFromImage(img *image.NRGBA, threshold string, sim float32, asJSON bool, dictHandle int) string {
	var r0 string
	return r0
}

func OcrFromBase64(b64, threshold string, sim float32, asJSON bool, dictHandle int) string {
	var r0 string
	return r0
}

func OcrFromPath(path, threshold string, sim float32, asJSON bool, dictHandle int) string {
	var r0 string
	return r0
}

type recognition struct {
	Text   string  `json:"text"`
	X      int     `json:"x"`
	Y      int     `json:"y"`
	Width  int     `json:"width"`
	Height int     `json:"height"`
	Score  float64 `json:"score"`
}

// Read in scan order. A cell occupied by a matching template is consumed
// once; among templates anchored to the same point use the closest match.
