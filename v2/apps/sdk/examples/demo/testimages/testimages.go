// Package testimages 测试 images 包(截图 / 找色 / 找图 / 图像处理)。
package testimages

import (
	"gomaton.dev/sdk/images"
	"gomaton.dev/sdk/utils"
	"testdemoSDK/demo/tk"
)

func Run() {
	tk.Sec("images —— 截图 / 找色 / 找图")

	// ---- 截图 ----
	raw := images.Screencap(720, 80)
	tk.V("Screencap(720,q80) bytes", len(raw))

	full := images.Capture(0, 0, -1, -1)
	if full == nil {
		tk.N("Capture 返回 nil —— 截屏失败,后续找图/像素跳过")
		return
	}
	tk.V("Capture 尺寸", utils.Sprintf("%dx%d", full.Bounds().Dx(), full.Bounds().Dy()))

	// ---- 像素 / 颜色 ----
	tk.V("Pixel(100,100)", images.Pixel(100, 100, 0))
	tk.V("ColorOf(\"FF0000\")", images.ColorOf("FF0000"))
	px := images.Pixel(100, 100, 0)
	tk.V("CmpColor(100,100,自身)", images.CmpColor(100, 100, px, 0.9, 0))
	tk.V("CountColor(自身色)", images.CountColor(0, 0, 200, 200, px, 1.0))
	fx, fy := images.FindColor(0, 0, -1, -1, px, 1.0, 0, 0)
	tk.V("FindColor(自身色)", utils.Sprintf("(%d,%d)", fx, fy))

	// ---- 找图闭环:截一小块 → 编码 → 回找,应命中 ----
	region := images.Capture(0, 0, 200, 200)
	if region != nil {
		tpl := images.Encode(region, "png", 100)
		tk.V("Encode(region,png) bytes", len(tpl))
		m := images.FindImage(tpl, 0.9)
		tk.V("FindImage(自身块) Found", utils.Sprintf("%v @(%d,%d) score=%.3f", m.Found, m.X, m.Y, m.Score))
		ms := images.FindImageScaled(tpl, 0.9)
		tk.V("FindImageScaled Found", ms.Found)
	}

	// ---- 图像处理(纯函数) ----
	small := images.Resize(full, 100, 100)
	tk.V("Resize->100x100", utils.Sprintf("%dx%d", small.Bounds().Dx(), small.Bounds().Dy()))
	rot := images.Rotate(full, 90)
	tk.V("Rotate(90)", utils.Sprintf("%dx%d", rot.Bounds().Dx(), rot.Bounds().Dy()))
	clip := images.Clip(full, 0, 0, 50, 50)
	tk.V("Clip(0,0,50,50)", utils.Sprintf("%dx%d", clip.Bounds().Dx(), clip.Bounds().Dy()))
	gray := images.Grayscale(full)
	tk.V("Grayscale", utils.Sprintf("%dx%d", gray.Bounds().Dx(), gray.Bounds().Dy()))

	// ---- 存盘 ----
	tk.A("Save(->/data/local/tmp/agov-shot.png)", images.SaveWithError(full, "/data/local/tmp/agov-shot.png", 90) == nil)
}
