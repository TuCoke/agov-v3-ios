//go:build android

package core

import (
	"regexp"
	"strings"
)

var (
	browserComponent = regexp.MustCompile(`^([A-Za-z0-9_]+(?:\.[A-Za-z0-9_]+)+)/(\.?[A-Za-z0-9_.$]+)$`)
	browserPackage   = regexp.MustCompile(`\bpackageName[ \t]*=[ \t]*([A-Za-z0-9_]+(?:\.[A-Za-z0-9_]+)+)(?:[ \t\r\n]|$)`)
	browserActivity  = regexp.MustCompile(`\bname[ \t]*=[ \t]*([^\s]+)`)
)

// AppGetBrowserPackage 获取当前用户的默认网页处理应用；未设置默认、仅有选择器时返回空。
func AppGetBrowserPackage() string {
	for _, scheme := range []string{"http", "https"} {
		intent := " -a android.intent.action.VIEW -c android.intent.category.BROWSABLE -d " + scheme + "://example.com"
		for _, command := range []string{
			"cmd package resolve-activity --brief --user current",
			"pm resolve-activity --brief --user current",
			"pm resolve-activity --user current",
			"pm resolve-activity",
		} {
			if pkg := parseBrowserPackage(Shell(command + intent)); pkg != "" {
				return pkg
			}
		}
	}
	return ""
}

func parseBrowserPackage(output string) string {
	for _, line := range strings.Split(output, "\n") {
		if match := browserComponent.FindStringSubmatch(strings.TrimSpace(line)); match != nil {
			if isBrowserResolver(match[1], match[2]) {
				return ""
			}
			return match[1]
		}
	}
	// Legacy/OEM verbose output. Reject resolver activities before reading ApplicationInfo.
	for _, match := range browserActivity.FindAllStringSubmatch(output, -1) {
		if isBrowserResolver("", match[1]) {
			return ""
		}
	}
	if match := browserPackage.FindStringSubmatch(output); match != nil {
		if !isBrowserResolver(match[1], "") {
			return match[1]
		}
	}
	return ""
}

func isBrowserResolver(pkg, activity string) bool {
	return pkg == "android" || pkg == "com.android.intentresolver" ||
		strings.Contains(activity, "ResolverActivity") || strings.Contains(activity, "ChooserActivity")
}
