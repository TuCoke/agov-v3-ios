package commands

import (
	"fmt"

	"autogov1/agent/capture"
	"autogov1/agent/core"
	"autogov1/agent/device"
	"autogov1/agent/transport"
)

func init() {
	core.Register("video_start", func(ctx *core.Ctx, c core.Cmd) {
		// 实时读屏幕尺寸,不用 ctx.W/H —— 那是 agent【启动那一刻】的快照,永不更新。
		//
		// 屏幕转了它不会跟着转:竖屏启动(1440×3200)后打开强制横屏的 App,
		// 实际画面是 3200×1440,却仍按 `--size 720x1600` 的竖框去编码。
		// screenrecord 遇到比例不符会把画面等比塞进去再补黑边 ——
		// 表现就是"打开某些 App 画面变横/被压成一条 + 大片黑边"。
		//
		// screenrecord 的 --size 是启动参数、中途改不了,所以投屏【进行中】转屏
		// 仍然会错;要治那个得在旋转时重开一次流(画面会断 1~2 秒)。
		// 这里先保证"开始投屏时朝向一定是对的",覆盖绝大多数情况。
		w, h := ctx.W, ctx.H
		if lw, lh := device.CurrentSize(); lw > 0 && lh > 0 {
			w, h = lw, lh
		}
		// 命令里带了就用带的,没带用 agent 启动时的默认值。
		// 【服务端每次下发都带上当前配置】—— 包括重连补发那一次,否则设备重连一次
		// 码率就悄悄回默认,而没人会把"手机重连过"和"画面变清晰了"联系起来。
		// vw=0 是【正常值】,表示"按这块屏自己算"(NewScreenSpec 限长边)。
		// 服务端现在一律不带宽度,所以绝大多数流走的都是这条自动路径。
		vw, br := capture.VideoWidth, capture.VideoBitRate
		if c.VWidth > 0 {
			vw = c.VWidth
		}
		if c.Bitrate > 0 {
			br = c.Bitrate
		}
		// 帧率:服务端带了就用它(默认值钉在服务端,理由同码率 —— 设备上 agent 版本参差,
		// 让每台自己定就会出现"界面写着 20fps、某台在跑 30fps")。
		// 【它是全局变量而不是 spec 字段】:桥建流时读一次,和码率/尺寸不同,
		// 中途改不了,所以没必要一路传下去。
		if c.VFps > 0 {
			capture.VideoFPS = c.VFps
		}
		// 【两组尺寸一起传下去】:spec 里同时带"设备真实尺寸"和"编码尺寸"。
		// 只传一个字符串的老写法,让下游分不清"抓哪块屏"和"编成多大" —— 真出过 bug
		// (投影源矩形用了编码尺寸 → 只抓到屏幕左上角一块)。
		spec := capture.NewScreenSpec(w, h, vw)
		ctx.Video.Start(spec, br, func(chunk []byte) { _ = ctx.Conn.WriteBinary(transport.BinVideo, chunk) })
	})
	core.Register("video_stop", func(ctx *core.Ctx, c core.Cmd) { ctx.Video.Stop() })

	// video_cfg 运行中改码率 —— 不重启编码器、不断流。
	//
	// 只有桥编码器支持;回退到 screenrecord 的机器会返回失败(它的 --bit-rate 是启动参数),
	// 上层据此告诉用户"这台改不了",而不是假装成功然后什么都没变。
	core.Register("video_cfg", func(ctx *core.Ctx, c core.Cmd) {
		if c.Bitrate <= 0 {
			opResult(ctx, c.ID, false, "缺 bitrate", nil)
			return
		}
		if ctx.Video.SetBitrate(c.Bitrate) {
			opResult(ctx, c.ID, true, fmt.Sprintf("码率已改为 %d bps", c.Bitrate), nil)
			return
		}
		opResult(ctx, c.ID, false, "当前视频源不支持在线改码率(screenrecord 的码率是启动参数)", nil)
	})

	// video_key 催一个关键帧。服务端在【新观众加入】时下发。
	//
	// 这一条解掉两个老毛病:①新观众要等下一个关键帧才有画面 ②静止画面 IDR 被扣留导致黑屏
	// (见 docs/memory/video-static-idr-hold.md,服务端的 GOP 缓存本来是为了兜这个)。
	core.Register("video_key", func(ctx *core.Ctx, c core.Cmd) {
		ok := ctx.Video.RequestKeyFrame()
		opResult(ctx, c.ID, ok, map[bool]string{true: "已请求关键帧", false: "当前视频源不支持按需关键帧"}[ok], nil)
	})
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
