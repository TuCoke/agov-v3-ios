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
	m, err := matchOnce(gray, gw, gh, tplPNG, [4]float64{c.X, c.Y, c.X2, c.Y2}, th)
	if err != nil {
		res(false, "找图失败: "+err.Error(), images.Match{})
		return
	}
	if !m.Found {
		// 【未命中是正常结果，不是执行失败】找图天然会有"这屏没有"的情况。
		// 以前这里回 ok=false，服务端把整条操作记成失败，MCP 只能回一句
		// "设备命令未执行，可能被隔离或连接不可用" —— 语义完全错了，
		// 调用方分不清"没找到"和"设备挂了"。
		res(true, fmt.Sprintf("未命中(置信 %.3f < %.2f)", m.Score, th), m)
		return
	}
	if c.Tap {
		if inputFailure(ctx, c, motion.TapChecked(m.NX, m.NY)) {
			return
		}
	}
	res(true, fmt.Sprintf("命中 @(%.3f,%.3f) 置信 %.3f", m.NX, m.NY, m.Score), m)
	log.Printf("[findtap] 命中(%.3f,%.3f) 置信=%.3f tap=%v", m.NX, m.NY, m.Score, c.Tap)
}

// matchOnce 在一帧灰度里找一个模板，返回全帧归一化坐标。
//
// region 是归一化 0..1 的 {x1,y1,x2,y2}，全 0（或 x2/y2<=0）表示全屏。
//
// 【为什么抽成公共函数】这段"区域定尺度 → 没中再（区域/全屏）多尺度 → 坐标换算回全帧"
// 踩过两次坑：未命中被当成执行失败、以及"指定区域后永远找不到"。findtap 和 watch
// 都要用它，复制一份到 watch 里迟早改一处漏一处。
func matchOnce(gray []byte, w, h int, tplPNG []byte, region [4]float64, th float64) (images.Match, error) {
	return matchOnceOpt(gray, w, h, tplPNG, region, th, true)
}

// matchOnceOpt 同 matchOnce，但可以关掉多尺度兜底。
//
// 【为什么需要开关】盯图循环里 99% 的轮次都是"没命中"，而多尺度每轮对每张模板都要
// 重算一遍缩放 —— 实测四张模板一轮要 1.3 秒，全是白花的。循环里改成"单尺度每轮跑、
// 多尺度每 N 轮跑一次"，等待期间每轮只要 0.4 秒左右，而漏检最多多等 N 轮。
func matchOnceOpt(gray []byte, w, h int, tplPNG []byte, region [4]float64, th float64, allowMultiScale bool) (images.Match, error) {
	x1, y1 := int(region[0]*float64(w)), int(region[1]*float64(h))
	x2, y2 := int(region[2]*float64(w)), int(region[3]*float64(h))
	// 【全部 OpenCV 调用都在这一个视觉线程里】OpenCV 的 TBB arena 只允许创建它的
	// 那个线程去 terminate；Go 的 goroutine 每轮可能换系统线程，换一次就崩一次
	// （见 vision_thread.go 的说明和真机 tombstone）。
	var m images.Match
	var err error
	onVisionThread(func() {
		m, err = images.FindImageRegion(gray, w, h, x1, y1, x2, y2, tplPNG, th)
		if err != nil || m.Found || !allowMultiScale {
			return
		}
		// 没中时的多尺度兜底。
		//
		// 【为什么区域内也要兜底】模板和屏上的图标尺寸经常对不上(不同机型/不同活动样式，
		// 实测同一张福袋图:定尺度 0.52，多尺度 0.75)。以前的兜底只在"没指定区域"时生效，
		// 于是"为了快而指定区域"反而永远找不到 —— 快和准变成二选一。
		if region[2] <= 0 && region[3] <= 0 {
			if m2, e2 := images.FindImageScaled(gray, w, h, tplPNG, th); e2 == nil && m2.Score > m.Score {
				m = m2
			}
			return
		}
		crop, cw, ch := images.CropGray(gray, w, h, x1, y1, x2, y2)
		if cw <= 0 || ch <= 0 {
			return
		}
		if m2, e2 := images.FindImageScaled(crop, cw, ch, tplPNG, th); e2 == nil && m2.Score > m.Score {
			// 裁剪图内的坐标要换算回全帧，否则点击会落在左上角
			m2.X += x1
			m2.Y += y1
			m2.NX = float64(m2.X) / float64(w)
			m2.NY = float64(m2.Y) / float64(h)
			m = m2
		}
	})
	return m, err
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
