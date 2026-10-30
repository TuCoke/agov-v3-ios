package selfupdate

import (
	"os"
	"path/filepath"
	"testing"
)

// useBin 建临时目录 + 假的"当前 agent.bin",把 BinPath 指过去,返回 bin 路径。
// 所有辅助文件(.bak/.new/.pending/.ver)都在它旁边。
func useBin(t *testing.T) string {
	t.Helper()
	d := t.TempDir()
	bin := filepath.Join(d, "agent.bin")
	if err := os.WriteFile(bin, []byte("OLD-AGENT-BIN"), 0755); err != nil {
		t.Fatal(err)
	}
	old := binOverride
	binOverride = bin
	t.Cleanup(func() { binOverride = old })
	return bin
}

func TestBinPathAndSiblings(t *testing.T) {
	bin := useBin(t)
	if BinPath() != bin {
		t.Errorf("BinPath 应为 %q,实际 %q", bin, BinPath())
	}
	if BinDir() != filepath.Dir(bin) {
		t.Errorf("BinDir 应为 %q,实际 %q", filepath.Dir(bin), BinDir())
	}
	if bakPath() != bin+".bak" || pendingPath() != bin+".pending" || versionPath() != bin+".ver" {
		t.Error("辅助文件路径应在 bin 旁边")
	}
}

func TestCurrentVersion(t *testing.T) {
	useBin(t)
	if CurrentVersion() != "" {
		t.Errorf("没有版本文件时应返回空,实际 %q", CurrentVersion())
	}
	// 文件里带换行是常态(shell 的 echo 会加),不能因此认不出来。
	if err := os.WriteFile(versionPath(), []byte("202601010000\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if CurrentVersion() != "202601010000" {
		t.Errorf("版本读取/去空白不对: %q", CurrentVersion())
	}
}
