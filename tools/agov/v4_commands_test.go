package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestProjectConfigRoundTrip(t *testing.T) {
	dir := t.TempDir()
	cfg, err := loadProjectConfig(dir, "android")
	if err != nil {
		t.Fatalf("load default: %v", err)
	}
	if cfg.Platform != "android" || cfg.ABIs != "arm64-v8a" || !cfg.OnlyUsedSO {
		t.Fatalf("unexpected defaults: %+v", cfg)
	}
	cfg.AppName = "MyBot"
	cfg.PackageName = "dev.agov.mybot"
	cfg.VersionCode = 7
	cfg.WebUI = true
	cfg.Garble = true
	if err := saveProjectConfig(dir, cfg); err != nil {
		t.Fatalf("save: %v", err)
	}
	loaded, err := loadProjectConfig(dir, "android")
	if err != nil {
		t.Fatalf("reload: %v", err)
	}
	if loaded != cfg {
		t.Fatalf("round-trip mismatch:\ngot  %+v\nwant %+v", loaded, cfg)
	}
}

func TestParseDumpsysDisplays(t *testing.T) {
	sample := `
    mOverrideDisplayInfo=DisplayInfo{"Built-in Screen", displayId 0, uniqueId "local:0", app 1080 x 2400, real 1080 x 2400, rotation 0, density 440, layerStack 0}
    mOverrideDisplayInfo=DisplayInfo{"AutoGoVirtual", displayId 2, uniqueId "virtual:2", app 720 x 1280, real 720 x 1280, rotation 1, density 320, layerStack 2}
`
	got := parseDumpsysDisplays(sample)
	if len(got) != 2 {
		t.Fatalf("expected 2 displays, got %d: %+v", len(got), got)
	}
	if got[0].DisplayID != 0 || got[0].Width != 1080 || got[0].Height != 2400 || got[0].DPI != 440 {
		t.Fatalf("unexpected display 0: %+v", got[0])
	}
	if got[1].DisplayID != 2 || got[1].Width != 720 || got[1].Rotation != 1 {
		t.Fatalf("unexpected display 2: %+v", got[1])
	}
}

func TestAndroidTargetSpec(t *testing.T) {
	cases := []struct {
		abi, goarch, target string
		wantErr             bool
	}{
		{"arm64-v8a", "arm64", "aarch64-linux-android25", false},
		{"x86_64", "amd64", "x86_64-linux-android25", false},
		{"x86", "386", "i686-linux-android25", false},
		{"mips64", "", "", true},
	}
	for _, tc := range cases {
		g, ct, err := androidTargetSpec(tc.abi)
		if (err != nil) != tc.wantErr {
			t.Errorf("abi=%q err=%v wantErr=%v", tc.abi, err, tc.wantErr)
		}
		if g != tc.goarch || ct != tc.target {
			t.Errorf("abi=%q got (%q,%q) want (%q,%q)", tc.abi, g, ct, tc.goarch, tc.target)
		}
	}
}

func TestWriteToolchainsManifest(t *testing.T) {
	dir := t.TempDir()
	if err := writeToolchainsManifest(dir, map[string]string{"go": "1.25.1", "ndk": "r27c"}); err != nil {
		t.Fatalf("write manifest: %v", err)
	}
	raw, err := os.ReadFile(filepath.Join(dir, "toolchains.json"))
	if err != nil {
		t.Fatalf("read manifest: %v", err)
	}
	var m ToolchainsManifest
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if m.SchemaVersion != 1 || m.Tools["ndk"] != "r27c" {
		t.Fatalf("unexpected manifest: %+v", m)
	}
}

func TestIsIOSDeviceSerialAndParseOptsFast(t *testing.T) {
	if !isIOSDeviceSerial("00008110-001234567890001E") {
		t.Fatal("expected 8-16 hex UDID to be detected as iOS")
	}
	if !isIOSDeviceSerial("0123456789abcdef0123456789abcdef01234567") {
		t.Fatal("expected 40-hex UDID to be detected as iOS")
	}
	if isIOSDeviceSerial("emulator-5554") || isIOSDeviceSerial("192.168.1.10:5555") {
		t.Fatal("Android serial should not be detected as iOS")
	}
	o := parseOpts([]string{"-d", "-s", "emulator-5554"})
	if !o.fast || o.serial != "emulator-5554" {
		t.Fatalf("unexpected parseOpts: %+v", o)
	}
}

func TestPackProjectSourceZipSkipsSdkAndBuild(t *testing.T) {
	dir := t.TempDir()
	_ = os.WriteFile(filepath.Join(dir, "main.go"), []byte("package main\n"), 0644)
	_ = os.MkdirAll(filepath.Join(dir, "sdk"), 0755)
	_ = os.WriteFile(filepath.Join(dir, "sdk", "stub.go"), []byte("package sdk\n"), 0644)
	_ = os.MkdirAll(filepath.Join(dir, "build"), 0755)
	_ = os.WriteFile(filepath.Join(dir, "build", "out.bin"), []byte("bin"), 0644)

	outZip := filepath.Join(t.TempDir(), "src.zip")
	if err := packProjectSourceZip(dir, outZip); err != nil {
		t.Fatalf("pack zip: %v", err)
	}
	info, err := os.Stat(outZip)
	if err != nil || info.Size() == 0 {
		t.Fatalf("expected non-empty zip, got err=%v", err)
	}
}
