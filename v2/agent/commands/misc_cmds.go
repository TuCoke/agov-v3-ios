package commands

import (
	"autogov1/v2/agent/core"
	"autogov1/v2/device/android/app"
	"autogov1/v2/device/android/info"
)

func init() {
	core.Register("get_clipboard", func(ctx *core.Ctx, c core.Cmd) { core.Go(ctx, func() { getClipboard(ctx, c) }) })
	core.Register("set_clipboard", func(ctx *core.Ctx, c core.Cmd) { core.Go(ctx, func() { setClipboard(ctx, c) }) })
	core.Register("ignore_batt_opt", func(ctx *core.Ctx, c core.Cmd) { core.Go(ctx, func() { ignoreBattOpt(ctx, c) }) })
	core.Register("view_file", func(ctx *core.Ctx, c core.Cmd) { core.Go(ctx, func() { viewFile(ctx, c) }) })
}

// getClipboard 读系统剪贴板(对标 AutoGo ime.GetClipText)。查询类,回 data.text。
func getClipboard(ctx *core.Ctx, c core.Cmd) {
	text, ok := device.GetClip()
	if !ok {
		opResult(ctx, c.ID, false, "读剪贴板失败(桥不可用或系统拒绝)", nil)
		return
	}
	opResult(ctx, c.ID, true, "剪贴板已读取", map[string]any{"text": text})
}

// setClipboard 写系统剪贴板(对标 AutoGo ime.SetClipText)。Text=要写入的文本。
func setClipboard(ctx *core.Ctx, c core.Cmd) {
	if device.SetClip(c.Text) {
		opResult(ctx, c.ID, true, "剪贴板已设置", nil)
		return
	}
	opResult(ctx, c.ID, false, "设置剪贴板失败(桥不可用或系统拒绝)", nil)
}

// ignoreBattOpt 加入电池优化白名单(对标 AutoGo app.IgnoreBattOpt)。Pkg=包名。
func ignoreBattOpt(ctx *core.Ctx, c core.Cmd) {
	out, err := app.IgnoreBattOpt(c.Pkg)
	if err != nil {
		opResult(ctx, c.ID, false, "加白名单失败: "+out, nil)
		return
	}
	opResult(ctx, c.ID, true, "已加入电池优化白名单: "+c.Pkg, map[string]any{"out": out})
}

// viewFile 用默认应用打开文件(对标 AutoGo app.ViewFile)。Path=文件路径,Text=MIME(可空)。
func viewFile(ctx *core.Ctx, c core.Cmd) {
	out, err := app.ViewFile(c.Path, c.Text)
	if err != nil {
		opResult(ctx, c.ID, false, "打开文件失败: "+out, nil)
		return
	}
	opResult(ctx, c.ID, true, "已打开文件: "+c.Path, nil)
}
