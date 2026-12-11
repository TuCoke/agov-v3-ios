package main

import (
	"fmt"
	"testing"
	"time"
)

func TestSingleInstanceGuard(t *testing.T) {
	dir := t.TempDir()
	mutexName := fmt.Sprintf("Local\\AGOVCloudTestMutex_%d", time.Now().UnixNano())

	// First acquisition succeeds / 首次获取互斥锁应成功
	g1, _, already, err := acquireSingleInstance(dir, mutexName)
	if err != nil || already || g1 == nil {
		t.Fatalf("first acquire failed: guard=%v already=%v err=%v", g1, already, err)
	}
	g1.WriteURL("http://127.0.0.1:18820")

	// Second acquisition detects existing instance and reads its URL / 第二次应检测到已运行实例并读出其 URL
	g2, existingURL, already2, err2 := acquireSingleInstance(dir, mutexName)
	if err2 != nil || !already2 || g2 != nil {
		t.Fatalf("second acquire should detect existing instance: guard=%v already=%v err=%v", g2, already2, err2)
	}
	if existingURL != "http://127.0.0.1:18820" {
		t.Fatalf("expected existingURL http://127.0.0.1:18820, got %q", existingURL)
	}

	// After Close, acquiring again succeeds / 释放互斥锁后应可重新获取
	g1.Close()
	g3, _, already3, err3 := acquireSingleInstance(dir, mutexName)
	if err3 != nil || already3 || g3 == nil {
		t.Fatalf("re-acquire after close failed: guard=%v already=%v err=%v", g3, already3, err3)
	}
	g3.Close()
}
