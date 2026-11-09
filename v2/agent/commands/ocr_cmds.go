package commands

import (
	"autogov1/v2/device/android/layout"
	"fmt"
	"log"
	"strings"

	"autogov1/v2/agent/core"
	"autogov1/v2/device/android/capture"
	"autogov1/v2/device/android/input"
	"autogov1/v2/device/android/ocr"
)

// OCR 模型(部署时随包推到设备)。PP-OCRv5 mobile:det=DBNet,rec=CRNN。
//
// 路径遵循【唯一布局规则】:与内核同目录(layout.Dir() = 正在运行的 agent.bin 所在目录)。
// 以前写死 /data/local/tmp/autogov2 —— 那只在有 root 的部署里存在;APK 壳把内核铺在
// 别处时就是"模型找不到",而且 root 开关一变路径含义就变。现在不再分支。
var (
	ocrDetParam = layout.File("ocr_det.param")
	ocrDetBin   = layout.File("ocr_det.bin")
	ocrRecParam = layout.File("ocr_rec.param")
	ocrRecBin   = layout.File("ocr_rec.bin")
)

func init() {
	core.Register("ocr", func(ctx *core.Ctx, c core.Cmd) { core.Go(ctx, func() { ocrCmd(ctx, c) }) })
	core.Register("find_text", func(ctx *core.Ctx, c core.Cmd) { core.Go(ctx, func() { findText(ctx, c) }) })
}

func ensureOCR() error {
	if ppocr.Loaded() {
		return nil
	}
	return ppocr.Load(ocrDetParam, ocrDetBin, ocrRecParam, ocrRecBin, 640)
}

// ocrCmd 整屏 OCR,以 ocr_result + 归一化 boxes 回传(label=文字,score=置信度),
// 供控制台复用 YOLO 的 drawYolo 实时叠框。走 capture.Grab(pull)+ 节流。
func ocrCmd(ctx *core.Ctx, c core.Cmd) {
	send := func(ok bool, msg string, boxes []map[string]any) {
		if c.ID != "" { // MCP 查询往返:回 op_result(boxes 作为结构化 data)
			opResult(ctx, c.ID, ok, msg, boxes)
			return
		}
		_ = ctx.Conn.WriteJSON(map[string]any{"type": "ocr_result", "deviceId": ctx.ID, "ok": ok, "msg": msg, "boxes": boxes})
	}
	if !acquireFind() {
		send(false, "忙(已跳过)", nil)
		return
	}
	defer releaseFind()
	if err := ensureOCR(); err != nil {
		send(false, "OCR 模型加载失败: "+err.Error(), nil)
		return
	}
	f, err := capture.Grab()
	if err != nil {
		send(false, "截图失败: "+err.Error(), nil)
		return
	}
	// 走视觉线程：OpenCV 的 TBB arena 只能由创建它的线程 terminate（见 vision_thread.go）
	var res []ppocr.Result
	onVisionThread(func() {
		var e error
		res, e = ppocr.Detect(f.RGB, f.W, f.H)
		if e != nil {
			err = e
		}
	})
	if err != nil {
		send(false, "OCR 失败: "+err.Error(), nil)
		return
	}
	boxes := make([]map[string]any, 0, len(res))
	fw, fh := float64(f.W), float64(f.H)
	for _, r := range res {
		boxes = append(boxes, map[string]any{
			"label": r.Text, "score": r.Score,
			"x": float64(r.X) / fw, "y": float64(r.Y) / fh,
			"w": float64(r.W) / fw, "h": float64(r.H) / fh,
			"cx": r.CX, "cy": r.CY,
		})
	}
	send(true, fmt.Sprintf("识别到 %d 段文字", len(res)), boxes)
	log.Printf("[ocr] %d 段文字 -> ocr_result", len(res))
}

// findText 找目标文字(c.Val 优先,回退 c.Text;先精确后包含),回中心坐标供点击(跨版本定位)。
// data={found, cx, cy, text}。c.Tap=命中即点。
func findText(ctx *core.Ctx, c core.Cmd) {
	if !acquireFind() {
		opResult(ctx, c.ID, false, "忙(已跳过)", nil)
		return
	}
	defer releaseFind()
	target := c.Val
	if target == "" {
		target = c.Text
	}
	if target == "" {
		opResult(ctx, c.ID, false, "缺少目标文字(val/text)", nil)
		return
	}
	if err := ensureOCR(); err != nil {
		opResult(ctx, c.ID, false, "OCR 模型加载失败: "+err.Error(), nil)
		return
	}
	f, err := capture.Grab()
	if err != nil {
		opResult(ctx, c.ID, false, "截图失败: "+err.Error(), nil)
		return
	}
	// 走视觉线程：OpenCV 的 TBB arena 只能由创建它的线程 terminate（见 vision_thread.go）
	var res []ppocr.Result
	onVisionThread(func() {
		var e error
		res, e = ppocr.Detect(f.RGB, f.W, f.H)
		if e != nil {
			err = e
		}
	})
	if err != nil {
		opResult(ctx, c.ID, false, "OCR 失败: "+err.Error(), nil)
		return
	}
	var best *ppocr.Result
	for i := range res { // 先精确等于
		if res[i].Text == target {
			best = &res[i]
			break
		}
	}
	if best == nil { // 再包含匹配
		for i := range res {
			if strings.Contains(res[i].Text, target) {
				best = &res[i]
				break
			}
		}
	}
	if best == nil {
		opResult(ctx, c.ID, false, fmt.Sprintf("未找到文字 %q", target), map[string]any{"found": false})
		return
	}
	if c.Tap {
		if inputFailure(ctx, c, motion.TapChecked(best.CX, best.CY)) {
			return
		}
	}
	opResult(ctx, c.ID, true, fmt.Sprintf("找到 %q @(%.3f,%.3f)", best.Text, best.CX, best.CY),
		map[string]any{"found": true, "cx": best.CX, "cy": best.CY, "text": best.Text})
	log.Printf("[find_text] %q -> (%.3f,%.3f) tap=%v", target, best.CX, best.CY, c.Tap)
}
