package agpkg

import (
	"os"
	"path/filepath"
	"testing"

	"autogov.dev/agov-cloud/shared/protocol"
)

func TestBuildInspectAndExtract(t *testing.T) {
	dir := t.TempDir()
	pkgPath := filepath.Join(dir, "demo.agpkg")
	manifest := protocol.ScriptManifest{
		ID:        "demo-script",
		Name:      "演示脚本",
		Version:   "1.0.0",
		Platforms: []string{"android-arm64", "ios-arm64"},
	}
	schema := map[string]any{
		"type": "object",
		"properties": map[string]any{
			"keyword": map[string]any{"type": "string", "title": "关键词"},
		},
	}
	files := map[string][]byte{
		"bin/android-arm64":        []byte("android-elf-binary"),
		"bin/ios-arm64":            []byte("ios-macho-binary"),
		"resources/config.json":    []byte(`{"hello":"world"}`),
	}

	if err := Build(pkgPath, manifest, schema, files); err != nil {
		t.Fatalf("Build failed: %v", err)
	}
	pkg, err := Inspect(pkgPath)
	if err != nil {
		t.Fatalf("Inspect failed: %v", err)
	}
	if pkg.Manifest.ID != "demo-script" || pkg.Manifest.SHA256 == "" {
		t.Fatalf("unexpected manifest: %+v", pkg.Manifest)
	}
	if pkg.ParamsSchema == nil {
		t.Fatalf("expected params schema")
	}

	outDir := filepath.Join(dir, "unpacked")
	if err := ExtractTo(pkgPath, outDir); err != nil {
		t.Fatalf("ExtractTo failed: %v", err)
	}
	got, err := os.ReadFile(filepath.Join(outDir, "resources", "config.json"))
	if err != nil || string(got) != `{"hello":"world"}` {
		t.Fatalf("unexpected extracted resource: %q err=%v", string(got), err)
	}
}
