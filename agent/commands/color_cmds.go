package commands

import (
	"fmt"
	"log"

	"autogov1/agent/capture"
	"autogov1/agent/core"
	"autogov1/agent/images"
	"autogov1/agent/motion"
)

func init() {
	core.Register("find_color", func(ctx *core.Ctx, c core.Cmd) { go findColor(ctx, c, false) })
	core.Register("find_multi_colors", func(ctx *core.Ctx, c core.Cmd) { go findColor(ctx, c, true) })
}

// findColor 截 RGB → 找色(单色/相对多点)→ 可选点击。区域用归一化 X,Y,X2,Y2(全 0=全屏),
// c.Color=AutoGo 颜色串,c.Sim 相似度,c.Dir 方向。multi=true 走相对多点找色。
func findColor(ctx *core.Ctx, c core.Cmd, multi bool) {
	send := func(ok bool, msg string, x, y float64) {
		_ = ctx.Conn.WriteJSON(map[string]any{"type": "findcolor_result", "deviceId": ctx.ID,
			"ok": ok, "msg": msg, "x": x, "y": y})
	}
	rgb, w, h, err := capture.ScreencapRGB()
	if err != nil {
		send(false, "截图失败: "+err.Error(), 0, 0)
		return
	}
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
		motion.Tap(nx, ny)
	}
	note := ""
	if c.Tap {
		note = " 已点击"
	}
	send(true, fmt.Sprintf("找到 @(%d,%d)%s", fx, fy, note), nx, ny)
	log.Printf("[color] find %q multi=%v -> (%d,%d) tap=%v", c.Color, multi, fx, fy, c.Tap)
}
