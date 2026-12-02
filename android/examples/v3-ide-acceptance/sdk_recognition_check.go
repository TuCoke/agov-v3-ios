package main

import (
	"encoding/base64"
	"fmt"
	"gomaton.dev/sdk/imgui"

	"gomaton.dev/sdk/ppocr"
	"gomaton.dev/sdk/yolo"
	"image"
	"image/draw"
	_ "image/jpeg"
	_ "image/png"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
)

func loadSample(path string) (*image.NRGBA, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	src, _, err := image.Decode(f)
	if err != nil {
		return nil, err
	}
	im := image.NewNRGBA(src.Bounds())
	draw.Draw(im, im.Bounds(), src, src.Bounds().Min, draw.Src)
	return im, nil
}
func testRecognition(textPath, personPath string) {
	failures := 0
	check := func(name string, err error) {
		if err != nil {
			fmt.Println("FAIL", name, err)
			failures++
		} else {
			fmt.Println("PASS", name)
		}
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	ctx := imgui.CreateContext()
	if ctx == nil {
		panic("ImGui 创建上下文失败")
	}
	imgui.DestroyContextV(ctx)
	fmt.Println("PASS ImGui 上下文创建与释放")
	im, e := loadSample(textPath)
	if e != nil {
		panic(e)
	}
	for _, version := range []string{"v2", "v5"} {
		model := ppocr.New(version)
		e := fmt.Errorf("加载 OCR %s 失败", version)
		if model != nil {
			hits := model.OcrFromImage(im, "")
			model.Close()
			e = fmt.Errorf("expected HELLO, got %v", hits)
			for _, hit := range hits {
				if strings.Contains(strings.ToUpper(hit.Label), "HELLO") && hit.Width > 0 {
					e = nil
					break
				}
			}
		}
		check("PPOCR "+version+" text and box", e)
	}
	dir := filepath.Join(os.Getenv("AGOV_RES"), "models", "yolo")
	obj := yolo.New("v8", 2, filepath.Join(dir, "yolov8n.param"), filepath.Join(dir, "yolov8n.bin"), "")
	if obj == nil {
		panic("加载 YOLO v8 失败")
	}
	{
		boxes := obj.DetectFromImage(im)
		fmt.Println("YOLO text-only negative sample detections", len(boxes))
		if len(boxes) != 0 {
			e = fmt.Errorf("unexpected detections")
		}
		person, err := loadSample(personPath)
		if err == nil {
			err = fmt.Errorf("no person detected")
			obj.SetImage(person)
			for _, hit := range obj.Detect(0, 0, 0, 0, 99999) {
				fmt.Printf("detected %s %.3f (%d,%d %dx%d)\n", hit.Label, hit.Score, hit.X, hit.Y, hit.Width, hit.Height)
				if hit.Label == "person" && hit.Score >= 0.5 && hit.Width > 0 && hit.Height > 0 {
					err = nil
					break
				}
			}
		}
		check("YOLO person positive sample", err)
		raw, readErr := os.ReadFile(personPath)
		if readErr != nil {
			panic(readErr)
		}
		byPath := obj.DetectFromPath(personPath)
		byBase64 := obj.DetectFromBase64(base64.StdEncoding.EncodeToString(raw))
		if len(byPath) == 0 || !reflect.DeepEqual(byPath, byBase64) || obj.DetectFromBase64("%%%") != nil {
			check("YOLO encoded inputs", fmt.Errorf("inconsistent detections"))
		} else {
			check("YOLO encoded inputs", nil)
		}
		obj.Close()
	}
	check("YOLO negative sample", e)
	if failures > 0 {
		panic(fmt.Sprintf("%d recognition checks failed", failures))
	}
}
