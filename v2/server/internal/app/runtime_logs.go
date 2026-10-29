package app

import (
	"autogov1/v2/adapters/agentws"
	"autogov1/v2/core/audit"
	"autogov1/v2/core/identity/access"
	"autogov1/v2/protocol/compat"
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"strconv"
	"sync"
	"sync/atomic"
	"time"
)

// 诊断日志允许有界降载；安全操作审计继续走同步事务，不能使用此队列代替。
type runtimeLogSink struct {
	mu           sync.Mutex
	closed       bool
	queue        chan audit.RuntimeLog
	queueDropped atomic.Uint64
	storeFailed  atomic.Uint64
	retention    time.Duration
}

var diagnosticLogs *runtimeLogSink

func installRuntimeLogs() {
	days := 14
	if raw := os.Getenv("AUTOGO_V2_LOG_RETENTION_DAYS"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 1 || n > 365 {
			log.Fatal("AUTOGO_V2_LOG_RETENTION_DAYS 必须为 1 到 365")
		}
		days = n
	}
	sink := &runtimeLogSink{queue: make(chan audit.RuntimeLog, 2048), retention: time.Duration(days) * 24 * time.Hour}
	diagnosticLogs = sink
	h.OnLog = func(e proto.LogEntry) {
		entry := audit.RuntimeLog{TenantID: e.TenantID, ID: e.ID, ActorID: e.ActorID, DeviceID: e.DeviceID, At: e.At, Level: e.Level, Text: e.Text}
		sink.mu.Lock()
		defer sink.mu.Unlock()
		if sink.closed {
			sink.queueDropped.Add(1)
			return
		}
		select {
		case sink.queue <- entry:
		default:
			sink.queueDropped.Add(1)
		}
	}
}

func startRuntimeLogs(ctx context.Context) <-chan struct{} {
	done := make(chan struct{})
	sink := diagnosticLogs
	if sink == nil {
		close(done)
		return done
	}
	go func() {
		defer close(done)
		ticker := time.NewTicker(200 * time.Millisecond)
		defer ticker.Stop()
		prune := time.NewTicker(5 * time.Minute)
		defer prune.Stop()
		batch := make([]audit.RuntimeLog, 0, 100)
		flush := func(parent context.Context) {
			if len(batch) == 0 {
				return
			}
			writeCtx, cancel := context.WithTimeout(parent, 3*time.Second)
			err := db.AppendRuntimeLogs(writeCtx, batch, sink.retention)
			cancel()
			if err != nil {
				sink.storeFailed.Add(uint64(len(batch)))
				log.Printf("诊断日志持久化失败，本批 %d 条未确认保存；操作审计不受此队列影响", len(batch))
			}
			batch = batch[:0]
		}
		for {
			select {
			case e := <-sink.queue:
				batch = append(batch, e)
				if len(batch) == 100 {
					flush(ctx)
				}
			case <-ticker.C:
				flush(ctx)
			case <-prune.C:
				cleanCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
				if _, err := db.PruneRuntimeLogs(cleanCtx, 1000); err != nil {
					log.Printf("诊断日志到期清理未完成")
				}
				cancel()
			case <-ctx.Done():
				// 关闭入队与关闭 channel 共用锁，避免并发发送到已关闭队列。
				sink.mu.Lock()
				sink.closed = true
				close(sink.queue)
				sink.mu.Unlock()
				drainCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
				defer cancel()
				for e := range sink.queue {
					if drainCtx.Err() != nil {
						sink.storeFailed.Add(1)
						continue
					}
					batch = append(batch, e)
					if len(batch) == 100 {
						flush(drainCtx)
					}
				}
				flush(drainCtx)
				return
			}
		}
	}()
	return done
}

func handleRuntimeLogs(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "请求方法不支持", 405)
		return
	}
	actor := identityOf(r.Context())
	if actor.TenantID == "" || !actor.Can(perm.AuditView) {
		http.Error(w, "无权查看诊断日志", 403)
		return
	}
	device := r.URL.Query().Get("deviceId")
	visible := func(id string) bool {
		if hub.DeviceScopeResolver == nil {
			return false
		}
		tenant, group := hub.DeviceScopeResolver(id)
		return tenant == actor.TenantID && actor.CanTouchDevice(tenant, group)
	}
	if device != "" && !visible(device) {
		http.Error(w, "设备不存在或无权访问", 404)
		return
	}
	before, err := strconv.ParseInt(r.URL.Query().Get("beforeAt"), 10, 64)
	if r.URL.Query().Get("beforeAt") != "" && (err != nil || before < 1) {
		http.Error(w, "日志游标无效", 400)
		return
	}
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	page, err := db.RuntimeLogs(r.Context(), actor.TenantID, device, before, r.URL.Query().Get("beforeId"), limit)
	if err != nil {
		http.Error(w, "诊断日志读取失败", 503)
		return
	}
	items := page.Items[:0]
	for _, entry := range page.Items {
		if entry.DeviceID != "" {
			if !visible(entry.DeviceID) {
				continue
			}
		} else if entry.ActorID != "" {
			if entry.ActorID != actor.UserID {
				continue
			}
		} else if actor.Scope != perm.ScopeAll {
			continue
		}
		items = append(items, entry)
	}
	page.Items = items
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "private, no-store")
	// 本实例丢失计数只对平台管理员显示，不能向租户泄露全平台负载。
	var diagnostics any
	if actor.PlatformAdmin && diagnosticLogs != nil {
		diagnostics = map[string]any{"scope": "current-instance", "queueDropped": diagnosticLogs.queueDropped.Load(), "storeUnconfirmed": diagnosticLogs.storeFailed.Load()}
	}
	_ = json.NewEncoder(w).Encode(struct {
		audit.RuntimeLogPage
		Diagnostics any `json:"diagnostics,omitempty"`
	}{page, diagnostics})
}
