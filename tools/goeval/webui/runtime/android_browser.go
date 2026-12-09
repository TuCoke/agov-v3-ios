package webui

import (
	"errors"
	"fmt"
	"os"
	"regexp"
	"runtime"
	"strings"
)

// AndroidBrowser 是 Android 浏览器入口，使用调用方传入的 Shell。
// iOS 保留同名接口：Show 返回不支持错误，Hide 不执行。
type AndroidBrowser struct {
	shell    func(string) string
	closeURL string
}

func NewAndroidBrowser(shell func(string) string) *AndroidBrowser {
	return &AndroidBrowser{shell: shell}
}

var browserComponent = regexp.MustCompile(`^([A-Za-z][A-Za-z0-9_]*(?:\.[A-Za-z][A-Za-z0-9_]*)+)/([A-Za-z0-9_.$]+)$`)

func browserPackage(component string) string {
	match := browserComponent.FindStringSubmatch(strings.TrimSpace(component))
	if match == nil || strings.Contains(match[2], "ResolverActivity") ||
		strings.Contains(match[2], "ChooserActivity") || strings.HasSuffix(match[1], ".intentresolver") {
		return ""
	}
	return match[1]
}

func viewIntent(url string) string {
	return "-a android.intent.action.VIEW -d '" + strings.ReplaceAll(url, "'", "'\\''") + "'"
}

// core.Shell returns merged output, not the command's exit status.
func (b *AndroidBrowser) am(args string) error {
	const failed = "AutoGo am exit: "
	out := strings.TrimSpace(b.shell("am " + args + " || echo '" + failed + "'$?"))
	if strings.Contains(out, failed) || strings.Contains(out, "Error:") || strings.HasPrefix(out, "Error type ") ||
		strings.HasPrefix(out, "java.") || strings.HasPrefix(out, "Exception occurred") {
		return errors.New(out)
	}
	return nil
}

func (b *AndroidBrowser) Show(url string) error {
	if runtime.GOOS == "ios" {
		return errors.New("AndroidBrowser 仅支持 Android")
	}
	b.closeURL = ""
	base, fragment, _ := strings.Cut(url, "#")
	if err := b.am("start " + viewIntent(url)); err != nil {
		detail := err.Error()
		if fragment != "" {
			detail = strings.ReplaceAll(detail, fragment, "[redacted]")
		}
		return fmt.Errorf("无法打开系统浏览器: %s", detail)
	}
	b.closeURL = base
	return nil
}

func (b *AndroidBrowser) Hide() {
	if runtime.GOOS == "ios" {
		return
	}
	url := b.closeURL
	b.closeURL = ""
	if url == "" {
		return
	}
	// Only closing needs a package. Never guess from the foreground window.
	pkg := browserPackage(b.shell("cmd package resolve-activity --components --user current " + viewIntent(url)))
	if pkg == "" {
		return
	}
	if err := b.am("force-stop --user current " + pkg); err != nil {
		fmt.Fprintln(os.Stderr, "AutoGo WebUI: 无法关闭系统浏览器:", err)
	}
}
