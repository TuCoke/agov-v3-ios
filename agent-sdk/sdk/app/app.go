// Package app 应用控制(胶水:monkey/am/pm/cmd/dumpsys)。
package app

import (
	"strings"

	"autogov.dev/sdk/internal/dev"
)

func q(s string) string { return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'" }

// Launch 按包名启动应用(桌面入口)。
func Launch(pkg string) bool {
	_, err := dev.Shell("monkey -p " + pkg + " -c android.intent.category.LAUNCHER 1")
	return err == nil
}

// CurrentPackage 当前前台应用包名。
func CurrentPackage() string {
	act := CurrentActivity()
	if i := strings.IndexByte(act, '/'); i > 0 {
		return act[:i]
	}
	return act
}

// CurrentActivity 当前前台 "pkg/Activity"。
func CurrentActivity() string {
	out, _ := dev.Shell("dumpsys window | grep -m1 mCurrentFocus")
	f := strings.Fields(strings.TrimRight(out, "}\r\n"))
	if len(f) > 0 {
		return f[len(f)-1]
	}
	return ""
}

// Installed 是否已安装。
func Installed(pkg string) bool {
	out, _ := dev.Shell("pm list packages " + pkg)
	return strings.Contains(out, "package:"+pkg)
}

// Name 应用显示名(需 aapt,常取不到时返回包名)。
func Name(pkg string) string { return pkg }

// Version 应用版本名。
func Version(pkg string) string {
	out, _ := dev.Shell("dumpsys package " + pkg + " | grep -m1 versionName")
	if i := strings.Index(out, "versionName="); i >= 0 {
		return strings.TrimSpace(out[i+len("versionName="):])
	}
	return ""
}

// List 列应用:includeSystem=false 只列第三方;filter 为子串过滤(可空)。
func List(includeSystem bool, filter string) []AppInfo {
	flag := "-3"
	if includeSystem {
		flag = ""
	}
	out, _ := dev.Shell("pm list packages " + flag)
	var res []AppInfo
	for _, ln := range strings.Split(out, "\n") {
		ln = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(ln), "package:"))
		if ln == "" || (filter != "" && !strings.Contains(ln, filter)) {
			continue
		}
		res = append(res, AppInfo{PackageName: ln})
	}
	return res
}

func run(cmd string) error { return dev.Run(cmd) }

func Install(path string) error  { return run("pm install -r " + q(path)) }
func Uninstall(pkg string) error { return run("pm uninstall " + pkg) }
func Clear(pkg string) error     { return run("pm clear " + pkg) }
func ForceStop(pkg string) error { return run("am force-stop " + pkg) }
func Enable(pkg string) error    { return run("pm enable " + pkg) }
func Disable(pkg string) error   { return run("pm disable-user " + pkg) }
func IgnoreBattOpt(pkg string) error {
	return run("dumpsys deviceidle whitelist +" + pkg)
}
func OpenSetting(pkg string) error {
	return run("am start -a android.settings.APPLICATION_DETAILS_SETTINGS -d package:" + pkg)
}
func OpenUrl(url string) error {
	return run("am start -a android.intent.action.VIEW -d " + q(url))
}
func ViewFile(path, mime string) error {
	c := "am start -a android.intent.action.VIEW -d file://" + path + " --grant-read-uri-permission"
	if mime != "" {
		c += " -t " + mime
	}
	return run(c)
}

// GetBrowserPackage 默认浏览器包名。
func GetBrowserPackage() string {
	out, _ := dev.Shell("cmd package resolve-activity -a android.intent.action.VIEW -d http://a.com | grep -m1 packageName")
	if i := strings.Index(out, "packageName="); i >= 0 {
		return strings.TrimSpace(out[i+len("packageName="):])
	}
	return ""
}

func buildIntent(verb string, o IntentOptions) string {
	var b strings.Builder
	b.WriteString(verb)
	if o.Action != "" {
		b.WriteString(" -a " + o.Action)
	}
	if o.Data != "" {
		b.WriteString(" -d " + q(o.Data))
	}
	if o.Type != "" {
		b.WriteString(" -t " + o.Type)
	}
	if o.PackageName != "" && o.ClassName != "" {
		b.WriteString(" -n " + o.PackageName + "/" + o.ClassName)
	} else if o.PackageName != "" {
		b.WriteString(" " + o.PackageName)
	}
	for _, c := range o.Categories {
		b.WriteString(" -c " + c)
	}
	for k, v := range o.Extras {
		b.WriteString(" --es " + k + " " + q(v))
	}
	for _, fl := range o.Flags {
		b.WriteString(" " + fl)
	}
	return b.String()
}

// StartActivity / SendBroadcast / StartService 发 Intent。
func StartActivity(o IntentOptions) error { return run(buildIntent("am start", o)) }
func SendBroadcast(o IntentOptions) error { return run(buildIntent("am broadcast", o)) }
func StartService(o IntentOptions) error  { return run(buildIntent("am startservice", o)) }
