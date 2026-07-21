package commands

import (
	"encoding/base64"
	"fmt"
	"log"
	"sync"
	"time"

	"autogov1/agent/capture"
	"autogov1/agent/core"
	"autogov1/agent/images"
	"autogov1/agent/motion"
	"autogov1/agent/yolo"
)

// YOLO 模型文件(部署时随包推到这)。
const (
	yoloParam = "/data/local/tmp/yolov8n.param"
	yoloBin   = "/data/local/tmp/yolov8n.bin"
)

var (
	yoloMu  sync.Mutex
	yoloDet *yolo.Yolo // 懒加载:首次 yolo 命令时载模型
)

func init() {
	core.Register("findtap", func(ctx *core.Ctx, c core.Cmd) { go findtap(ctx, c) })
	core.Register("yolo", func(ctx *core.Ctx, c core.Cmd) { go yoloDetect(ctx, c) })
}

// findtap 端上找图 + 命中点击。结果回传 findtap_result。
func findtap(ctx *core.Ctx, c core.Cmd) {
	res := func(ok bool, msg string, m images.Match) {
		_ = ctx.Conn.WriteJSON(map[string]any{
			"type": "findtap_result", "deviceId": ctx.ID,
			"ok": ok, "msg": msg, "x": m.NX, "y": m.NY, "score": m.Score,
		})
	}
	tplPNG, err := base64.StdEncoding.DecodeString(c.Tpl)
	if err != nil || len(tplPNG) == 0 {
		res(false, "模板无效", images.Match{})
		return
	}
	gray, gw, gh, err := capture.ScreencapGray()
	if err != nil {
		res(false, "截图失败: "+err.Error(), images.Match{})
		return
	}
	th := c.Thresh
	if th <= 0 {
		th = 0.7
	}
	// 先单尺度(快);不中再多尺度(模板尺寸与屏上不一致时靠它)。
	m, err := images.FindImage(gray, gw, gh, tplPNG, th)
	if err != nil {
		res(false, "找图失败: "+err.Error(), images.Match{})
		return
	}
	if !m.Found {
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
		_ = ctx.Conn.WriteJSON(map[string]any{
			"type": "yolo_result", "deviceId": ctx.ID, "ok": ok, "msg": msg, "boxes": boxes,
		})
	}
	det, err := ensureYolo()
	if err != nil {
		send(false, "模型加载失败: "+err.Error(), nil)
		return
	}
	rgb, w, h, err := capture.ScreencapRGB()
	if err != nil {
		send(false, "截图失败: "+err.Error(), nil)
		return
	}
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
