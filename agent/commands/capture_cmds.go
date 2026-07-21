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
			if jpg := capture.Screenshot(720, 75); jpg != nil {
				_ = ctx.Conn.WriteBinary(transport.BinScreenshot, jpg)
			}
		}()
	})
}
