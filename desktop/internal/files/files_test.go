package files

import (
	"context"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"autogov.dev/agov-cloud/shared/protocol"
)

type fakeDeviceFiles struct {
	mu       sync.Mutex
	hashes   map[string]string
	pushedTo []string
}

func (f *fakeDeviceFiles) ListFiles(_ context.Context, _, _ string) ([]protocol.FileEntry, error) {
	return nil, nil
}
func (f *fakeDeviceFiles) PushFile(_ context.Context, deviceID, _, _ string) error {
	f.mu.Lock()
	f.pushedTo = append(f.pushedTo, deviceID)
	f.mu.Unlock()
	return nil
}
func (f *fakeDeviceFiles) PullFile(_ context.Context, _, _, _ string) error { return nil }
func (f *fakeDeviceFiles) RemoteFileSHA256(_ context.Context, deviceID, _ string) (int64, string, bool) {
	if h, ok := f.hashes[deviceID]; ok {
		return -1, h, true
	}
	return 0, "", false
}

func TestComputeLocalFileMetaAndInstantSkip(t *testing.T) {
	p := filepath.Join(t.TempDir(), "sample.bin")
	if err := os.WriteFile(p, []byte("agov-cloud-perf"), 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	m, err := computeLocalFileMeta(p)
	if err != nil {
		t.Fatalf("computeLocalFileMeta: %v", err)
	}
	if m.size != 15 || len(m.sha256) != 64 {
		t.Fatalf("unexpected meta: %+v", m)
	}

	fake := &fakeDeviceFiles{
		hashes: map[string]string{
			"dev-same": m.sha256,
			"dev-diff": "0000000000000000000000000000000000000000000000000000000000000000",
		},
	}
	svc := NewService(fake)
	res := svc.BatchPushWithOptions(context.Background(), []protocol.BatchFileAssignItem{
		{DeviceID: "dev-same", LocalPath: p, RemotePath: "/sdcard/sample.bin"},
		{DeviceID: "dev-diff", LocalPath: p, RemotePath: "/sdcard/sample.bin"},
		{DeviceID: "dev-new", LocalPath: p, RemotePath: "/sdcard/sample.bin"},
	}, 4)

	if len(res.Errors) != 0 {
		t.Fatalf("unexpected errors: %+v", res.Errors)
	}
	if len(res.Skipped) != 1 || res.Skipped[0] != "dev-same" {
		t.Fatalf("expected dev-same skipped, got %+v", res.Skipped)
	}
	if len(res.Uploaded) != 2 || len(fake.pushedTo) != 2 {
		t.Fatalf("expected 2 uploaded, got res=%+v pushed=%+v", res.Uploaded, fake.pushedTo)
	}
}
