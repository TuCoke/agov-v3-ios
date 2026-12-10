package files

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"autogov.dev/agov-cloud/desktop/internal/transport"
	"autogov.dev/agov-cloud/shared/protocol"
)

type Service struct {
	mgr *transport.Manager
}

func NewService(mgr *transport.Manager) *Service {
	return &Service{mgr: mgr}
}

func (s *Service) ListLocal(dir string) ([]protocol.FileEntry, error) {
	if dir == "" {
		home, _ := os.UserHomeDir()
		dir = home
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	out := make([]protocol.FileEntry, 0, len(entries))
	for _, e := range entries {
		info, _ := e.Info()
		var sz int64
		if info != nil {
			sz = info.Size()
		}
		out = append(out, protocol.FileEntry{
			Name:  e.Name(),
			Path:  filepath.Join(dir, e.Name()),
			IsDir: e.IsDir(),
			Size:  sz,
		})
	}
	return out, nil
}

func (s *Service) ListDevice(ctx context.Context, deviceID, dir string) ([]protocol.FileEntry, error) {
	dev, ok := s.mgr.Get(deviceID)
	if !ok {
		return nil, fmt.Errorf("device not found: %s", deviceID)
	}
	if dev.Platform == protocol.PlatformIOS {
		return s.mgr.IOS().ListFiles(ctx, dev.Endpoint, dev.Token, dir)
	}
	return s.mgr.ADB().ListFiles(ctx, dev.Endpoint, dir)
}

func (s *Service) BatchPush(ctx context.Context, items []protocol.BatchFileAssignItem) map[string]string {
	errs := make(map[string]string)
	var mu sync.Mutex
	var wg sync.WaitGroup
	for _, item := range items {
		wg.Add(1)
		go func(it protocol.BatchFileAssignItem) {
			defer wg.Done()
			dev, ok := s.mgr.Get(it.DeviceID)
			if !ok {
				mu.Lock()
				errs[it.DeviceID] = "device not found"
				mu.Unlock()
				return
			}
			var err error
			if dev.Platform == protocol.PlatformIOS {
				err = s.mgr.IOS().UploadFile(ctx, dev.Endpoint, dev.Token, it.LocalPath, it.RemotePath)
			} else {
				err = s.mgr.ADB().PushFile(ctx, dev.Endpoint, it.LocalPath, it.RemotePath)
			}
			if err != nil {
				mu.Lock()
				errs[it.DeviceID] = err.Error()
				mu.Unlock()
			}
		}(item)
	}
	wg.Wait()
	return errs
}

func (s *Service) Pull(ctx context.Context, deviceID, remotePath, localPath string) error {
	dev, ok := s.mgr.Get(deviceID)
	if !ok {
		return fmt.Errorf("device not found: %s", deviceID)
	}
	if dev.Platform == protocol.PlatformIOS {
		return s.mgr.IOS().DownloadFile(ctx, dev.Endpoint, dev.Token, remotePath, localPath)
	}
	return s.mgr.ADB().PullFile(ctx, dev.Endpoint, remotePath, localPath)
}
