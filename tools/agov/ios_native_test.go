package main

import (
	"archive/zip"
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestIOSStandaloneCaptureAndClipboardCapabilities(t *testing.T) {
	entitlements, err := readIOSPlist(filepath.Join("..", "..", "ios", "runtime", "app", "frontboard.entitlements"))
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"com.apple.QuartzCore.global-capture", "com.apple.QuartzCore.secure-capture", "com.apple.Pasteboard.background-access"} {
		if entitlements[key] != true {
			t.Errorf("standalone runtime requires boolean entitlement %s", key)
		}
	}
	clients, ok := entitlements["com.apple.security.iokit-user-client-class"].([]any)
	if !ok {
		t.Fatal("IOKit capabilities must be a class array")
	}
	found := false
	for _, client := range clients {
		if client == "IOSurfaceRootUserClient" {
			found = true
		}
	}
	if !found {
		t.Fatal("IOSurface allocation permission missing")
	}
}

func TestIOSEntryWrapperIgnoresOtherPlatforms(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "main.go"), []byte("package main\nfunc main(){}\n"), 0600)
	os.WriteFile(filepath.Join(dir, "entry_android.go"), []byte("package main\nfunc AGOVRun(){}\n"), 0600)
	clean, err := iosEntryWrapper(filepath.Join("..", ".."), dir)
	if err != nil {
		t.Fatal(err)
	}
	defer clean()
	files, _ := filepath.Glob(filepath.Join(dir, "agov_entry_*_ios.go"))
	if len(files) != 1 {
		t.Fatal("Android entry incorrectly suppressed iOS bridge")
	}
}

func TestIOSUploadKeepsApplicationBundleMetadata(t *testing.T) {
	t.Chdir(t.TempDir())
	for name, value := range map[string]string{
		"build/ios/script":                                     "arm64-executable",
		"build/ios/Payload/AGScript.app/Info.plist":            "bundle-metadata",
		"resources/data.txt":                                   "project-resource",
		"build/ios/Payload/AGScript.app/models/ocr-v2/det.bin": "native-model",
		"build/ios/Payload/AGScript.app/resources/data.txt":    "old-resource",
	} {
		if err := os.MkdirAll(filepath.Dir(name), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(name, []byte(value), 0600); err != nil {
			t.Fatal(err)
		}
	}
	payload, err := nativeIOSArchive()
	if err != nil {
		t.Fatal(err)
	}
	archive, err := zip.NewReader(bytes.NewReader(payload), int64(len(payload)))
	if err != nil {
		t.Fatal(err)
	}
	found := map[string]bool{}
	for _, file := range archive.File {
		found[file.Name] = true
	}
	for _, name := range []string{"Program.app/AGScript", "Program.app/Info.plist", "Program.app/resources/data.txt", "Program.app/models/ocr-v2/det.bin"} {
		if !found[name] {
			t.Fatalf("missing %s: uploaded UIKit program cannot launch as a bundle", name)
		}
	}
	count := 0
	for _, file := range archive.File {
		if file.Name == "Program.app/resources/data.txt" {
			count++
		}
	}
	if count != 1 {
		t.Fatal("duplicated project resources in upload")
	}
}

func TestIOSEntryWrapperPreservesUserEntry(t *testing.T) {
	dir := t.TempDir()
	original := "package main\nfunc AGOVRun(){}\n"
	path := filepath.Join(dir, "main.go")
	os.WriteFile(path, []byte(original), 0600)
	clean, e := iosEntryWrapper(filepath.Join("..", ".."), dir)
	if e != nil {
		t.Fatal(e)
	}
	clean()
	data, e := os.ReadFile(path)
	if e != nil || string(data) != original {
		t.Fatal("existing entry changed")
	}
}
func TestIOSEntryWrapperCleansGeneratedBridge(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "main.go"), []byte("package main\nfunc main(){}\n"), 0600)
	clean, e := iosEntryWrapper(filepath.Join("..", ".."), dir)
	if e != nil {
		t.Fatal(e)
	}
	matches, _ := filepath.Glob(filepath.Join(dir, "agov_entry_*_ios.go"))
	if len(matches) != 1 {
		t.Fatal(matches)
	}
	data, _ := os.ReadFile(matches[0])
	if !strings.Contains(string(data), "//export AGOVRun") {
		t.Fatal("missing C bridge")
	}
	clean()
	if _, e = os.Stat(matches[0]); !os.IsNotExist(e) {
		t.Fatal("temporary bridge survived cleanup")
	}
}
