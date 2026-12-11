package transport

import (
	"context"
	"testing"

	"autogov.dev/agov-cloud/shared/protocol"
)

// fakeHarmonyDriver demonstrates zero-change extensibility via Go duck typing:
// implementing only the methods needed automatically enables those capabilities in Manager.
type fakeHarmonyDriver struct {
	lastShell string
	lastPush  string
}

func (f *fakeHarmonyDriver) Platform() protocol.Platform { return protocol.Platform("harmony") }
func (f *fakeHarmonyDriver) Screenshot(_ context.Context, _ *protocol.Device, _ int) ([]byte, string, error) {
	return []byte("PNG"), "image/png", nil
}
func (f *fakeHarmonyDriver) SendInput(_ context.Context, _ *protocol.Device, _ protocol.NormalizedInput) error {
	return nil
}
func (f *fakeHarmonyDriver) QuickAction(_ context.Context, _ *protocol.Device, _ string, _ map[string]any) error {
	return nil
}
func (f *fakeHarmonyDriver) RunShell(_ context.Context, _ *protocol.Device, cmd string) (string, error) {
	f.lastShell = cmd
	return "ok:" + cmd, nil
}
func (f *fakeHarmonyDriver) ListFiles(_ context.Context, _ *protocol.Device, _ string) ([]protocol.FileEntry, error) {
	return []protocol.FileEntry{{Name: "demo.txt"}}, nil
}
func (f *fakeHarmonyDriver) PushFile(_ context.Context, _ *protocol.Device, localPath, remotePath string) error {
	f.lastPush = localPath + "->" + remotePath
	return nil
}
func (f *fakeHarmonyDriver) PullFile(_ context.Context, _ *protocol.Device, _, _ string) error {
	return nil
}
func (f *fakeHarmonyDriver) RemoteFileSHA256(_ context.Context, _ *protocol.Device, _ string) (int64, string, bool) {
	return 0, "", false
}

func TestDuckTypedCustomDriverRegistration(t *testing.T) {
	mgr := NewManager(nil, nil)
	drv := &fakeHarmonyDriver{}
	mgr.RegisterDriver(drv)

	mgr.mu.Lock()
	mgr.devices["hm-01"] = &protocol.Device{ID: "hm-01", Platform: protocol.Platform("harmony"), Online: true}
	mgr.mu.Unlock()

	ctx := context.Background()
	out, err := mgr.RunShell(ctx, "hm-01", "uname -a")
	if err != nil || out != "ok:uname -a" {
		t.Fatalf("RunShell failed: out=%q err=%v", out, err)
	}
	if err := mgr.PushFile(ctx, "hm-01", "a.apk", "/sdcard/a.apk"); err != nil || drv.lastPush != "a.apk->/sdcard/a.apk" {
		t.Fatalf("PushFile failed: %q err=%v", drv.lastPush, err)
	}
	// Optional capability not implemented by fakeHarmonyDriver returns clean error
	if _, err := mgr.CreateVDisplay(ctx, "hm-01", 720, 1280, 320, ""); err == nil {
		t.Fatalf("expected error for unimplemented optional VDisplayDriver")
	}
}
