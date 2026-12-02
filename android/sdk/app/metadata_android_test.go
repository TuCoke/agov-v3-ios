//go:build android

package app

import (
	"strings"
	"testing"
)

func TestPackageManagerReadback(t *testing.T) {
	const pkg = "com.android.settings"
	if !IsInstalled(pkg) || GetVersion(pkg) == "" {
		t.Fatal("system settings metadata missing")
	}
	if Installed("") || Installed("com.android.settin") || IsInstalled("dev.agov.fixture.nonexistent") {
		t.Fatal("inexact package match")
	}
	found := false
	for _, a := range List(true, pkg) {
		if !strings.Contains(a.PackageName, pkg) {
			t.Fatal(a)
		}
		if a.PackageName == pkg {
			found = true
		}
	}
	if !found {
		t.Fatal("package not in filtered list")
	}
}
func TestActivityArguments(t *testing.T) {
	s := buildIntent("am start", IntentOptions{Action: "android.intent.action.VIEW", Data: "content://fixture/a b", Type: "text/plain", ClassName: ".Demo", PackageName: "test.fixture", Categories: []string{"cat.one"}, Extras: map[string]string{"label": "杭州 天气"}, Flags: []string{"--activity-clear-top"}})
	for _, want := range []string{"am start -a android.intent.action.VIEW", "-d 'content://fixture/a b'", "-t text/plain", "-n test.fixture/.Demo", "-c cat.one", "--es label '杭州 天气'", "--activity-clear-top"} {
		if !strings.Contains(s, want) {
			t.Fatal(s, want)
		}
	}
}
