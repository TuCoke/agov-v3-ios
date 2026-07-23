package commands

import (
	"autogov1/agent/capture"
	"autogov1/agent/core"
	"autogov1/agent/transport"
)

func init() {
	core.Register("video_start", func(ctx *core.Ctx, c core.Cmd) {
		size := core.VideoSize(ctx.W, ctx.H, 720)
		ctx.Video.Start(size, 6000000, func(chunk []byte) { _ = ctx.Conn.WriteBinary(transport.BinVideo, chunk) })
	})
	core.Register("video_stop", func(ctx *core.Ctx, c core.Cmd) { ctx.Video.Stop() })
	core.Register("screenshot", func(ctx *core.Ctx, c core.Cmd) {
		go func() {
			var jpg []byte
			if c.X2 > 0 || c.Y2 > 0 { // 带了区域(归一化)→ 区域截图;否则全屏
				jpg = capture.ScreenshotRegion(c.X, c.Y, c.X2, c.Y2, 80)
			} else {
				jpg = capture.Screenshot(720, 75)
			}
			if jpg != nil {
				_ = ctx.Conn.WriteBinary(transport.BinScreenshot, jpg)
			}
		}()
	})
}
