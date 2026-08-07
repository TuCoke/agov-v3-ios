package commands

import (
	"autogov1/agent/capture"
	"autogov1/agent/core"
	"autogov1/agent/transport"
)

func init() {
	core.Register("video_start", func(ctx *core.Ctx, c core.Cmd) {
		size := core.VideoSize(ctx.W, ctx.H, capture.VideoWidth)
		ctx.Video.Start(size, capture.VideoBitRate, func(chunk []byte) { _ = ctx.Conn.WriteBinary(transport.BinVideo, chunk) })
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
	// snap:立即推一张缩略图(网格用),供后台"批量截屏/刷新快照墙"按需触发。
	// 与 core 里的定时缩略图循环同走 BinThumbnail,服务端零改动即广播到网格。
	core.Register("snap", func(ctx *core.Ctx, c core.Cmd) {
		go func() {
			if jpg := capture.Thumbnail(240, 45); jpg != nil {
				_ = ctx.Conn.WriteBinary(transport.BinThumbnail, jpg)
			}
		}()
	})
}
