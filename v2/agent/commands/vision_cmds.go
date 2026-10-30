package commands

import (
	"autogov1/v2/device/android/layout"
	"encoding/base64"
	"fmt"
	"log"
	"sync"
	"time"

	"autogov1/v2/agent/core"
	"autogov1/v2/device/android/capture"
	"autogov1/v2/device/android/images"
	"autogov1/v2/device/android/input"
	"autogov1/v2/device/android/yolo"
)

// YOLO 模型文件(部署时随包推到这)。
// 路径遵循唯一布局规则:跟内核同目录(layout.Dir() = agent.bin 所在目录)。
var (
	yoloParam = layout.File("yolov8n.param")
	yoloBin   = layout.File("yolov8n.bin")
)

var (
	yoloMu  sync.Mutex
	yoloDet *yolo.Yolo // 懒加载:首次 yolo 命令时载模型
)

func init() {
	core.Register("findtap", func(ctx *core.Ctx, c core.Cmd) { core.Go(ctx, func() { findtap(ctx, c) }) })
	core.Register("yolo", func(ctx *core.Ctx, c core.Cmd) { core.Go(ctx, func() { yoloDetect(ctx, c) }) })
}

// findtap 端上找图 + 命中点击。结果回传 findtap_result(带请求 id,供高频下结果对应,改进#2)。
// 取帧走 capture.Grab(串行,改进#1);模板灰度走缓存(改进#3);区域走 c.X/Y/X2/Y2 归一化(改进#4)。
func findtap(ctx *core.Ctx, c core.Cmd) {
	res := func(ok bool, msg string, m images.Match) {
		if c.ID != "" { // MCP 查询往返:回 op_result(按 id 配对)
			opResult(ctx, c.ID, ok, msg, map[string]any{"found": m.Found, "cx": m.NX, "cy": m.NY, "score": m.Score})
			return
		}
		_ = ctx.Conn.WriteJSON(map[string]any{ // 控制台:广播 findtap_result
			"type": "findtap_result", "deviceId": ctx.ID,
			"ok": ok, "msg": msg, "x": m.NX, "y": m.NY, "score": m.Score,
		})
	}
	if !acquireFind() {
		res(false, "忙(上一次找图未完成,已跳过)", images.Match{})
		return
	}
	defer releaseFind()
	tplPNG, err := base64.StdEncoding.DecodeString(c.Tpl)
	if err != nil || len(tplPNG) == 0 {
		res(false, "模板无效", images.Match{})
		return
	}
	f, err := capture.Grab()
	if err != nil {
		res(false, "截图失败: "+err.Error(), images.Match{})
		return
	}
	gray, gw, gh := f.Gray(), f.W, f.H
	th := c.Thresh
	if th <= 0 {
		th = 0.7
	}
	// 区域(归一化→像素);全 0 = 全屏。区域限定更快、避免别处误命中。
	x1, y1 := int(c.X*float64(gw)), int(c.Y*float64(gh))
	x2, y2 := int(c.X2*float64(gw)), int(c.Y2*float64(gh))
	m, err := images.FindImageRegion(gray, gw, gh, x1, y1, x2, y2, tplPNG, th)
	if err != nil {
		res(false, "找图失败: "+err.Error(), images.Match{})
		return
	}
	// 未限定区域且没中 → 多尺度兜底(模板尺寸与屏上不一致时靠它)。
	if !m.Found && c.X2 <= 0 && c.Y2 <= 0 {
		if m2, e2 := images.FindImageScaled(gray, gw, gh, tplPNG, th); e2 == nil && m2.Score > m.Score {
			m = m2
		}
	}
	if !m.Found {
		res(false, fmt.Sprintf("未命中(置信 %.3f < %.2f)", m.Score, th), m)
		return
	}
	if c.Tap {
		motion.Tap(m.NX, m.NY)
	}
	res(true, fmt.Sprintf("命中 @(%.3f,%.3f) 置信 %.3f", m.NX, m.NY, m.Score), m)
	log.Printf("[findtap] 命中(%.3f,%.3f) 置信=%.3f tap=%v", m.NX, m.NY, m.Score, c.Tap)
}

// ensureYolo 懒加载 YOLO 模型(首次 yolo 命令时)。
func ensureYolo() (*yolo.Yolo, error) {
	yoloMu.Lock()
	defer yoloMu.Unlock()
	if yoloDet != nil {
		return yoloDet, nil
	}
	det, err := yolo.New(yoloParam, yoloBin, "", 640, 0.25, 0.45)
	if err != nil {
		return nil, err
	}
	yoloDet = det
	log.Printf("[yolo] 模型已加载")
	return det, nil
}

// yoloDetect 截图 → YOLO 检测 → 回传归一化框(控制台叠加显示)。
func yoloDetect(ctx *core.Ctx, c core.Cmd) {
	send := func(ok bool, msg string, boxes []map[string]any) {
		if c.ID != "" { // MCP 查询往返
			opResult(ctx, c.ID, ok, msg, boxes)
			return
		}
		_ = ctx.Conn.WriteJSON(map[string]any{ // 控制台广播
			"type": "yolo_result", "deviceId": ctx.ID, "ok": ok, "msg": msg, "boxes": boxes,
		})
	}
	if !acquireFind() { // 与找图找色/OCR 共用同一识别闸:同时只一个识别在跑,防并发撞崩
		send(false, "忙(已跳过)", nil)
		return
	}
	defer releaseFind()
	det, err := ensureYolo()
	if err != nil {
		send(false, "模型加载失败: "+err.Error(), nil)
		return
	}
	f, err := capture.Grab()
	if err != nil {
		send(false, "截图失败: "+err.Error(), nil)
		return
	}
	rgb, w, h := f.RGB, f.W, f.H
	t0 := time.Now()
	results := det.DetectRGB(rgb, w, h)
	dur := time.Since(t0).Milliseconds()
	boxes := make([]map[string]any, 0, len(results))
	for _, r := range results {
		boxes = append(boxes, map[string]any{
			"label": r.Label, "score": r.Score,
			// 归一化 0..1,便于控制台按视频尺寸叠框
			"x": float64(r.X) / float64(w), "y": float64(r.Y) / float64(h),
			"w": float64(r.Width) / float64(w), "h": float64(r.Height) / float64(h),
			"cx": float64(r.CenterX) / float64(w), "cy": float64(r.CenterY) / float64(h),
		})
	}
	send(true, fmt.Sprintf("检测到 %d 个目标(%dms)", len(results), dur), boxes)
	log.Printf("[yolo] %dx%d -> %d 个目标 %dms", w, h, len(results), dur)
}
