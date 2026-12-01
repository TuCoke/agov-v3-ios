// Package testapp 测试 app 包(应用控制)。
// 破坏性操作(Install/Uninstall/Clear/Enable/Disable)跳过,只做安全的启动/查询/打开。
package testapp

import (
	"gomaton.dev/sdk/app"
	"gomaton.dev/sdk/utils"
	"testdemoSDK/demo/tk"
)

func Run() {
	tk.Sec("app —— 应用控制")

	const pkg = "com.android.settings"

	tk.A("Launch(settings)", app.Launch(pkg, 0))
	utils.Sleep(1500)

	tk.V("CurrentPackage", app.CurrentPackage())
	tk.V("CurrentActivity", app.CurrentActivity())
	tk.V("Installed(settings)", app.Installed(pkg))
	tk.V("Version(settings)", app.Version(pkg))
	tk.V("Name(settings)", app.Name(pkg))
	tk.V("GetBrowserPackage", app.GetBrowserPackage())

	third := app.List(false, "")
	tk.V("List(第三方) count", len(third))
	sys := app.List(true, "android")
	tk.V("List(含系统, 过滤android) count", len(sys))

	// 打开系统设置页(安全)
	tk.A("OpenSetting(settings)", app.OpenSettingWithError(pkg) == nil)
	utils.Sleep(800)

	// 用 Intent 启动设置(StartActivity 走 IntentOptions)
	tk.A("StartActivity(settings)", app.StartActivityWithError(app.IntentOptions{
		Action:      "android.settings.SETTINGS",
		PackageName: pkg,
	}) == nil)
	utils.Sleep(800)

	tk.N("Install/Uninstall/Clear/Enable/Disable/ForceStop/OpenUrl 跳过(破坏性或会跳出应用)")
}
