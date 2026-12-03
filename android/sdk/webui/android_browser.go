package webui

import (
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"sync"
)

// AndroidBrowser remembers the browser opened by a standalone WebUI session.
type AndroidBrowser struct {
	mu  sync.Mutex
	pkg string
}

var browserComponent = regexp.MustCompile(`^([A-Za-z][A-Za-z0-9_]*(?:\.[A-Za-z][A-Za-z0-9_]*)+)/([A-Za-z0-9_.$]+)$`)

func browserPackage(component string) string {
	match := browserComponent.FindStringSubmatch(strings.TrimSpace(component))
	if match == nil || strings.HasSuffix(match[2], ".ResolverActivity") ||
		strings.HasSuffix(match[2], ".ChooserActivity") || strings.HasSuffix(match[1], ".intentresolver") {
		return ""
	}
	return match[1]
}

func (b *AndroidBrowser) Show(url string) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	intent := []string{"-a", "android.intent.action.VIEW", "-c", "android.intent.category.BROWSABLE", "-d", url}
	out, err := exec.Command("/system/bin/am", append([]string{"start", "-W", "--user", "current"}, intent...)...).CombinedOutput()
	if err != nil {
		return fmt.Errorf("无法打开系统浏览器: %w", err)
	}
	if strings.Contains(string(out), "Error:") {
		return fmt.Errorf("无法打开系统浏览器")
	}
	b.pkg = ""
	for _, line := range strings.Split(string(out), "\n") {
		if component, ok := strings.CutPrefix(strings.TrimSpace(line), "Activity:"); ok {
			b.pkg = browserPackage(component)
			return nil
		}
	}
	out, err = exec.Command("/system/bin/cmd", append([]string{"package", "resolve-activity", "--components", "--user", "current"}, intent...)...).Output()
	if err == nil {
		b.pkg = browserPackage(string(out))
	}
	return nil
}

func (b *AndroidBrowser) Hide() {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.pkg == "" {
		return
	}
	pkg := b.pkg
	b.pkg = ""
	if err := exec.Command("/system/bin/am", "force-stop", "--user", "current", pkg).Run(); err != nil {
		fmt.Fprintln(os.Stderr, "AGOV WebUI: 无法关闭系统浏览器:", err)
	}
}
