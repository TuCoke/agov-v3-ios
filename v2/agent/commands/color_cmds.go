package commands

import (
	"fmt"
	"log"

	"autogov1/v2/agent/core"
	"autogov1/v2/device/android/capture"
	"autogov1/v2/device/android/images"
	"autogov1/v2/device/android/input"
)

func init() {
	core.Register("find_color", func(ctx *core.Ctx, c core.Cmd) { core.Go(ctx, func() { findColor(ctx, c, false) }) })
	core.Register("find_multi_colors", func(ctx *core.Ctx, c core.Cmd) { core.Go(ctx, func() { findColor(ctx, c, true) }) })
	core.Register("cmp_color", func(ctx *core.Ctx, c core.Cmd) { core.Go(ctx, func() { cmpColor(ctx, c) }) })
	core.Register("pixel", func(ctx *core.Ctx, c core.Cmd) { core.Go(ctx, func() { pixelCmd(ctx, c) }) })
	core.Register("color_count", func(ctx *core.Ctx, c core.Cmd) { core.Go(ctx, func() { colorCount(ctx, c) }) })
}

// cmpColor 比对某点(归一化 X,Y)颜色是否匹配 c.Color(±sim)。查询式,回 {match}。
func cmpColor(ctx *core.Ctx, c core.Cmd) {
	if !acquireFind() {
		opResult(ctx, c.ID, false, "忙(已跳过)", nil)
		return
	}
	defer releaseFind()
	f, err := capture.Grab()
	if err != nil {
		opResult(ctx, c.ID, false, "截图失败: "+err.Error(), nil)
		return
	}
	x, y := int(c.X*float64(f.W)), int(c.Y*float64(f.H))
	sim := c.Sim
	if sim <= 0 {
		sim = 0.9
	}
	match := images.CmpColor(f.RGB, f.W, f.H, x, y, c.Color, sim)
	opResult(ctx, c.ID, true, fmt.Sprintf("(%d,%d) 比色 %q=%v", x, y, c.Color, match), map[string]any{"match": match})
}

// pixelCmd 取某点(归一化 X,Y)颜色 "RRGGBB"。查询式,回 {color,x,y}。
func pixelCmd(ctx *core.Ctx, c core.Cmd) {
	if !acquireFind() {
		opResult(ctx, c.ID, false, "忙(已跳过)", nil)
		return
	}
	defer releaseFind()
	f, err := capture.Grab()
	if err != nil {
		opResult(ctx, c.ID, false, "截图失败: "+err.Error(), nil)
		return
	}
	x, y := int(c.X*float64(f.W)), int(c.Y*float64(f.H))
	col := images.Pixel(f.RGB, f.W, f.H, x, y)
	opResult(ctx, c.ID, true, fmt.Sprintf("(%d,%d)=%s", x, y, col), map[string]any{"color": col, "x": x, "y": y})
}

// colorCount 区域(归一化 X,Y,X2,Y2)内命中 c.Color 的像素数。查询式,回 {count}。
func colorCount(ctx *core.Ctx, c core.Cmd) {
	if !acquireFind() {
		opResult(ctx, c.ID, false, "忙(已跳过)", nil)
		return
	}
	defer releaseFind()
	f, err := capture.Grab()
	if err != nil {
		opResult(ctx, c.ID, false, "截图失败: "+err.Error(), nil)
		return
	}
	x1, y1 := int(c.X*float64(f.W)), int(c.Y*float64(f.H))
	x2, y2 := int(c.X2*float64(f.W)), int(c.Y2*float64(f.H))
	sim := c.Sim
	if sim <= 0 {
		sim = 0.9
	}
	n := images.GetColorCountInRegion(f.RGB, f.W, f.H, x1, y1, x2, y2, c.Color, sim)
	opResult(ctx, c.ID, true, fmt.Sprintf("区域命中 %d 像素", n), map[string]any{"count": n})
}

// findColor 截 RGB → 找色(单色/相对多点)→ 可选点击。区域用归一化 X,Y,X2,Y2(全 0=全屏),
// c.Color=AutoGo 颜色串,c.Sim 相似度,c.Dir 方向。multi=true 走相对多点找色。
func findColor(ctx *core.Ctx, c core.Cmd, multi bool) {
	send := func(ok bool, msg string, x, y float64) {
		if c.ID != "" { // MCP 查询往返
			opResult(ctx, c.ID, ok, msg, map[string]any{"found": ok, "cx": x, "cy": y})
			return
		}
		_ = ctx.Conn.WriteJSON(map[string]any{"type": "findcolor_result", "deviceId": ctx.ID,
			"ok": ok, "msg": msg, "x": x, "y": y})
	}
	if !acquireFind() {
		send(false, "忙(上一次找色未完成,已跳过)", 0, 0)
		return
	}
	defer releaseFind()
	f, err := capture.Grab()
	if err != nil {
		send(false, "截图失败: "+err.Error(), 0, 0)
		return
	}
	rgb, w, h := f.RGB, f.W, f.H
	x1, y1 := int(c.X*float64(w)), int(c.Y*float64(h))
	x2, y2 := int(c.X2*float64(w)), int(c.Y2*float64(h)) // 0 → 视为到边界
	sim := c.Sim
	if sim <= 0 {
		sim = 0.9
	}
	var fx, fy int
	if multi {
		fx, fy = images.FindMultiColors(rgb, w, h, x1, y1, x2, y2, c.Color, sim, float64(c.Dir))
	} else {
		fx, fy = images.FindColor(rgb, w, h, x1, y1, x2, y2, c.Color, sim, float64(c.Dir))
	}
	if fx < 0 {
		send(false, fmt.Sprintf("未找到颜色 %q(sim=%.2f dir=%d)", c.Color, sim, c.Dir), 0, 0)
		return
	}
	nx, ny := float64(fx)/float64(w), float64(fy)/float64(h)
	if c.Tap {
		if inputFailure(ctx, c, motion.TapChecked(nx, ny)) {
			return
		}
	}
	note := ""
	if c.Tap {
		note = " 已点击"
	}
	send(true, fmt.Sprintf("找到 @(%d,%d)%s", fx, fy, note), nx, ny)
	log.Printf("[color] find %q multi=%v -> (%d,%d) tap=%v", c.Color, multi, fx, fy, c.Tap)
}
