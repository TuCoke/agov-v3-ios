// Package app 应用管理(仿 AutoGo app 包):按包名直接拉起 App,免视觉、最稳。
package app

import (
	"encoding/base64"
	"fmt"
	"sort"
	"strings"

	"autogov1/v2/device/android/input"
	"autogov1/v2/device/android/system/shell"
)

// Open 按包名启动 App 的默认入口 Activity(等价 AutoGo app.launch)。
// 用 monkey 走 LAUNCHER 分类,只需包名、不必知道具体 Activity。返回 (输出, 错误)。
func Open(pkg string) (string, error) {
	pkg = strings.TrimSpace(pkg)
	if pkg == "" {
		return "", fmt.Errorf("包名为空")
	}
	// 优先:解析主 Activity + am start —— 在 MIUI 等 ROM 上比 monkey 稳,
	// 直达应用主页(monkey 会被自启限制弹回桌面 / 恢复到陈旧栈顶)。
	if act, e := shell.Out("cmd package resolve-activity --brief " + pkg + " 2>/dev/null"); e == nil {
		// resolve-activity --brief 末行 = "包名/Activity"
		lines := strings.Split(strings.TrimSpace(act), "\n")
		comp := strings.TrimSpace(lines[len(lines)-1])
		if strings.Contains(comp, "/") && !strings.Contains(strings.ToLower(comp), "no ") {
			out, err := shell.Out("am start -n " + comp + " 2>&1")
			low := strings.ToLower(out)
			if err == nil && !strings.Contains(low, "error") && !strings.Contains(low, "exception") {
				return out, nil
			}
		}
	}
	// 回退:monkey 走 LAUNCHER 分类(只需包名)。
	out, err := shell.Out("monkey -p " + pkg + " -c android.intent.category.LAUNCHER 1 2>&1")
	if err != nil {
		return out, err
	}
	low := strings.ToLower(out)
	if strings.Contains(low, "no activities found") || strings.Contains(low, "error") ||
		strings.Contains(low, "not find") || strings.Contains(low, "exception") {
		return out, fmt.Errorf("启动失败: %s", strings.TrimSpace(out))
	}
	return out, nil
}

// Foreground 返回当前前台应用的包名(用于校验是否真的拉起了)。
func Foreground() string {
	// 多路兜底 —— 取前台的字段名各版本不一样,只认一条必然在某些机器上失效:
	//   mResumedActivity    Android 7~9 有;Android 14 上**这个字段已经没了**(实测小米 A14 返回空)
	//   topResumedActivity  Android 10+ 的叫法
	//   mCurrentFocus       窗口焦点,最通用的兜底(锁屏时会是 StatusBar/Keyguard,那本来也不算前台 App)
	// 之前只用第一条,结果 A14 上 current_app 永远失败,连带 open_app 的前台校验也误报
	// "可能未安装/闪退/被拦截" —— 把排查方向带偏(线上真踩过)。
	for _, cmd := range []string{
		"dumpsys activity activities | grep -m1 mResumedActivity",
		"dumpsys activity activities | grep -m1 topResumedActivity",
		"dumpsys window | grep -m1 mCurrentFocus",
	} {
		s, _ := shell.Out(cmd)
		for _, tok := range strings.Fields(s) {
			if !strings.Contains(tok, "/") || !strings.Contains(tok, ".") {
				continue
			}
			pkg := strings.SplitN(strings.TrimRight(tok, "},"), "/", 2)[0]
			// mCurrentFocus 那行可能带 "Window{xxx u0 " 前缀,包名总是最后一个含 "/" 的 token
			if pkg != "" && strings.Contains(pkg, ".") {
				return pkg
			}
		}
	}
	return ""
}

// IntentOptions 构造 Intent 的选项(仿 AutoGo app.IntentOptions)。
type IntentOptions struct {
	Action      string            // 如 android.intent.action.VIEW
	Data        string            // 数据 URI,如 https://... 或 package: / tel: 等
	Type        string            // MIME 类型
	PackageName string            // 目标包名
	ClassName   string            // 目标 Activity 全类名(可空)
	Categories  []string          // 类别
	Extras      map[string]string // 字符串额外参数(--es)
	Flags       []string          // 原样附加的 am 选项,如 "--activity-clear-top" 或 "-f 0x10000000"
}

// shq 单引号包裹并转义,防 URL/参数里的 & ? $ ; 等破坏 shell。
func shq(s string) string { return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'" }

// StartActivity 按 Intent 打开指定 Activity/深链(等价 AutoGo app.StartActivity;底层 `am start`)。
func StartActivity(o IntentOptions) (string, error) {
	parts := []string{"am", "start"}
	if o.Action != "" {
		parts = append(parts, "-a", shq(o.Action))
	}
	if o.Data != "" {
		parts = append(parts, "-d", shq(o.Data))
	}
	if o.Type != "" {
		parts = append(parts, "-t", shq(o.Type))
	}
	for _, c := range o.Categories {
		parts = append(parts, "-c", shq(c))
	}
	if o.PackageName != "" && o.ClassName != "" {
		parts = append(parts, "-n", shq(o.PackageName+"/"+o.ClassName))
	} else if o.PackageName != "" {
		parts = append(parts, "-p", shq(o.PackageName)) // 仅限定包(Android 9+);老系统靠 data 的 intent-filter 匹配
	}
	for k, v := range o.Extras {
		parts = append(parts, "--es", shq(k), shq(v))
	}
	parts = append(parts, o.Flags...) // 原样附加
	out, err := shell.Out(strings.Join(parts, " ") + " 2>&1")
	if err != nil {
		return out, err
	}
	low := strings.ToLower(out)
	if strings.Contains(low, "error:") || strings.Contains(low, "exception") ||
		strings.Contains(low, "no activities found") || strings.Contains(low, "permission denial") {
		return out, fmt.Errorf("start 失败: %s", strings.TrimSpace(out))
	}
	return out, nil
}

// OpenUrl 用系统默认应用打开一个 URL(等价 AutoGo app.OpenUrl)。
func OpenUrl(url string) (string, error) {
	return StartActivity(IntentOptions{Action: "android.intent.action.VIEW", Data: url})
}

// Installed 报告包是否已安装。
func Installed(pkg string) bool {
	out, _ := shell.Out("pm list packages " + pkg)
	for _, line := range strings.Split(out, "\n") {
		if strings.TrimSpace(line) == "package:"+pkg {
			return true
		}
	}
	return false
}

// --- 应用管理批量能力(对标 AutoGo app 包;agent 为 shell uid,pm/am 可直接执行,免 root)---

// AppInfo 应用信息(对标 AutoGo app.AppInfo;版本/时间用 Info 按需取)。
type AppInfo struct {
	PackageName string `json:"pkg"`
	Label       string `json:"label,omitempty"` // 显示名(中文),经 utils 桥的 PackageManager 取
	VersionName string `json:"version,omitempty"`
}

// List 列出应用。两种口径:
//
//	includeSystem=false(默认):只列【能打开的】应用 —— 桌面上看得见的那些,并带中文显示名。
//	  这是给编排/LLM 用的口径:它要回答的是"能打开哪个 App",而不是"装了哪些包"。
//	  按"是不是第三方"筛是错的 —— 浏览器/设置/相机在多数 ROM 上都算系统应用,
//	  却恰恰是最常要打开的;模拟器上更是几乎全部预装应用都被筛掉。
//	includeSystem=true:列全部已安装包(含无启动入口的纯系统组件),不取 label(包多,取名慢)。
//
// filter 非空按包名子串过滤。
func List(includeSystem bool, filter string) []AppInfo {
	var pkgs []string
	withLabel := !includeSystem
	if includeSystem {
		pkgs = pmPackages("")
	} else if pkgs = launchablePackages(); len(pkgs) == 0 {
		pkgs = pmPackages("-3") // 老 ROM 没有 cmd package:退回第三方包,至少不空手
	}
	apps := make([]AppInfo, 0, len(pkgs))
	for _, pkg := range pkgs {
		a := AppInfo{PackageName: pkg}
		if withLabel {
			a.Label = Name(pkg) // 每个约 0.1s,可启动应用一般十几个,可接受
		}
		// 过滤放在取 label 之后:用户和模型想搜的是"微信",不是"tencent"。
		// 只按包名匹配的话,中文名根本搜不着 —— 而 launch_app 那边已经支持按中文名
		// 找设备上的应用了,两边口径必须一致。
		if filter != "" && !matchApp(a, filter) {
			continue
		}
		apps = append(apps, a)
	}
	// 第三方排前面。装了上百个应用时,系统组件会把真正想找的东西挤到后面,
	// 模型(和人)都得在一堆 com.android.* 里翻。用户装的才是目标。
	sort.SliceStable(apps, func(i, j int) bool {
		return !isSystemPkg(apps[i].PackageName) && isSystemPkg(apps[j].PackageName)
	})
	return apps
}

// matchApp 包名或显示名命中即算(忽略大小写)。
func matchApp(a AppInfo, filter string) bool {
	f := strings.ToLower(strings.TrimSpace(filter))
	return strings.Contains(strings.ToLower(a.PackageName), f) ||
		(a.Label != "" && strings.Contains(strings.ToLower(a.Label), f))
}

// isSystemPkg 粗判是不是系统/厂商自带 —— 只用来排序,判错了也只是顺序差一点。
func isSystemPkg(pkg string) bool {
	for _, p := range []string{"com.android.", "android.", "com.miui.", "com.xiaomi.", "com.google.android.", "com.qualcomm.", "com.mediatek."} {
		if strings.HasPrefix(pkg, p) {
			return true
		}
	}
	return false
}

// launchablePackages 取有桌面启动入口(MAIN/LAUNCHER)的包名,保序去重。
// --brief 的输出里,目标行形如 "    com.android.browser/.BrowserActivity";
// 其余行(计数行/Activity #N/priority=... )都含空格或等号,据此排除。
// 老 ROM 没有 cmd package 时返回 nil,由调用方回退。
func launchablePackages() []string {
	out, _ := shell.Out("cmd package query-activities --brief -a android.intent.action.MAIN -c android.intent.category.LAUNCHER")
	seen := map[string]bool{}
	var pkgs []string
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimSpace(line)
		if strings.ContainsAny(line, " =") {
			continue
		}
		i := strings.IndexByte(line, '/')
		if i <= 0 {
			continue
		}
		if pkg := line[:i]; !seen[pkg] {
			seen[pkg] = true
			pkgs = append(pkgs, pkg)
		}
	}
	return pkgs
}

// pmPackages 跑 pm list packages [arg],返回包名列表。
func pmPackages(arg string) []string {
	out, _ := shell.Out("pm list packages " + arg)
	var pkgs []string
	for _, line := range strings.Split(out, "\n") {
		if line = strings.TrimSpace(line); strings.HasPrefix(line, "package:") {
			pkgs = append(pkgs, strings.TrimPrefix(line, "package:"))
		}
	}
	return pkgs
}

// Name 应用显示名(label)。shell 拿不到 label,走 utils.dex 的 PackageManager;桥不可用返回空。
func Name(pkg string) string {
	if reply, ok := motion.UtilsExec("pkg.label " + pkg); ok {
		if sp := strings.IndexByte(reply, ' '); sp > 0 {
			if raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(reply[sp+1:])); err == nil {
				return string(raw)
			}
		}
	}
	return ""
}

// intentArgs 构造 am 的 Intent 参数(不含子命令),SendBroadcast/StartService 共用。
func intentArgs(o IntentOptions) []string {
	var parts []string
	if o.Action != "" {
		parts = append(parts, "-a", shq(o.Action))
	}
	if o.Data != "" {
		parts = append(parts, "-d", shq(o.Data))
	}
	if o.Type != "" {
		parts = append(parts, "-t", shq(o.Type))
	}
	for _, c := range o.Categories {
		parts = append(parts, "-c", shq(c))
	}
	if o.PackageName != "" && o.ClassName != "" {
		parts = append(parts, "-n", shq(o.PackageName+"/"+o.ClassName))
	} else if o.PackageName != "" {
		parts = append(parts, "-p", shq(o.PackageName))
	}
	for k, v := range o.Extras {
		parts = append(parts, "--es", shq(k), shq(v))
	}
	parts = append(parts, o.Flags...)
	return parts
}

// SendBroadcast 发广播(对标 AutoGo app.SendBroadcast;am broadcast)。
func SendBroadcast(o IntentOptions) (string, error) {
	out, err := shell.Out("am broadcast " + strings.Join(intentArgs(o), " ") + " 2>&1")
	return strings.TrimSpace(out), err
}

// StartService 起服务(对标 AutoGo app.StartService;am startservice)。
func StartService(o IntentOptions) (string, error) {
	out, err := shell.Out("am startservice " + strings.Join(intentArgs(o), " ") + " 2>&1")
	return strings.TrimSpace(out), err
}

// Info 取单个应用的版本/安装信息(dumpsys package 解析)。
func Info(pkg string) map[string]string {
	info := map[string]string{"pkg": pkg, "installed": boolStr(Installed(pkg)), "name": Name(pkg)}
	out, _ := shell.Out("dumpsys package " + shq(pkg))
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimSpace(line)
		switch {
		case strings.HasPrefix(line, "versionName="):
			info["versionName"] = strings.TrimPrefix(line, "versionName=")
		case strings.HasPrefix(line, "versionCode="):
			info["versionCode"] = strings.Fields(strings.TrimPrefix(line, "versionCode="))[0]
		case strings.HasPrefix(line, "firstInstallTime="):
			info["firstInstallTime"] = strings.TrimPrefix(line, "firstInstallTime=")
		case strings.HasPrefix(line, "lastUpdateTime="):
			info["lastUpdateTime"] = strings.TrimPrefix(line, "lastUpdateTime=")
		}
	}
	return info
}

// Uninstall 卸载应用(对标 AutoGo app.Uninstall;shell 可直接 pm uninstall)。
func Uninstall(pkg string) (string, error) { return runPM("pm uninstall " + shq(pkg)) }

// Install 安装 APK(对标 AutoGo app.Install)。-r 覆盖装、-g 预授运行时权限。
func Install(path string) (string, error) { return runPM("pm install -r -g " + shq(path)) }

// Clear 清除应用数据(对标 AutoGo app.Clear)。
func Clear(pkg string) (string, error) { return runPM("pm clear " + shq(pkg)) }

// ForceStop 强制停止应用(对标 AutoGo app.ForceStop;am force-stop 无输出即成功)。
func ForceStop(pkg string) (string, error) {
	out, err := shell.Out("am force-stop " + shq(pkg) + " 2>&1")
	return strings.TrimSpace(out), err
}

// Enable 启用应用(对标 AutoGo app.Enable)。
func Enable(pkg string) (string, error) {
	out, err := shell.Out("pm enable " + shq(pkg) + " 2>&1")
	return strings.TrimSpace(out), err
}

// Disable 禁用应用(对标 AutoGo app.Disable)。shell 身份只能 disable-user(对当前用户禁用),非整机禁用。
func Disable(pkg string) (string, error) {
	out, err := shell.Out("pm disable-user --user 0 " + shq(pkg) + " 2>&1")
	return strings.TrimSpace(out), err
}

// OpenSetting 打开应用详情页(对标 AutoGo app.OpenSetting)。
func OpenSetting(pkg string) (string, error) {
	return StartActivity(IntentOptions{
		Action: "android.settings.APPLICATION_DETAILS_SETTINGS", Data: "package:" + pkg})
}

// Version 应用版本名(对标 AutoGo app.GetVersion;复用 Info 的 dumpsys 解析)。
func Version(pkg string) string { return Info(pkg)["versionName"] }

// IgnoreBattOpt 把应用加入电池优化白名单(对标 AutoGo app.IgnoreBattOpt;shell 可,免 root)。
// 白名单后系统不再对其做 doze/后台限制,保活更稳。
func IgnoreBattOpt(pkg string) (string, error) {
	out, err := shell.Out("dumpsys deviceidle whitelist +" + shq(pkg) + " 2>&1")
	return strings.TrimSpace(out), err
}

// ViewFile 用默认应用打开文件(对标 AutoGo app.ViewFile;am start VIEW file://path [-t mime])。
func ViewFile(path, mime string) (string, error) {
	return StartActivity(IntentOptions{
		Action: "android.intent.action.VIEW",
		Data:   "file://" + path,
		Type:   mime,
		Flags:  []string{"--grant-read-uri-permission"},
	})
}

// CurrentActivity 当前前台 pkg/Activity(对标 AutoGo app.CurrentActivity:解析 dumpsys window 的 mCurrentFocus)。
// AutoGo 只返回 activity 部分;这里返回完整 "pkg/act"(更有用,是它的超集)。
func CurrentActivity() string {
	s, _ := shell.Out("dumpsys window | grep -m1 mCurrentFocus")
	for _, tok := range strings.Fields(s) {
		if strings.Contains(tok, "/") {
			return strings.TrimRight(tok, "},")
		}
	}
	return ""
}

// GetBrowserPackage 默认浏览器包名(对标 AutoGo app.GetBrowserPackage:pm resolve-activity + 取 packageName)。
func GetBrowserPackage() string {
	out, _ := shell.Out("pm resolve-activity -a android.intent.action.VIEW -d http://example.com 2>/dev/null")
	if i := strings.Index(out, "packageName="); i >= 0 {
		return strings.TrimSpace(strings.SplitN(out[i+len("packageName="):], "\n", 2)[0])
	}
	return ""
}

// runPM 跑 pm 命令并判定成败(pm 成功输出含 Success,失败含 Failure/Error)。
func runPM(cmdline string) (string, error) {
	out, err := shell.Out(cmdline + " 2>&1")
	out = strings.TrimSpace(out)
	if err != nil {
		return out, err
	}
	low := strings.ToLower(out)
	if strings.Contains(low, "failure") || strings.Contains(low, "error") ||
		strings.Contains(low, "exception") || strings.Contains(low, "denial") {
		return out, fmt.Errorf("%s", out)
	}
	return out, nil
}

func boolStr(b bool) string {
	if b {
		return "true"
	}
	return "false"
}
