package commands

import (
	"log"
	"time"

	"autogov1/agent/app"
	"autogov1/agent/core"
)

func init() {
	core.Register("open_app", func(ctx *core.Ctx, c core.Cmd) { go openApp(ctx, c) })
	core.Register("start_activity", func(ctx *core.Ctx, c core.Cmd) { go startActivity(ctx, c) })
}

// startActivity 按 Intent 打开指定 Activity/深链(am start),结果回 op_result。
func startActivity(ctx *core.Ctx, c core.Cmd) {
	send := func(ok bool, msg string) {
		_ = ctx.Conn.WriteJSON(map[string]any{"type": "op_result", "deviceId": ctx.ID, "ok": ok, "msg": msg})
	}
	in := c.Intent
	if in == nil {
		send(false, "start_activity 缺少 intent")
		return
	}
	out, err := app.StartActivity(app.IntentOptions{
		Action: in.Action, Data: in.Data, Type: in.Mime,
		PackageName: in.Pkg, ClassName: in.Class,
		Categories: in.Categories, Extras: in.Extras, Flags: in.Flags,
	})
	if err != nil {
		send(false, "打开失败: "+err.Error())
		return
	}
	desc := in.Action
	if in.Data != "" {
		desc += " " + in.Data
	}
	if in.Pkg != "" {
		desc += " @" + in.Pkg
	}
	send(true, "已打开 "+desc)
	log.Printf("[start_activity] %s -> %s", desc, out)
}

// openApp 按包名直接拉起 App(免视觉),校验前台后回传 op_result。
func openApp(ctx *core.Ctx, c core.Cmd) {
	send := func(ok bool, msg string) {
		_ = ctx.Conn.WriteJSON(map[string]any{"type": "op_result", "deviceId": ctx.ID, "ok": ok, "msg": msg})
	}
	if _, err := app.Open(c.Pkg); err != nil {
		send(false, "打开 "+c.Pkg+" 失败: "+err.Error())
		return
	}
	time.Sleep(1200 * time.Millisecond) // 等 App 起来再看前台
	fg := app.Foreground()
	if fg == c.Pkg {
		send(true, "已打开 "+c.Pkg)
	} else {
		send(true, "已拉起 "+c.Pkg+"(当前前台 "+fg+")")
	}
	log.Printf("[open_app] %s -> 前台 %s", c.Pkg, fg)
}
