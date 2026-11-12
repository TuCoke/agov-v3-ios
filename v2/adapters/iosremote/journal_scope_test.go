package iosremote

import (
	"autogov1/v2/agent/kernel"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestJournalDeviceIsolation(t *testing.T) {
	root := t.TempDir()
	cfg := Config{Server: "ws://127.0.0.1:9092/agent", DataDir: root}
	old, e := kernel.Open(filepath.Join(root, "journal"))
	if e != nil {
		t.Fatal(e)
	}
	if e = old.AcceptFence(235, "old-op"); e != nil {
		t.Fatal(e)
	}
	if _, e = openDeviceJournal(cfg, "new"); e == nil {
		t.Fatal("旧日志没有归属时必须拒绝自动迁移")
	}
	b, _ := json.Marshal(legacyJournalOwner{Server: cfg.Server, DeviceID: "old"})
	if e = os.WriteFile(filepath.Join(root, "legacy-journal-owner.json"), b, 0600); e != nil {
		t.Fatal(e)
	}
	fresh, e := openDeviceJournal(cfg, "new")
	if e != nil {
		t.Fatal(e)
	}
	if e = fresh.AcceptFence(1, "new-op"); e != nil {
		t.Fatal(e)
	}
	again, e := openDeviceJournal(cfg, "new")
	if e != nil {
		t.Fatal(e)
	}
	if e = again.AcceptFence(0, "late"); e == nil {
		t.Fatal("重新连接不能清空栅栏")
	}
	original, e := openDeviceJournal(cfg, "old")
	if e != nil {
		t.Fatal(e)
	}
	if e = original.AcceptFence(234, "late-old"); e == nil {
		t.Fatal("旧设备高水位必须保留")
	}
	if scopedJournalDir(root, cfg.Server, "new") == scopedJournalDir(root, cfg.Server+"2", "new") {
		t.Fatal("不同后端不得共享日志")
	}
}
