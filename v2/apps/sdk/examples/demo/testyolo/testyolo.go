// Package testyolo 测试 yolo 包(目标检测,ncnn)。
// 依赖 resources/models/yolo 下的 param/bin/labels;本 demo 未带 yolo 模型时如实跳过。
package testyolo

import (
	"gomaton.dev/sdk/files"
	"gomaton.dev/sdk/utils"
	"gomaton.dev/sdk/yolo"
	"testdemoSDK/demo/tk"
)

func Run() {
	tk.Sec("yolo —— 目标检测")

	// 默认部署会打底推 yolov8n;用户自定义模型可命名 model.param/model.bin
	param := files.Path("models/yolo/yolov8n.param")
	bin := files.Path("models/yolo/yolov8n.bin")
	if !files.Exists(param) || !files.Exists(bin) {
		param = files.Path("models/yolo/model.param")
		bin = files.Path("models/yolo/model.bin")
	}
	labels := files.Path("models/yolo/labels.txt")

	if !files.Exists(param) || !files.Exists(bin) {
		tk.N("未找到 yolo 模型——跳过(默认部署应打底提供 yolov8n)")
		tk.N("自定义:把 .param/.bin 放 resources/models/yolo/,yolo.NewWithError(param, bin, labels, 640, 0.25, 0.45)")
		return
	}

	// labelsPath 传空则用内置 COCO80;这里若有 labels.txt 就用它
	labelsArg := ""
	if files.Exists(labels) {
		labelsArg = labels
	}
	y, err := yolo.NewWithError(param, bin, labelsArg, 640, 0.25, 0.45)
	if err != nil {
		tk.N("yolo.New 失败: %v", err)
		return
	}
	defer y.Close()

	dets := y.Detect(0, 0, -1, -1, 0)
	tk.V("Detect 目标数", len(dets))
	for i, d := range dets {
		if i >= 5 {
			break
		}
		tk.N("  %s @(%d,%d) %dx%d score=%.2f", d.Label, d.X, d.Y, d.Width, d.Height, d.Score)
	}
	tk.V("New/Detect/Close", utils.Sprintf("模型可用,检出 %d 个", len(dets)))
}
