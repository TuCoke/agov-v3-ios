//go:build ios && cgo

package main

import "C"
import (
	"fmt"
	"gomaton.dev/sdk/opencv"
	"gomaton.dev/sdk/ppocr"
	"gomaton.dev/sdk/yolo"
	"image"
	"os"
)

//export AGOVRun
func AGOVRun() {
	mat := opencv.NewMatWithSize(24, 32, opencv.MatTypeCV8UC3)
	defer mat.Close()
	if mat.Empty() || mat.Rows() != 24 || mat.Cols() != 32 {
		panic("OpenCV matrix failed")
	}
	fixture := image.NewNRGBA(image.Rect(0, 0, 128, 64))
	for i := range fixture.Pix {
		fixture.Pix[i] = 255
	}
	for _, version := range []string{"v2", "v5"} {
		ocr := ppocr.New(version)
		if ocr == nil {
			panic("missing or incompatible OCR model: " + version)
		}
		result := ocr.OcrFromImage(fixture, "")
		ocr.Close()
		fmt.Printf("OCR %s blank image: %d results\n", version, len(result))
	}
	if len(os.Args) == 5 {
		model := yolo.New(os.Args[1], 1, os.Args[2], os.Args[3], os.Args[4])
		if model == nil {
			panic("YOLO model load failed")
		}
		defer model.Close()
		fmt.Printf("YOLO blank image: %d results\n", len(model.DetectFromImage(fixture)))
	}
}
func main() {}
