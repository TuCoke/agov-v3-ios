package media

import (
	"context"
	"math/rand/v2"
	"sync"
	"time"

	"autogov.dev/agov-cloud/desktop/internal/transport"
	"autogov.dev/agov-cloud/shared/protocol"
)

type cachedFrame struct {
	data        []byte
	contentType string
	capturedAt  time.Time
}

type Service struct {
	mgr   *transport.Manager
	mu    sync.RWMutex
	cache map[string]cachedFrame
}

func NewService(mgr *transport.Manager) *Service {
	return &Service{
		mgr:   mgr,
		cache: make(map[string]cachedFrame),
	}
}

func (s *Service) GetFrame(ctx context.Context, deviceID string, displayID int, maxAge time.Duration) ([]byte, string, error) {
	if maxAge <= 0 {
		maxAge = 350 * time.Millisecond
	}
	s.mu.RLock()
	if f, ok := s.cache[deviceID]; ok && time.Since(f.capturedAt) < maxAge {
		s.mu.RUnlock()
		return f.data, f.contentType, nil
	}
	s.mu.RUnlock()

	data, ct, err := s.mgr.Screenshot(ctx, deviceID, displayID)
	if err != nil {
		return nil, "", err
	}
	s.mu.Lock()
	s.cache[deviceID] = cachedFrame{data: data, contentType: ct, capturedAt: time.Now()}
	s.mu.Unlock()
	return data, ct, nil
}

// BroadcastInput sends normalized input to 1..N devices concurrently with optional random jitter & coordinate micro-offset.
func (s *Service) BroadcastInput(ctx context.Context, req protocol.SyncInputRequest) map[string]string {
	errs := make(map[string]string)
	var mu sync.Mutex
	var wg sync.WaitGroup

	for i, devID := range req.DeviceIDs {
		wg.Add(1)
		go func(idx int, id string) {
			defer wg.Done()
			in := req.Input
			// First device (master) executes immediately; follower devices apply optional anti-bot jitter & micro-offset.
			if idx > 0 {
				if in.JitterMs > 0 {
					delay := time.Duration(rand.IntN(in.JitterMs+1)) * time.Millisecond
					select {
					case <-ctx.Done():
						return
					case <-time.After(delay):
					}
				}
				if in.OffsetPct > 0 && (in.Action == "tap" || in.Action == "swipe") {
					dx := (rand.Float64()*2 - 1) * in.OffsetPct
					dy := (rand.Float64()*2 - 1) * in.OffsetPct
					in.X += dx
					in.Y += dy
					if in.Action == "swipe" {
						in.X2 += dx
						in.Y2 += dy
					}
				}
			}
			if err := s.mgr.SendInput(ctx, id, in); err != nil {
				mu.Lock()
				errs[id] = err.Error()
				mu.Unlock()
			}
		}(i, devID)
	}
	wg.Wait()
	return errs
}
