// Package commands 桥接层:把"命令名 → 能力调用"注册进 core。
// 每个文件一类能力;加命令只在这里加,不动 core / main。
package commands

import (
	"autogov1/agent/core"
	"autogov1/agent/motion"
)

func init() {
	core.Register("tap", func(ctx *core.Ctx, c core.Cmd) { motion.Tap(c.X, c.Y) })
	core.Register("swipe", func(ctx *core.Ctx, c core.Cmd) { go motion.Swipe(c.X, c.Y, c.X2, c.Y2, c.Dur) })
	core.Register("key", func(ctx *core.Ctx, c core.Cmd) { motion.Key(c.Key) })
	core.Register("text", func(ctx *core.Ctx, c core.Cmd) { motion.Text(c.Text) })
	core.Register("touch", func(ctx *core.Ctx, c core.Cmd) {
		switch c.Action {
		case 0:
			motion.TouchDown(c.X, c.Y)
		case 2:
			motion.TouchMove(c.X, c.Y)
		case 1:
			motion.TouchUp()
		}
	})
	// 长按:x/y 归一化,dur 毫秒(默认 600)
	core.Register("long_press", func(ctx *core.Ctx, c core.Cmd) { go motion.LongPress(c.X, c.Y, c.Dur) })
	// 双指缩放:x/y=中心,x2=起始半径,y2=结束半径(均归一化,半径按屏宽),dur 毫秒。y2>x2 放大,y2<x2 缩小
	core.Register("pinch", func(ctx *core.Ctx, c core.Cmd) { go motion.Pinch(c.X, c.Y, c.X2, c.Y2, c.Dur) })
}
