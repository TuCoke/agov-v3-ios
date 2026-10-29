package recovery_test

import (
	"os"
	"path/filepath"
	"testing"

	"autogov1/v2/agent/kernel"
)

// 只验证独立日志组件的恢复约束，不连接设备；本轮仅编写，不执行。
func TestFenceSurvivesRestartAndRejectsStaleWriter(t *testing.T) {
	dir := t.TempDir()
	journal, err := kernel.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := journal.AcceptFence(8, "current"); err != nil {
		t.Fatal(err)
	}
	restarted, err := kernel.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := restarted.AcceptFence(7, "late"); err == nil {
		t.Fatal("重启后接受了较早的设备写入")
	}
	if err := restarted.AcceptFence(8, "other"); err == nil {
		t.Fatal("两个不同请求共用了同一写入栅栏")
	}
	if err := restarted.AcceptFence(9, "next"); err != nil {
		t.Fatal(err)
	}
}

func TestBrokenFenceFileFailsClosed(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "write-fence.state"), []byte(`{"version":`), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := kernel.Open(dir); err == nil {
		t.Fatal("损坏的写入栅栏被忽略")
	}
}
