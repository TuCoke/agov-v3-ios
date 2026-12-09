package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"image"
	"os"
	"path/filepath"
	"strings"
	"time"

	"gomaton.dev/sdk/app"
	"gomaton.dev/sdk/device"
	"gomaton.dev/sdk/files"
	"gomaton.dev/sdk/images"
	"gomaton.dev/sdk/opencv"
	"gomaton.dev/sdk/ppocr"
	"gomaton.dev/sdk/storages"
	"gomaton.dev/sdk/system"
	"gomaton.dev/sdk/utils"
	"gomaton.dev/sdk/yolo"
)

// Independent SDK smoke suite. Calls public APIs only, never internal packages.
// Supply known fixtures in resources/sdk-tests to enable actual recognition.
type sdkResult struct {
	Name, Status, Detail string
	Milliseconds         float64
}

func runSDKChecks(ctx context.Context, checks *acceptance) {
	var results []sdkResult
	test := func(name string, fn func() error) {
		if ctx.Err() != nil {
			return
		}
		start := time.Now()
		r := sdkResult{Name: name, Status: "PASS"}
		// Recover a Go panic for the report; native process crashes cannot be caught here.
		func() {
			defer func() {
				if e := recover(); e != nil {
					r.Status = "FAIL"
					r.Detail = fmt.Sprint(e)
				}
			}()
			if err := fn(); err != nil {
				r.Status = "FAIL"
				r.Detail = err.Error()
			}
		}()
		r.Milliseconds = float64(time.Since(start).Microseconds()) / 1000
		results = append(results, r)
		if r.Status == "PASS" {
			checks.passed(name)
		} else {
			checks.failed(name + ": " + r.Detail)
		}
	}
	skip := func(name, why string) {
		results = append(results, sdkResult{Name: name, Status: "SKIP", Detail: why})
		checks.skip(name + ": " + why)
	}
	test("device.GetDisplayInfo/IsScreenOn/IsScreenUnlock/GetBattery", func() error {
		w, h, s, _ := device.GetDisplayInfo()
		if w <= 0 || h <= 0 || s <= 0 {
			return fmt.Errorf("无效显示信息")
		}
		if !device.IsScreenOn() || !device.IsScreenUnlock() {
			return fmt.Errorf("需亮屏解锁")
		}
		b := device.GetBattery()
		if b < 0 || b > 100 {
			return fmt.Errorf("电量读取失败 %d", b)
		}
		return nil
	})
	test("system.GetPid/GetMemoryUsage（当前脚本）", func() error {
		pid := system.GetPid("")
		if pid != os.Getpid() {
			return fmt.Errorf("PID不匹配 %d/%d", pid, os.Getpid())
		}
		if system.GetMemoryUsage(pid) <= 0 {
			return fmt.Errorf("驻留内存不可读")
		}
		return nil
	})
	test("app.GetList/IsInstalled/GetName/GetInstallPath", func() error {
		if len(app.GetList(true)) == 0 {
			return fmt.Errorf("应用列表为空")
		}
		const id = "com.apple.calculator"
		if !app.IsInstalled(id) || app.GetName(id) == "" || app.GetInstallPath(id) == "" {
			return fmt.Errorf("计算器安装信息不可读")
		}
		return nil
	})
	test("images.CaptureScreen 主屏/独立像素/ROI/Save", func() error { return screenshotCheck(0) })
	test("images.PNG往返/Clip/Resize/FindImageFromImage", imageCheck)
	test("images.Grayscale/Rotate/EncodeToBase64/ReadFromBase64", func() error {
		im := image.NewNRGBA(image.Rect(0, 0, 32, 24))
		for i := 0; i < len(im.Pix); i += 4 {
			im.Pix[i] = 255
			im.Pix[i+3] = 255
		}
		g := images.Grayscale(im)
		if g == nil || g.Bounds() != im.Bounds() {
			return fmt.Errorf("灰度尺寸错误")
		}
		rotated := images.Rotate(im, 90)
		if rotated == nil || rotated.Bounds().Dx() != 24 || rotated.Bounds().Dy() != 32 {
			return fmt.Errorf("90度旋转尺寸错误")
		}
		decoded := images.ReadFromBase64(images.EncodeToBase64(im, "png", 100))
		if decoded == nil || !bytes.Equal(im.Pix, decoded.Pix) {
			return fmt.Errorf("Base64像素往返错误")
		}
		return nil
	})
	test("files.Create/Write/Read/Append/Copy/Move/Remove/ReadPlist", func() error {
		dir, err := os.MkdirTemp("", "agov-sdk-check-")
		if err != nil {
			return err
		}
		defer os.Remove(dir)
		paths := []string{filepath.Join(dir, "a.txt"), filepath.Join(dir, "b.txt"), filepath.Join(dir, "c.txt"), filepath.Join(dir, "test.plist")}
		defer func() {
			for _, p := range paths {
				files.Remove(p)
			}
		}()
		if !files.Create(paths[0]) {
			return fmt.Errorf("Create失败")
		}
		files.Write(paths[0], "sdk测试")
		files.Append(paths[0], "-ok")
		if !files.Exists(paths[0]) || !files.IsFile(paths[0]) || files.Read(paths[0]) != "sdk测试-ok" {
			return fmt.Errorf("读写不一致")
		}
		if !files.Copy(paths[0], paths[1]) || !files.Move(paths[1], paths[2]) || files.Read(paths[2]) != "sdk测试-ok" {
			return fmt.Errorf("复制/移动不一致")
		}
		if !files.WritePlist(paths[3], map[string]interface{}{"probe": "ok"}) || files.GetPlistValue(paths[3], "probe") != "ok" {
			return fmt.Errorf("plist往返失败")
		}
		if !files.Remove(paths[2]) || files.Exists(paths[2]) {
			return fmt.Errorf("Remove失败")
		}
		return nil
	})
	test("storages.Put/Get/Contains/GetAll/Remove（独立测试键）", func() error {
		const table = "agov-sdk-acceptance"
		key := fmt.Sprintf("probe-%d", time.Now().UnixNano())
		defer storages.Remove(table, key)
		storages.Put(table, key, "中文-ok")
		if !storages.Contains(table, key) || storages.Get(table, key) != "中文-ok" || storages.GetAll(table)[key] != "中文-ok" {
			return fmt.Errorf("存储往返错误")
		}
		storages.Remove(table, key)
		if storages.Contains(table, key) {
			return fmt.Errorf("存储删除失败")
		}
		return nil
	})
	test("opencv.ImageToMatRGB/Rows/Cols/Resize/ToImage/Close", func() error {
		im := image.NewNRGBA(image.Rect(0, 0, 32, 24))
		for i := 3; i < len(im.Pix); i += 4 {
			im.Pix[i] = 255
		}
		src, err := opencv.ImageToMatRGB(im)
		if err != nil {
			return err
		}
		defer src.Close()
		if src.Empty() || src.Rows() != 24 || src.Cols() != 32 {
			return fmt.Errorf("Mat尺寸错误")
		}
		dst := opencv.NewMat()
		defer dst.Close()
		opencv.Resize(src, &dst, image.Pt(16, 12), 0, 0, opencv.InterpolationLinear)
		out, err := dst.ToImage()
		if err != nil {
			return err
		}
		if out == nil || out.Bounds().Size() != image.Pt(16, 12) {
			return fmt.Errorf("Resize/ToImage尺寸错误")
		}
		return nil
	})
	test("utils.Sleep", func() error {
		t := time.Now()
		utils.Sleep(20)
		if time.Since(t) < 15*time.Millisecond {
			return fmt.Errorf("Sleep提前返回")
		}
		return nil
	})
	ocrPath := "resources/sdk-tests/ocr.png"
	expected, expectErr := os.ReadFile("resources/sdk-tests/ocr-expected.txt")
	if files.Exists(ocrPath) && expectErr == nil && strings.TrimSpace(string(expected)) != "" {
		for _, version := range []string{"v2", "v5"} {
			version := version
			test("ppocr."+version+"识别已知文字", func() error {
				p := ppocr.New(version)
				if p == nil {
					return fmt.Errorf("模型加载失败")
				}
				defer p.Close()
				found := p.OcrFromPath(ocrPath, "")
				var all strings.Builder
				for _, r := range found {
					all.WriteString(r.Label)
				}
				if !strings.Contains(all.String(), strings.TrimSpace(string(expected))) {
					return fmt.Errorf("识别未包含期望文字：%s", all.String())
				}
				return nil
			})
		}
	} else {
		skip("ppocr v2/v5真实识别", "放入 resources/sdk-tests/ocr.png 与 ocr-expected.txt 后自动执行")
	}
	var yconfig struct{ Version, Param, Bin, Labels, Image, ExpectedLabel string }
	cfg, err := os.ReadFile("resources/sdk-tests/yolo.json")
	if err == nil && json.Unmarshal(cfg, &yconfig) == nil && yconfig.ExpectedLabel != "" {
		test("yolo模型真实检测", func() error {
			y := yolo.New(yconfig.Version, 1, yconfig.Param, yconfig.Bin, yconfig.Labels)
			if y == nil {
				return fmt.Errorf("YOLO加载失败")
			}
			defer y.Close()
			for _, r := range y.DetectFromPath(yconfig.Image) {
				if r.Label == yconfig.ExpectedLabel && r.Score > 0 {
					return nil
				}
			}
			return fmt.Errorf("未检出期望标签 %s", yconfig.ExpectedLabel)
		})
	} else {
		skip("yolo真实检测", "配置 resources/sdk-tests/yolo.json 以及期望标签后自动执行")
	}
	for _, pkg := range []string{"apkctl", "console", "dotocr", "https", "hud", "ime", "imgui", "media", "plugin", "rhino"} {
		skip(pkg, "本轮未配置独立夹具/宿主会话或需要人工交互；不代表整个包通过")
	}
	skip("uiacc/motion/vdisplay", "由main后续逐屏检查；代码点击默认关闭，旋转/放大与主屏隔离人工验收")
	skip("安装卸载/重启/短信/修改系统设置/清空数据", "不自动执行这些有副作用的方法")
	skip("H.264", "当前iOS公开SDK未开放video包，需独立编码验收项目")
	path := "test-output/sdk-checks-" + time.Now().Format("20060102-150405") + ".json"
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		checks.failed("SDK报告目录：" + err.Error())
		return
	}
	b, err := json.MarshalIndent(map[string]interface{}{"time": time.Now(), "results": results, "scope": "smoke checks; unlisted overloads and side-effect APIs are NOT_RUN; this is not all APIs passed"}, "", "  ")
	if err == nil {
		err = os.WriteFile(path, b, 0644)
	}
	if err != nil {
		checks.failed("SDK报告写入：" + err.Error())
	} else {
		fmt.Println("[SDK报告] 手机脚本目录", path)
	}
}
