package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestIOSEntryWrapperV4RootsAndTimezone(t *testing.T) {
	root := filepath.Join("..", "..")
	proj := t.TempDir()
	if err := os.WriteFile(filepath.Join(proj, "main.go"), []byte("package main\nfunc main(){}\n"), 0644); err != nil {
		t.Fatal(err)
	}
	remove, err := iosEntryWrapper(root, proj)
	if err != nil {
		t.Fatalf("iosEntryWrapper: %v", err)
	}
	bridge, err := os.ReadFile(filepath.Join(proj, "agov_entry_bridge_ios.go"))
	if err != nil {
		t.Fatalf("read bridge: %v", err)
	}
	text := string(bridge)
	for _, want := range []string{"//go:embed roots.pem", "agovEnableHTTPSFallback()", `time.FixedZone("CST", 8*3600)`, "runtimeenv.Prepare"} {
		if !strings.Contains(text, want) {
			t.Errorf("generated iOS bridge missing %q", want)
		}
	}
	if !fileExists(filepath.Join(proj, "roots.pem")) {
		t.Fatalf("expected roots.pem staged next to bridge")
	}
	remove()
	if fileExists(filepath.Join(proj, "agov_entry_bridge_ios.go")) || fileExists(filepath.Join(proj, "roots.pem")) {
		t.Fatalf("cleanup did not remove generated iOS wrapper files")
	}
}

func TestIOSV4EntitlementsAndInfoPlist(t *testing.T) {
	entPath := filepath.Join("..", "..", "ios", "runtime", "app", "frontboard.entitlements")
	ent, err := readIOSPlist(entPath)
	if err != nil {
		t.Fatalf("read entitlements: %v", err)
	}
	for _, key := range []string{
		"com.apple.private.memorystatus",
		"com.apple.private.persona-mgmt",
		"com.apple.frontboard.systemappservices",
		"com.apple.runningboard.terminateprocess",
		"com.apple.private.security.no-sandbox",
	} {
		if _, ok := ent[key]; !ok {
			t.Errorf("frontboard.entitlements missing key %q", key)
		}
	}
	infoPath := filepath.Join("..", "..", "ios", "runtime", "app", "Info.plist")
	info, err := readIOSPlist(infoPath)
	if err != nil {
		t.Fatalf("read Info.plist: %v", err)
	}
	if _, ok := info["BSServiceDomains"]; !ok {
		t.Errorf("Info.plist missing BSServiceDomains")
	}
	modes, ok := info["UIBackgroundModes"].([]any)
	if !ok || len(modes) < 9 {
		t.Errorf("Info.plist expected >= 9 UIBackgroundModes, got %v", info["UIBackgroundModes"])
	}
}
