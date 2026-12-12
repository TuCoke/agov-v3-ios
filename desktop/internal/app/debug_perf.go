package app

import (
	"log"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// 轻量性能观测：记录慢请求与并发峰值，用于定位"界面卡住"时的后端阻塞点。
// 仅保存在内存环形缓冲中，不落盘、不依赖 pprof（pprof 另见 /debug/pprof/*）。
type slowEntry struct {
	Path string    `json:"path"`
	Ms   int64     `json:"ms"`
	At   time.Time `json:"at"`
}

type perfStats struct {
	inFlight    int64
	maxInFlight int64
	total       uint64
	mu          sync.Mutex
	slow        []slowEntry // 最多保留 50 条
}

const slowThreshold = 800 * time.Millisecond

// perfMiddleware 统计每个请求的耗时与并发数：
// - 耗时 >800ms 的请求写入慢请求环形缓冲（可通过 /api/debug/slow 查看）
// - inFlight / maxInFlight 用于判断"卡住"是否由请求堆积造成
func (s *Server) perfMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// WebSocket 是长连接（持续十几分钟到小时级），耗时代表连接存活时长而不是阻塞，
		// 不纳入慢请求统计，否则会把正常流式连接误报成卡顿。
		if r.URL.Path == "/ws" || strings.HasPrefix(r.URL.Path, "/ws/") {
			next.ServeHTTP(w, r)
			return
		}
		started := time.Now()
		n := atomic.AddInt64(&s.perf.inFlight, 1)
		atomic.AddUint64(&s.perf.total, 1)
		// 记录并发峰值（CAS 更新，避免锁竞争）
		for {
			cur := atomic.LoadInt64(&s.perf.maxInFlight)
			if n <= cur || atomic.CompareAndSwapInt64(&s.perf.maxInFlight, cur, n) {
				break
			}
		}
		defer func() {
			atomic.AddInt64(&s.perf.inFlight, -1)
			dur := time.Since(started)
			if dur <= slowThreshold {
				return
			}
			path := r.Method + " " + r.URL.Path
			log.Printf("[perf] slow request %s %dms", path, dur.Milliseconds())
			s.perf.mu.Lock()
			s.perf.slow = append(s.perf.slow, slowEntry{Path: path, Ms: dur.Milliseconds(), At: time.Now()})
			if len(s.perf.slow) > 50 {
				s.perf.slow = s.perf.slow[len(s.perf.slow)-50:]
			}
			s.perf.mu.Unlock()
		}()
		next.ServeHTTP(w, r)
	})
}

// perfSnapshot 返回当前性能快照（供 /api/debug/slow）。
func (s *Server) perfSnapshot() map[string]any {
	s.perf.mu.Lock()
	slow := make([]slowEntry, len(s.perf.slow))
	copy(slow, s.perf.slow)
	s.perf.mu.Unlock()
	return map[string]any{
		"inFlight":    atomic.LoadInt64(&s.perf.inFlight),
		"maxInFlight": atomic.LoadInt64(&s.perf.maxInFlight),
		"totalReqs":   atomic.LoadUint64(&s.perf.total),
		"slow":        slow,
	}
}
