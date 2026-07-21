// Package app 应用管理(仿 AutoGo app 包):按包名直接拉起 App,免视觉、最稳。
package app

import (
	"fmt"
	"strings"

	"autogov1/agent/shell"
)

// Open 按包名启动 App 的默认入口 Activity(等价 AutoGo app.launch)。
// 用 monkey 走 LAUNCHER 分类,只需包名、不必知道具体 Activity。返回 (输出, 错误)。
func Open(pkg string) (string, error) {
	pkg = strings.TrimSpace(pkg)
	if pkg == "" {
		return "", fmt.Errorf("包名为空")
	}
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
	// mResumedActivity=ActivityRecord{... u0 com.pkg/.Act ...}
	s, _ := shell.Out("dumpsys activity activities | grep -m1 mResumedActivity")
	for _, tok := range strings.Fields(s) {
		if strings.Contains(tok, "/") && strings.Contains(tok, ".") {
			return strings.SplitN(tok, "/", 2)[0]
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
