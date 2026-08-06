package commands

import (
	"fmt"
	"log"
	"time"

	"autogov1/agent/app"
	"autogov1/agent/core"
)

func init() {
	core.Register("open_app", func(ctx *core.Ctx, c core.Cmd) { go openApp(ctx, c) })
	core.Register("start_activity", func(ctx *core.Ctx, c core.Cmd) { go startActivity(ctx, c) })

	// 应用管理批量命令(对标 AutoGo app 包;pm/am,agent 为 shell uid 可直接执行,免 root)
	core.Register("app_list", func(ctx *core.Ctx, c core.Cmd) { go appList(ctx, c) })
	core.Register("app_info", func(ctx *core.Ctx, c core.Cmd) { go appInfo(ctx, c) })
	core.Register("current_app", func(ctx *core.Ctx, c core.Cmd) { go currentApp(ctx, c) })
	core.Register("app_uninstall", func(ctx *core.Ctx, c core.Cmd) { go appAction(ctx, c, "卸载", app.Uninstall) })
	core.Register("app_clear", func(ctx *core.Ctx, c core.Cmd) { go appAction(ctx, c, "清数据", app.Clear) })
	core.Register("app_stop", func(ctx *core.Ctx, c core.Cmd) { go appAction(ctx, c, "强停", app.ForceStop) })
	core.Register("app_enable", func(ctx *core.Ctx, c core.Cmd) { go appAction(ctx, c, "启用", app.Enable) })
	core.Register("app_disable", func(ctx *core.Ctx, c core.Cmd) { go appAction(ctx, c, "禁用", app.Disable) })
	core.Register("app_setting", func(ctx *core.Ctx, c core.Cmd) { go appAction(ctx, c, "打开详情页", app.OpenSetting) })
	core.Register("app_install", func(ctx *core.Ctx, c core.Cmd) { go appInstall(ctx, c) })
	core.Register("send_broadcast", func(ctx *core.Ctx, c core.Cmd) { go amIntent(ctx, c, "广播", app.SendBroadcast) })
	core.Register("start_service", func(ctx *core.Ctx, c core.Cmd) { go amIntent(ctx, c, "起服务", app.StartService) })
}

// amIntent 按 Intent 发广播 / 起服务(共用),结果回 op_result。
func amIntent(ctx *core.Ctx, c core.Cmd, verb string, fn func(app.IntentOptions) (string, error)) {
	in := c.Intent
	if in == nil {
		opResult(ctx, c.ID, false, verb+"缺少 intent", nil)
		return
	}
	out, err := fn(app.IntentOptions{
		Action: in.Action, Data: in.Data, Type: in.Mime,
		PackageName: in.Pkg, ClassName: in.Class,
		Categories: in.Categories, Extras: in.Extras, Flags: in.Flags,
	})
	if err != nil {
		opResult(ctx, c.ID, false, verb+"失败: "+err.Error(), nil)
		return
	}
	opResult(ctx, c.ID, true, "已"+verb+"("+out+")", nil)
	log.Printf("[%s] %s -> %s", verb, in.Action, out)
}

// appList 列出已安装应用(app_list;sys=含系统应用,val=包名子串过滤)。查询类,回 data。
func appList(ctx *core.Ctx, c core.Cmd) {
	apps := app.List(c.Sys, c.Val)
	opResult(ctx, c.ID, true, fmt.Sprintf("共 %d 个应用", len(apps)), apps)
}

// currentApp 取当前前台应用包名(current_app)。查询类,包名直接放 msg 回传。
//
// 为什么要【实时】查而不是读心跳:心跳 5s 才上报一次,而编排拉起 App 后约 1.5s 就要判断
// 是否生效,那时心跳还停在上一个 App —— 会误判。对标 AutoGLM 每步 get_current_app。
func currentApp(ctx *core.Ctx, c core.Cmd) {
	pkg := app.Foreground()
	if pkg == "" {
		opResult(ctx, c.ID, false, "取前台应用失败", nil)
		return
	}
	opResult(ctx, c.ID, true, pkg, nil)
}

// appInfo 取单个应用版本/安装信息(app_info;pkg=包名)。查询类,回 data。
func appInfo(ctx *core.Ctx, c core.Cmd) {
	if c.Pkg == "" {
		opResult(ctx, c.ID, false, "app_info 缺少 pkg", nil)
		return
	}
	opResult(ctx, c.ID, true, c.Pkg, app.Info(c.Pkg))
}

// appAction 执行一类按包名的应用动作(卸载/清数据/强停/启停/详情页),统一回 op_result。
func appAction(ctx *core.Ctx, c core.Cmd, verb string, fn func(string) (string, error)) {
	if c.Pkg == "" {
		opResult(ctx, c.ID, false, verb+"失败:缺少 pkg", nil)
		return
	}
	out, err := fn(c.Pkg)
	if err != nil {
		opResult(ctx, c.ID, false, verb+" "+c.Pkg+" 失败: "+err.Error(), nil)
		return
	}
	msg := "已" + verb + " " + c.Pkg
	if out != "" {
		msg += "(" + out + ")"
	}
	opResult(ctx, c.ID, true, msg, nil)
	log.Printf("[%s] %s -> %s", verb, c.Pkg, out)
}

// appInstall 安装 APK(app_install;path=设备上的 APK 路径)。
func appInstall(ctx *core.Ctx, c core.Cmd) {
	if c.Path == "" {
		opResult(ctx, c.ID, false, "app_install 缺少 path", nil)
		return
	}
	out, err := app.Install(c.Path)
	if err != nil {
		opResult(ctx, c.ID, false, "安装失败: "+err.Error(), nil)
		return
	}
	opResult(ctx, c.ID, true, "已安装 "+c.Path+"("+out+")", nil)
	log.Printf("[app_install] %s -> %s", c.Path, out)
}

// startActivity 按 Intent 打开指定 Activity/深链(am start),结果回 op_result。
func startActivity(ctx *core.Ctx, c core.Cmd) {
	send := func(ok bool, msg string) { opResult(ctx, c.ID, ok, msg, nil) } // 同 openApp:必须回填 id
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
	// 必须走 opResult 回填 c.ID —— 服务端按 id 配对这次请求的回执,不带 id 的 op_result
	// 会被当成无主广播,调用方一直等到超时。
	send := func(ok bool, msg string) { opResult(ctx, c.ID, ok, msg, nil) }
	if _, err := app.Open(c.Pkg); err != nil {
		send(false, "打开 "+c.Pkg+" 失败: "+err.Error())
		return
	}
	time.Sleep(1200 * time.Millisecond) // 等 App 起来再看前台
	fg := app.Foreground()
	if fg == c.Pkg {
		send(true, "已打开 "+c.Pkg)
	} else {
		// 前台没变成目标包 = 这次拉起就是失败的。报成功会让上层(和模型)以为已经进去了。
		send(false, "拉起 "+c.Pkg+" 后前台仍是 "+fg+"(可能未安装/闪退/被拦截)")
	}
	log.Printf("[open_app] %s -> 前台 %s", c.Pkg, fg)
}
