package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"

	"gomaton.dev/sdk/device"
	"gomaton.dev/sdk/files"
	"gomaton.dev/sdk/images"
)

func main() {
	runLandlordOnly()
	log.Printf("v3 Android SDK 验收开始，设备 %s %s，Android %s (API %d)", device.Brand, device.Model, device.Release, device.SdkInt)
	asset := func(name string) string { return files.Path(filepath.Join("sdk-check", name)) }
	cases := []struct {
		name string
		run  func()
	}{
		{"主屏截图、分辨率与裁剪", func() {
			frame := images.CaptureScreen(0, 0, 0, 0, 0)
			crop := images.CaptureScreen(0, 0, 32, 24, 0)
			if frame == nil || frame.Bounds().Empty() || crop == nil || crop.Bounds().Dx() != 32 || crop.Bounds().Dy() != 24 {
				panic("截图为空或裁剪尺寸不符")
			}
			log.Printf("主屏 %d × %d，裁剪 32 × 24", frame.Bounds().Dx(), frame.Bounds().Dy())
		}},
		{"插件、设备属性、进程和应用图标", func() { testPlugin(asset("plugin-probe.apk")) }},
		{"临时副屏点击、长按、滑动、节点和截图找图", func() {
			raw, err := os.ReadFile(asset("public-audit-input.dex"))
			if err != nil {
				panic(err)
			}
			dir, err := os.MkdirTemp(filepath.Dir(asset("public-audit-input.dex")), ".sdk-input-")
			if err != nil {
				panic(err)
			}
			defer os.RemoveAll(dir)
			dex := filepath.Join(dir, "input.dex")
			if err := os.WriteFile(dex, raw, 0400); err != nil {
				panic(err)
			}
			testSecondaryDisplay(dex)
		}},
		{"ImGui 上下文、PPOCR 和 YOLO 识别", func() { testRecognition(asset("ocr-hello-test.png"), asset("yolo-positive.jpg")) }},
	}
	failed := 0
	for i, test := range cases {
		log.Printf("[%d/%d] %s", i+1, len(cases), test.name)
		if err := runCheck(test.run); err != nil {
			log.Printf("[FAIL] %s：%v", test.name, err)
			failed++
		} else {
			log.Printf("[PASS] %s", test.name)
		}
	}
	log.Printf("验收结束：通过 %d 组，失败 %d 组", len(cases)-failed, failed)
	if failed != 0 {
		os.Exit(1)
	}
}

func runCheck(run func()) (err error) {
	defer func() {
		if problem := recover(); problem != nil {
			err = fmt.Errorf("%v", problem)
		}
	}()
	run()
	return nil
}
