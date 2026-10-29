package selfupdate

import (
	"os"
	"testing"
)

func TestCorruptPendingDoesNotDisappear(t *testing.T) {
	useBin(t)
	if err := os.WriteFile(pendingPath(), []byte("damaged"), 0644); err != nil {
		t.Fatal(err)
	}
	if _, _, err := RollbackIfPendingDetailed(); err == nil {
		t.Fatal("损坏状态未报错")
	}
	if _, err := os.Stat(pendingPath()); err != nil {
		t.Fatal("损坏状态被自动丢弃")
	}
}
func TestRollbackClearsAbsentPreviousVersion(t *testing.T) {
	useBin(t)
	address, digest := servePkg(t, "NEW")
	if _, err := Apply(Pkg{URL: address, SHA256: digest, Version: "202601010000"}); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < maxTries; i++ {
		if _, _, err := RollbackIfPendingDetailed(); err != nil {
			t.Fatal(err)
		}
	}
	rolled, _, err := RollbackIfPendingDetailed()
	if err != nil || !rolled {
		t.Fatalf("回滚失败: %v", err)
	}
	if CurrentVersion() != "" {
		t.Fatal("原版本为空，回滚后却保留新版版本号")
	}
}
func TestNativeExecutableCheckRejectsRawText(t *testing.T) {
	bin := useBin(t)
	if err := validateExecutable(bin, "arm64"); err == nil {
		t.Fatal("普通文本被当成 Android 内核")
	}
}
