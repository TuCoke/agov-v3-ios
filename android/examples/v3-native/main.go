package main

import (
	"encoding/base64"
	"fmt"
	"gomaton.dev/sdk/imgui"
	"gomaton.dev/sdk/opencv"
	"gomaton.dev/sdk/ppocr"
	"gomaton.dev/sdk/yolo"
	"image"
	"image/draw"
	_ "image/jpeg"
	_ "image/png"
	"os"
	"path/filepath"
	"reflect"
	"strings"
)

func graphics() error {
	if e := imgui.InitOffscreen(320, 240); e != nil {
		return e
	}
	defer imgui.Close()
	for i := 0; i < 3; i++ {
		if !imgui.RenderFrame(func() {
			if imgui.Begin("SDK") {
				imgui.Text("Hello Android")
				imgui.Button("OK")
			}
			imgui.End()
		}) {
			return fmt.Errorf("frame failed")
		}
	}
	im := imgui.ReadFrame()
	if im == nil || im.Bounds().Dx() != 320 || im.Bounds().Dy() != 240 {
		return fmt.Errorf("invalid frame")
	}
	for y := 0; y < 240; y++ {
		for x := 0; x < 320; x++ {
			if im.NRGBAAt(x, y) != im.NRGBAAt(0, 0) {
				return nil
			}
		}
	}
	return fmt.Errorf("frame empty")
}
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
func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "usage: v3-native text.png person.jpg")
		os.Exit(2)
	}
	failures := 0
	check := func(name string, err error) {
		if err != nil {
			fmt.Println("FAIL", name, err)
			failures++
		} else {
			fmt.Println("PASS", name)
		}
	}
	check("ImGui offscreen draw/readback", graphics())
	for _, test := range []struct {
		value fmt.Stringer
		want  string
	}{
		{opencv.MatTypeCV8U, "CV8U"},
		{opencv.CompareEQ, "eq"},
		{opencv.CovarScrambled, "covar-scrambled"},
		{opencv.DftForward, "dft-forward"},
		{opencv.Rotate90Clockwise, "rotate-90-clockwise"},
		{opencv.KMeansRandomCenters, "kmeans-random-centers"},
		{opencv.NormInf, "norm-inf"},
		{opencv.Count, "count"},
		{opencv.SolveDecompositionLu, "solve-decomposition-lu"},
		{opencv.ReduceSum, "reduce-sum"},
		{opencv.SortEveryRow, "sort-every-row"},
		{opencv.ColorBGRToBGRA, "color-bgr-to-bgra"},
		{opencv.HistCmpCorrel, "hist-cmp-correl"},
		{opencv.DistanceLabelCComp, "distance-label-ccomp"},
		{opencv.DistanceMask3, "distance-mask3"},
		{opencv.RetrievalExternal, "retrieval-external"},
		{opencv.ChainApproxNone, "chain-approx-none"},
		{opencv.CCL_WU, "ccl-wu"},
		{opencv.CC_STAT_LEFT, "cc-stat-left"},
		{opencv.TmSqdiff, "tm-sq-diff"},
		{opencv.MorphRect, "morph-rect"},
		{opencv.MorphErode, "morph-erode"},
		{opencv.BorderConstant, "border-constant"},
		{opencv.GCInitWithRect, "gc-init-with-rect"},
		{opencv.HoughStandard, "hough-standard"},
		{opencv.ThresholdBinary, "threshold-binary"},
		{opencv.AdaptiveThresholdMean, "adaptative-threshold-mean"},
		{opencv.FontHersheySimplex, "font-hershey-simplex"},
		{opencv.Filled, "filled"},
		{opencv.InterpolationNearestNeighbor, "interpolation-nearest-neighbor"},
		{opencv.ColormapAutumn, "colormap-autumn"},
		{opencv.DistUser, "dist-user"},
	} {
		if got := test.value.String(); got != test.want {
			check("OpenCV enum", fmt.Errorf("got %q want %q", got, test.want))
		}
	}
	fmt.Println("OpenCV enum families checked:", 32)
	im, e := loadSample(os.Args[1])
	if e != nil {
		panic(e)
	}
	for _, version := range []string{"v2", "v5"} {
		model, e := ppocr.NewWithError(version)
		if e == nil {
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
	obj, e := yolo.NewWithError(filepath.Join(dir, "yolov8n.param"), filepath.Join(dir, "yolov8n.bin"), "", 640, 0.5, 0.45)
	if e == nil {
		boxes := obj.DetectFromImage(im)
		fmt.Println("YOLO text-only negative sample detections", len(boxes))
		if len(boxes) != 0 {
			e = fmt.Errorf("unexpected detections")
		}
		person, err := loadSample(os.Args[2])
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
		raw, readErr := os.ReadFile(os.Args[2])
		if readErr != nil {
			panic(readErr)
		}
		byPath := obj.DetectFromPath(os.Args[2])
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
		os.Exit(1)
	}
}
