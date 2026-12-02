//go:build android

package app

import (
	"gomaton.dev/sdk/internal/dev"
	"strings"
	"sync"
)

const accService = "com.autogov.launcher/com.autogov.launcher.AutomationService"

var accessibilityMu sync.Mutex

func EnableAccessibilityWithStatus() bool  { return setAccessibility(accService, true) }
func DisableAccessibilityWithStatus() bool { return setAccessibility(accService, false) }

// Only update the requested package's services; preserve the other entries and their order.
func setAccessibility(target string, enable bool) bool {
	accessibilityMu.Lock()
	defer accessibilityMu.Unlock()
	pkg, _, _ := strings.Cut(target, "/")
	if pkg == "" || strings.ContainsAny(target, ": \n\r\t") {
		return false
	}
	raw, err := dev.Shell("settings get secure enabled_accessibility_services")
	if err != nil {
		return false
	}
	var list []string
	for _, s := range strings.Split(strings.TrimSpace(raw), ":") {
		if s != "" && s != "null" {
			list = append(list, s)
		}
	}
	canonical := func(s string) string {
		p, c, _ := strings.Cut(s, "/")
		if strings.HasPrefix(c, ".") {
			c = p + c
		}
		return p + "/" + c
	}
	matches := func(s string) bool {
		if strings.Contains(target, "/") {
			return canonical(s) == canonical(target)
		}
		return strings.HasPrefix(s, pkg+"/")
	}
	previous := strings.Join(list, ":")
	if enable {
		out, err := dev.Shell("cmd package query-services --brief -a android.accessibilityservice.AccessibilityService -p " + q(pkg))
		if err != nil {
			return false
		}
		found := false
		for _, line := range strings.Split(out, "\n") {
			s := strings.TrimSpace(line)
			if !strings.HasPrefix(s, pkg+"/") || !matches(s) {
				continue
			}
			found = true
			exists := false
			for _, v := range list {
				if canonical(v) == canonical(s) {
					exists = true
					break
				}
			}
			if !exists {
				list = append(list, s)
			}
		}
		if !found {
			return false
		}
	} else {
		kept := list[:0]
		for _, s := range list {
			if !matches(s) {
				kept = append(kept, s)
			}
		}
		list = kept
	}
	next := strings.Join(list, ":")
	if previous == next {
		return true
	}
	return dev.Run("settings put secure enabled_accessibility_services "+q(next)) == nil
}

func DisableAccessibility(packageName string) {
	setAccessibility(packageName, false)
}

func EnableAccessibility(packageName string) {
	setAccessibility(packageName, true)
}
