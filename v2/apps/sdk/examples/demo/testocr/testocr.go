// Package testocr 测试 ocr 包(端上文字识别,PP-OCRv5)。
// 依赖 resources/models/ocr 模型;测试前打开设置让屏幕上有中文。
package testocr

import (
	"gomaton.dev/sdk/app"
	"gomaton.dev/sdk/files"
	"gomaton.dev/sdk/ocr"
	"gomaton.dev/sdk/utils"
	"testdemoSDK/demo/tk"
)

func Run() {
	tk.Sec("ocr —— 端上文字识别")

	app.Launch("com.android.settings", 0)
	utils.Sleep(1500)

	// 加载模型(缺省目录 resources/models/ocr)
	modelDir := files.Path("models/ocr")
	tk.V("模型目录", modelDir)
	if err := ocr.Load(modelDir); err != nil {
		tk.N("Load 失败: %v —— 后续 OCR 跳过", err)
		return
	}
	tk.V("Loaded()", ocr.Loaded())

	res := ocr.Screen()
	tk.V("Screen() 识别条数", len(res))
	for i, r := range res {
		if i >= 8 {
			tk.N("  …(只列前 8 条)")
			break
		}
		tk.N("  \"%s\" @(%d,%d) score=%.2f", r.Text, r.X, r.Y, r.Score)
	}

	// 区域识别
	rg := ocr.Region(0, 0, -1, 400)
	tk.V("Region(顶部) 条数", len(rg))

	// 找特定文字
	if r, ok := ocr.FindText("设置"); ok {
		tk.V("FindText(设置)", utils.Sprintf("命中 @(%d,%d)", r.X, r.Y))
	} else {
		tk.N("FindText(设置) 未命中(该机型设置页可能无此字)")
	}

	ocr.Close()
	tk.A("Close", true)
}
