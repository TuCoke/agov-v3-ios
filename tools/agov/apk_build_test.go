package main

import (
	"archive/zip"
	"os"
	"path/filepath"
	"testing"
)

func TestParseApkTarget(t *testing.T) {
	abis, ok, err := parseApkTarget("apk")
	if err != nil || !ok || len(abis) != 1 || abis[0] != "arm64-v8a" {
		t.Fatalf("apk default failed: abis=%v ok=%v err=%v", abis, ok, err)
	}
	abis, ok, err = parseApkTarget("apk[arm64-v8a, x86_64, x86]")
	if err != nil || !ok || len(abis) != 3 {
		t.Fatalf("multi-abi failed: abis=%v ok=%v err=%v", abis, ok, err)
	}
	if _, ok, err := parseApkTarget("arm64-v8a"); ok || err != nil {
		t.Fatalf("non-apk should return ok=false: ok=%v err=%v", ok, err)
	}
	if _, _, err := parseApkTarget("apk[mips64]"); err == nil {
		t.Fatal("expected error for unsupported ABI")
	}
}

func TestRepackageApkInjectsBinariesAndAssets(t *testing.T) {
	tmp := t.TempDir()
	shellApk := filepath.Join(tmp, "shell.apk")
	f, err := os.Create(shellApk)
	if err != nil {
		t.Fatal(err)
	}
	zw := zip.NewWriter(f)
	w, _ := zw.Create("AndroidManifest.xml")
	_, _ = w.Write([]byte("AGHost"))
	w2, _ := zw.Create("META-INF/CERT.SF")
	_, _ = w2.Write([]byte("old-sig"))
	_ = zw.Close()
	_ = f.Close()

	proj := filepath.Join(tmp, "demo")
	_ = os.MkdirAll(filepath.Join(proj, "resources", "META-INF"), 0755)
	_ = os.WriteFile(filepath.Join(proj, "resources", "META-INF", "agov.toml"), []byte("appName = \"MyApp1\"\n"), 0644)
	_ = os.MkdirAll(filepath.Join(proj, "webui"), 0755)
	_ = os.WriteFile(filepath.Join(proj, "webui", "ui.html"), []byte("<html>ok</html>"), 0644)

	fakeBin := filepath.Join(tmp, "demo-bin")
	_ = os.WriteFile(fakeBin, []byte("ELF-FAKE"), 0755)

	outApk := filepath.Join(tmp, "out.apk")
	cfg := ProjectConfig{AppName: "MyApp1", PackageName: "dev.agov.demo"}
	if err := repackageApk(shellApk, outApk, proj, cfg, map[string]string{"arm64-v8a": fakeBin}, nil); err != nil {
		t.Fatalf("repackageApk: %v", err)
	}

	zr, err := zip.OpenReader(outApk)
	if err != nil {
		t.Fatalf("open outApk: %v", err)
	}
	defer zr.Close()
	entries := map[string]bool{}
	for _, entry := range zr.File {
		entries[entry.Name] = true
	}
	for _, want := range []string{"AndroidManifest.xml", "lib/arm64-v8a/libagov_script.so", "assets/agov.toml", "assets/webui/ui.html"} {
		if !entries[want] {
			t.Errorf("missing expected APK entry %q (have: %v)", want, entries)
		}
	}
	if entries["META-INF/CERT.SF"] {
		t.Error("old signature META-INF/CERT.SF should have been stripped")
	}
}
