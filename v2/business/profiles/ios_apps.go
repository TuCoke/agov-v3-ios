package profiles

import (
	"regexp"
	"strings"
)

var iosBundlePattern = regexp.MustCompile(`^[A-Za-z0-9_][A-Za-z0-9_.-]*$`)

func ValidIOSBundleID(v string) bool {
	return len(v) <= 255 && strings.Contains(v, ".") && iosBundlePattern.MatchString(v)
}

// iOS 名称映射与安卓表分离；只有设备实际报告已安装时才采用，不能凭别名猜启动成功。
var iosAppAliases = map[string]string{"设置": "com.apple.Preferences", "系统设置": "com.apple.Preferences", "计算器": "com.apple.calculator", "时钟": "com.apple.mobiletimer", "备忘录": "com.apple.mobilenotes", "safari": "com.apple.mobilesafari", "agovhost": "dev.autogov.host"}

func MatchIOSInstalled(input string, apps []InstalledApp) (string, bool) {
	value := strings.TrimSpace(input)
	key := normalize(value)
	if value == "" {
		return "", false
	}
	canonical := iosAppAliases[key]
	exact, loose := map[string]bool{}, map[string]bool{}
	for _, app := range apps {
		if !ValidIOSBundleID(app.Pkg) {
			continue
		}
		if app.Pkg == value {
			return app.Pkg, true
		}
		if canonical != "" && app.Pkg == canonical {
			return canonical, true
		}
		label := normalize(app.Label)
		if label != "" && label == key {
			exact[app.Pkg] = true
		}
		if label != "" && (strings.Contains(label, key) || strings.Contains(key, label)) {
			loose[app.Pkg] = true
		}
	}
	if len(exact) == 1 {
		for id := range exact {
			return id, true
		}
	}
	if len(exact) > 1 {
		return "", false
	}
	if len(loose) == 1 {
		for id := range loose {
			return id, true
		}
	}
	return "", false
}
