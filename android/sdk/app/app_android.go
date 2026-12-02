//go:build android

// Package app 应用控制(胶水:monkey/am/pm/cmd/dumpsys)。
//
// 能力总览:
//   - 启动/前台:Launch 按包名启动、CurrentPackage / CurrentActivity 查前台、GetBrowserPackage 默认浏览器。
//   - 安装管理:Install / Uninstall、Enable / Disable、Clear 清数据、ForceStop 强停。
//   - 查询:Installed 是否已装、Version 版本名、Name 显示名、List 列应用(第三方/含系统、可过滤)。
//   - 打开:OpenUrl 打开网址、OpenSetting 应用详情页、ViewFile 用 VIEW Intent 打开本地文件。
//   - Intent:StartActivity / SendBroadcast / StartService 按 IntentOptions 发任意 Intent。
//   - 其他:IgnoreBattOpt 加电池优化白名单(免 Doze)。
package app

import (
	"encoding/base64"
	"gomaton.dev/sdk/internal/bridge"
	"mime"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"gomaton.dev/sdk/internal/dev"
	"gomaton.dev/sdk/vdisplay"
)

func q(s string) string { return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'" }

// Launch 按包名启动应用(桌面入口)。
func Launch(pkg string, displayId int) bool {
	if displayId != 0 {
		display := vdisplay.Lookup(displayId)
		return display != nil && display.LaunchApp(pkg)
	}
	if pkg == "" {
		return false
	}
	_, err := dev.Shell("monkey -p " + q(pkg) + " -c android.intent.category.LAUNCHER 1")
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
	out, err := dev.ShellTimeout("exec dumpsys window", 4*time.Second)
	if err != nil {
		return ""
	}
	for _, line := range strings.Split(out, "\n") {
		focus, matched := strings.CutPrefix(strings.TrimSpace(line), "mCurrentFocus=")
		if !matched {
			continue
		}
		for _, field := range strings.Fields(focus) {
			component := strings.TrimRight(field, "}")
			if pkg, activity, ok := strings.Cut(component, "/"); ok && pkg != "" && activity != "" {
				return component
			}
		}
	}
	return ""
}

// Installed 是否已安装。
func Installed(pkg string) bool {
	if pkg == "" {
		return false
	}
	out, err := dev.Shell("pm list packages " + q(pkg))
	if err != nil {
		return false
	}
	for _, line := range strings.Split(out, "\n") {
		if strings.TrimSpace(line) == "package:"+pkg {
			return true
		}
	}
	return false
}

// Name 应用显示名(需 aapt,常取不到时返回包名)。
func Name(pkg string) string { return pkg }

// Version 应用版本名。
func Version(pkg string) string {
	out, _ := dev.Shell("dumpsys package " + q(pkg) + " | grep -m1 versionName")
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

// Install 安装 APK(-r 覆盖安装)。
func InstallWithError(path string) error { return run("pm install -r " + q(path)) }

// Uninstall 卸载应用。
func UninstallWithError(pkg string) error { return run("pm uninstall " + pkg) }

// Clear 清除应用数据(pm clear)。
func ClearWithError(pkg string) error { return run("pm clear " + pkg) }

// ForceStop 强制停止应用(am force-stop)。
func ForceStopWithError(pkg string) error { return run("am force-stop " + pkg) }

// Enable 启用应用组件(pm enable)。
func EnableWithError(pkg string) error { return run("pm enable " + pkg) }

// Disable 对当前用户停用应用(pm disable-user)。
func DisableWithError(pkg string) error { return run("pm disable-user " + pkg) }

// IgnoreBattOpt 把应用加入电池优化白名单(免 Doze 限制)。
func IgnoreBattOptWithError(pkg string) error {
	return run("dumpsys deviceidle whitelist +" + pkg)
}

// OpenSetting 打开该应用的「应用详情」系统设置页。
func OpenSettingWithError(pkg string) error {
	return run("am start -a android.settings.APPLICATION_DETAILS_SETTINGS -d package:" + pkg)
}

// OpenUrl 用系统默认应用打开一个 URL(VIEW Intent)。
func OpenUrlWithError(url string) error {
	return run("am start -a android.intent.action.VIEW -d " + q(url))
}

// ViewFile 用 VIEW Intent 打开本地文件;mime 可空(空则由系统推断)。
func ViewFileWithError(path, mime string) error {
	c := "am start -a android.intent.action.VIEW -d " + q("file://"+path) + " --grant-read-uri-permission"
	if mime != "" {
		c += " -t " + q(mime)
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
	for _, c := range append(append([]string(nil), o.Category...), o.Categories...) {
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

// StartActivity 按 IntentOptions 发 Intent 启动 Activity(am start)。
func StartActivityWithError(o IntentOptions) error { return run(buildIntent("am start", o)) }

// SendBroadcast 按 IntentOptions 发送广播(am broadcast)。
func SendBroadcastWithError(o IntentOptions) error { return run(buildIntent("am broadcast", o)) }

// StartService 按 IntentOptions 启动 Service(am startservice)。
func StartServiceWithError(o IntentOptions) error { return run(buildIntent("am startservice", o)) }

func Clear(pkg string) {
	ClearWithError(pkg)
}

func Disable(pkg string) {
	DisableWithError(pkg)
}

func Enable(pkg string) {
	EnableWithError(pkg)
}

func ForceStop(pkg string) {
	ForceStopWithError(pkg)
}

func IgnoreBattOpt(pkg string) {
	IgnoreBattOptWithError(pkg)
}

func Install(path string) {
	InstallWithError(path)
}

func OpenSetting(pkg string) bool {
	return OpenSettingWithError(pkg) == nil
}

func OpenUrl(url string) {
	OpenUrlWithError(url)
}

func SendBroadcast(o IntentOptions) {
	SendBroadcastWithError(o)
}

func StartActivity(o IntentOptions) {
	StartActivityWithError(o)
}

func StartService(o IntentOptions) {
	StartServiceWithError(o)
}

func Uninstall(pkg string) {
	UninstallWithError(pkg)
}

func ViewFile(path string) {
	ViewFileWithError(path, "")
}

func SelfPackage() string {
	if os.Getenv("APPPID") != "" {
		dir := filepath.Dir(os.Args[0])
		return filepath.Base(dir)
	}
	return ""
}

func EditFile(path string) {
	absolute, err := filepath.Abs(path)
	if err != nil {
		return
	}
	uri := url.URL{Scheme: "file", Path: absolute}
	kind := mime.TypeByExtension(filepath.Ext(path))
	if kind == "" {
		kind = "*/*"
	}
	StartActivity(IntentOptions{Action: "android.intent.action.EDIT", Data: uri.String(), Type: kind})
}
func GetIcon(packageName string) []byte {
	reply, ok := bridge.Exec("pkg.icon " + base64.StdEncoding.EncodeToString([]byte(packageName)))
	if !ok {
		return nil
	}
	data, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(reply, "ok "))
	if err != nil {
		return nil
	}
	return data
}
