package main

import (
	"bytes"
	"fmt"
	"image"
	"image/draw"
	"math/rand"
	"os"
	"path/filepath"
	"time"

	"gomaton.dev/sdk/images"
	"gomaton.dev/sdk/uiacc"
)

type acceptance struct{ pass, fail, skipped int }

func (a *acceptance) passed(name string) { a.pass++; fmt.Println("[PASS]", name) }
func (a *acceptance) failed(name string) { a.fail++; fmt.Println("[FAIL]", name) }
func (a *acceptance) skip(name string)   { a.skipped++; fmt.Println("[SKIP]", name) }
func (a *acceptance) run(name string, fn func() error) {
	if err := fn(); err != nil {
		a.failed(name + ": " + err.Error())
	} else {
		a.passed(name)
	}
}
func (a *acceptance) summary() {
	fmt.Printf("[清单] 自动检查通过 %d，失败 %d，跳过/待人工 %d；像素存在不等于接管与触摸验收通过\n", a.pass, a.fail, a.skipped)
}

func screenshotCheck(id int) error {
	im := images.CaptureScreen(0, 0, 0, 0, id)
	if im == nil || im.Bounds().Empty() {
		return fmt.Errorf("displayId=%d 未取得截图", id)
	}
	r := image.Rect(8, 8, min(72, im.Bounds().Dx()), min(72, im.Bounds().Dy()))
	if r.Empty() {
		return fmt.Errorf("截图尺寸过小")
	}
	before := bytes.Clone(im.Pix)
	region := images.CaptureScreen(r.Min.X, r.Min.Y, r.Max.X, r.Max.Y, id)
	if region == nil || region.Bounds().Size() != r.Size() {
		return fmt.Errorf("小区域截图尺寸错误")
	}
	if !bytes.Equal(before, im.Pix) {
		return fmt.Errorf("后续截图覆盖了已返回像素")
	}
	// 动画页面两次截图不要求相同；严格ROI像素对照另由原生回归夹具验收。
	dir := filepath.Join("test-output", time.Now().Format("20060102-150405"))
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	path := filepath.Join(dir, fmt.Sprintf("display-%d.png", id))
	if !images.Save(im, path, 100) {
		return fmt.Errorf("保存截图失败：%s", path)
	}
	fmt.Printf("[截图] displayId=%d %dx%d；文件在手机脚本目录 %s\n", id, im.Bounds().Dx(), im.Bounds().Dy(), path)
	return nil
}

func imageCheck() error {
	im := image.NewNRGBA(image.Rect(0, 0, 128, 96))
	_, _ = rand.New(rand.NewSource(209)).Read(im.Pix)
	for i := 3; i < len(im.Pix); i += 4 {
		im.Pix[i] = 255
	}
	b := images.EncodeToBytes(im, "png", 100)
	decoded := images.ReadFromBytes(b)
	if decoded == nil || decoded.Bounds() != im.Bounds() || !bytes.Equal(decoded.Pix, im.Pix) {
		return fmt.Errorf("PNG像素往返不一致")
	}
	template := image.NewNRGBA(image.Rect(0, 0, 16, 16))
	draw.Draw(template, template.Bounds(), im, image.Pt(20, 30), draw.Src)
	t := images.EncodeToBytes(template, "png", 100)
	x, y := images.FindImageFromImage(im, &t, false, false, .999)
	if x != 20 || y != 30 {
		return fmt.Errorf("找图坐标(%d,%d)，应为(20,30)", x, y)
	}
	clip := images.Clip(im, 20, 30, 36, 46)
	if clip == nil || clip.Bounds().Dx() != 16 || clip.Bounds().Dy() != 16 {
		return fmt.Errorf("裁剪尺寸错误")
	}
	resized := images.Resize(im, 64, 48)
	if resized == nil || resized.Bounds().Size() != image.Pt(64, 48) {
		return fmt.Errorf("缩放尺寸错误")
	}
	return nil
}

func nodeCheck(id int) error {
	u := uiacc.New(id)
	if u == nil {
		return fmt.Errorf("无法创建节点采集器")
	}
	defer u.Release()
	for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline); {
		if nodes := u.Find(); len(nodes) > 0 {
			fmt.Printf("[节点] displayId=%d，数量=%d；未自动操作\n", id, len(nodes))
			return nil
		}
		time.Sleep(100 * time.Millisecond)
	}
	return fmt.Errorf("displayId=%d，5秒内无节点，请检查AX权限和目标画面", id)
}
