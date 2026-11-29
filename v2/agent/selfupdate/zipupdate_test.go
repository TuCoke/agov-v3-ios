package selfupdate

import (
	"archive/zip"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func mkZip(t *testing.T, dst string, files map[string]string) string {
	t.Helper()
	f, err := os.Create(dst)
	if err != nil {
		t.Fatal(err)
	}
	zw := zip.NewWriter(f)
	for name, body := range files {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(body)); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	f.Close()
	return dst
}

func shaOf(t *testing.T, path string) string {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	h := sha256.New()
	_, _ = io.Copy(h, f)
	return hex.EncodeToString(h.Sum(nil))
}

// 一个完整的"导入 zip → 安装到备槽 → 切版本 → 回滚"流程。
func TestZipInstallSwitchRollback(t *testing.T) {
	root := t.TempDir()
	old := Root
	Root = root
	binOverride = ""
	t.Cleanup(func() { Root = old; binOverride = "" })

	if err := os.MkdirAll(SlotDir("a"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(SlotDir("a"), BinName), []byte("v1"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(SlotDir("a"), BinName+VersionSuffix), []byte("20260101000000"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := WriteActive("a"); err != nil {
		t.Fatal(err)
	}

	zp := mkZip(t, filepath.Join(root, "upd.zip"), map[string]string{
		"agent.bin":          "v2-new-binary",
		"libs/arm64-v8a/libx.so": "x",
	})
	got, err := ApplyZip(ZipPkg{Path: zp, Version: "20260102000000", SHA256: shaOf(t, zp), Require: "arm64-v8a"})
	if err != nil {
		t.Fatalf("ApplyZip: %v", err)
	}
	if got != "20260102000000" {
		t.Fatalf("version = %s", got)
	}
	if ReadActive() != "b" {
		t.Fatalf("active = %s, want b", ReadActive())
	}
	if b, _ := os.ReadFile(filepath.Join(SlotDir("b"), BinName)); string(b) != "v2-new-binary" {
		t.Fatalf("slot b bin = %q", b)
	}
	if _, err := os.Stat(filepath.Join(SlotDir("b"), "libs", "arm64-v8a", "libx.so")); err != nil {
		t.Fatalf("libs 未解出: %v", err)
	}

	// 旧槽保留 → 可切回
	if err := SwitchSlot("a"); err != nil {
		t.Fatalf("SwitchSlot: %v", err)
	}
	if ReadActive() != "a" {
		t.Fatalf("switch 后 active=%s", ReadActive())
	}

	// 再装一次 v3，然后回滚
	zp3 := mkZip(t, filepath.Join(root, "upd3.zip"), map[string]string{"agent.bin": "v3"})
	if _, err := ApplyZip(ZipPkg{Path: zp3, Version: "20260103000000"}); err != nil {
		t.Fatalf("ApplyZip v3: %v", err)
	}
	if _, err := RollbackZip(); err != nil {
		t.Fatalf("RollbackZip: %v", err)
	}
	if ReadActive() != "a" {
		t.Fatalf("回滚后 active=%s, want a", ReadActive())
	}

	vers := InstalledVersions()
	if len(vers) != 2 {
		t.Fatalf("installed = %+v", vers)
	}
}

func TestZipRejectsTraversal(t *testing.T) {
	root := t.TempDir()
	old := Root
	Root = root
	t.Cleanup(func() { Root = old })

	if err := os.MkdirAll(SlotDir("a"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(SlotDir("a"), BinName), []byte("v1"), 0o755); err != nil {
		t.Fatal(err)
	}
	_ = WriteActive("a")

	zp := mkZip(t, filepath.Join(root, "bad.zip"), map[string]string{
		"../evil.sh": "boom",
	})
	if _, err := ApplyZip(ZipPkg{Path: zp, Version: "20260104000000"}); err == nil {
		t.Fatal("目录穿越应被拒绝")
	}
	if ReadActive() != "a" {
		t.Fatalf("失败后 active 不应变化: %s", ReadActive())
	}
}

func TestZipRejectsWrongSHA(t *testing.T) {
	root := t.TempDir()
	old := Root
	Root = root
	t.Cleanup(func() { Root = old })

	_ = os.MkdirAll(SlotDir("a"), 0o755)
	_ = os.WriteFile(filepath.Join(SlotDir("a"), BinName), []byte("v1"), 0o755)
	_ = WriteActive("a")

	zp := mkZip(t, filepath.Join(root, "upd.zip"), map[string]string{"agent.bin": "v2"})
	if _, err := ApplyZip(ZipPkg{Path: zp, Version: "20260105000000", SHA256: "deadbeef"}); err == nil {
		t.Fatal("校验和不匹配应被拒绝")
	}
}
