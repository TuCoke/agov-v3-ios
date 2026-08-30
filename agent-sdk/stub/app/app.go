// Package app 应用控制(胶水:monkey/am/pm/cmd/dumpsys)。
package app

// Launch 按包名启动应用(桌面入口)。
func Launch(pkg string) bool { var r0 bool; return r0 }

// CurrentPackage 当前前台应用包名。
func CurrentPackage() string { var r0 string; return r0 }

// CurrentActivity 当前前台 "pkg/Activity"。
func CurrentActivity() string { var r0 string; return r0 }

// Installed 是否已安装。
func Installed(pkg string) bool { var r0 bool; return r0 }

// Name 应用显示名(需 aapt,常取不到时返回包名)。
func Name(pkg string) string { var r0 string; return r0 }

// Version 应用版本名。
func Version(pkg string) string { var r0 string; return r0 }

// List 列应用:includeSystem=false 只列第三方;filter 为子串过滤(可空)。
func List(includeSystem bool, filter string) []AppInfo { var r0 []AppInfo; return r0 }

func Install(path string) error      { var r0 error; return r0 }
func Uninstall(pkg string) error     { var r0 error; return r0 }
func Clear(pkg string) error         { var r0 error; return r0 }
func ForceStop(pkg string) error     { var r0 error; return r0 }
func Enable(pkg string) error        { var r0 error; return r0 }
func Disable(pkg string) error       { var r0 error; return r0 }
func IgnoreBattOpt(pkg string) error { var r0 error; return r0 }

func OpenSetting(pkg string) error { var r0 error; return r0 }

func OpenUrl(url string) error { var r0 error; return r0 }

func ViewFile(path, mime string) error { var r0 error; return r0 }

// GetBrowserPackage 默认浏览器包名。
func GetBrowserPackage() string { var r0 string; return r0 }

// StartActivity / SendBroadcast / StartService 发 Intent。
func StartActivity(o IntentOptions) error { var r0 error; return r0 }
func SendBroadcast(o IntentOptions) error { var r0 error; return r0 }
func StartService(o IntentOptions) error  { var r0 error; return r0 }
