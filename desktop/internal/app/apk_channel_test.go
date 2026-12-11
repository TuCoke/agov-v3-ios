package app

import (
	"os"
	"testing"
)

func TestAPKChannelInjectAndExtract(t *testing.T) {
	apkPath := `E:\Code\agov-cloud\out\AGOVCloud-Agent.apk`
	raw, err := os.ReadFile(apkPath)
	if err != nil {
		t.Skipf("built APK not present at %s: %v", apkPath, err)
	}

	payload := []byte(`{"frpsAddr":"49.235.187.13:7001","frpsToken":"secret-123","userId":"tenantA","allowRelay":false}`)
	injected, err := InjectAPKChannelConfig(raw, payload)
	if err != nil {
		t.Fatalf("InjectAPKChannelConfig failed: %v", err)
	}

	got, err := ExtractAPKChannelConfig(injected)
	if err != nil {
		t.Fatalf("ExtractAPKChannelConfig failed: %v", err)
	}
	if string(got) != string(payload) {
		t.Fatalf("payload mismatch: got %q, want %q", string(got), string(payload))
	}

	// Verify idempotent replacement (injecting a second payload cleanly replaces the first).
	// 验证幂等替换：二次注入新配置应干净覆盖旧配置块。
	payload2 := []byte(`{"frpsAddr":"1.2.3.4:7001","frpsToken":"new-tok","userId":"tenantB","allowRelay":true}`)
	injected2, err := InjectAPKChannelConfig(injected, payload2)
	if err != nil {
		t.Fatalf("second InjectAPKChannelConfig failed: %v", err)
	}
	got2, err := ExtractAPKChannelConfig(injected2)
	if err != nil {
		t.Fatalf("second ExtractAPKChannelConfig failed: %v", err)
	}
	if string(got2) != string(payload2) {
		t.Fatalf("second payload mismatch: got %q, want %q", string(got2), string(payload2))
	}
}
