package files

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"os"
	"path/filepath"
	"sync"

	"autogov.dev/agov-cloud/shared/protocol"
)

// DeviceFiles is the consumer-defined duck-typed interface satisfied implicitly by *transport.Manager
// (and any lightweight fake in unit tests).
// DeviceFiles 为消费方定义的鸭子类型文件接口，*transport.Manager 与单测 Mock 均可隐式满足。
type DeviceFiles interface {
	ListFiles(ctx context.Context, deviceID, dir string) ([]protocol.FileEntry, error)
	PushFile(ctx context.Context, deviceID, localPath, remotePath string) error
	PullFile(ctx context.Context, deviceID, remotePath, localPath string) error
	RemoteFileSHA256(ctx context.Context, deviceID, remotePath string) (size int64, sha string, ok bool)
}

type Service struct {
	mgr DeviceFiles
}

func NewService(mgr DeviceFiles) *Service {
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
	return s.mgr.ListFiles(ctx, deviceID, dir)
}

type localFileMeta struct {
	size   int64
	sha256 string
}

func computeLocalFileMeta(path string) (localFileMeta, error) {
	f, err := os.Open(path)
	if err != nil {
		return localFileMeta{}, err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return localFileMeta{}, err
	}
	if info.IsDir() {
		return localFileMeta{size: 0}, nil
	}
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return localFileMeta{}, err
	}
	return localFileMeta{
		size:   info.Size(),
		sha256: hex.EncodeToString(h.Sum(nil)),
	}, nil
}

type BatchPushResult struct {
	Errors   map[string]string `json:"errors"`
	Skipped  []string          `json:"skipped"`
	Uploaded []string          `json:"uploaded"`
}

func (s *Service) BatchPush(ctx context.Context, items []protocol.BatchFileAssignItem) map[string]string {
	return s.BatchPushWithOptions(ctx, items, 8).Errors
}

// BatchPushWithOptions pushes files across devices using a bounded worker pool and
// SHA-256 instant-skip (each unique local file is hashed once, and matching remote files are skipped).
// BatchPushWithOptions 使用有界并发池与 SHA-256 秒传机制批量推送文件：
// 每个唯一本地文件仅计算一次哈希，远端哈希一致时自动跳过上传。
func (s *Service) BatchPushWithOptions(ctx context.Context, items []protocol.BatchFileAssignItem, concurrency int) BatchPushResult {
	if concurrency < 1 {
		concurrency = 8
	}
	if concurrency > 32 {
		concurrency = 32
	}

	// Precompute SHA-256 once per unique local file path so 100 devices pushing the same APK only read disk once
	metaCache := make(map[string]localFileMeta)
	for _, it := range items {
		if _, exists := metaCache[it.LocalPath]; !exists {
			if m, err := computeLocalFileMeta(it.LocalPath); err == nil {
				metaCache[it.LocalPath] = m
			}
		}
	}

	res := BatchPushResult{
		Errors:   make(map[string]string),
		Skipped:  []string{},
		Uploaded: []string{},
	}
	sem := make(chan struct{}, concurrency)
	var mu sync.Mutex
	var wg sync.WaitGroup

	for _, item := range items {
		wg.Add(1)
		go func(it protocol.BatchFileAssignItem) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			// SHA-256 instant skip check via duck-typed DeviceFiles
			if meta, hasMeta := metaCache[it.LocalPath]; hasMeta && meta.sha256 != "" {
				rSize, rSha, rOK := s.mgr.RemoteFileSHA256(ctx, it.DeviceID, it.RemotePath)
				if rOK && rSha == meta.sha256 && (rSize < 0 || rSize == meta.size) {
					mu.Lock()
					res.Skipped = append(res.Skipped, it.DeviceID)
					mu.Unlock()
					return
				}
			}

			err := s.mgr.PushFile(ctx, it.DeviceID, it.LocalPath, it.RemotePath)
			mu.Lock()
			if err != nil {
				res.Errors[it.DeviceID] = err.Error()
			} else {
				res.Uploaded = append(res.Uploaded, it.DeviceID)
			}
			mu.Unlock()
		}(item)
	}
	wg.Wait()
	return res
}

func (s *Service) Pull(ctx context.Context, deviceID, remotePath, localPath string) error {
	return s.mgr.PullFile(ctx, deviceID, remotePath, localPath)
}
