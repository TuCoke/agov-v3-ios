// Package eventstream 从持久事件源提供 SSE，不依赖进程内消息队列保证续传。
package eventstream

import (
	"autogov1/v2/core/events"
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"
)

type Stream struct {
	Read      events.Read
	Authorize events.Authorize
}

func (s Stream) Serve(w http.ResponseWriter, r *http.Request, tenant, resource string) {
	if r.Method != http.MethodGet {
		http.Error(w, "请求方法不支持", 405)
		return
	}
	after := int64(0)
	if cursor := r.Header.Get("Last-Event-ID"); cursor != "" {
		var err error
		after, err = strconv.ParseInt(cursor, 10, 64)
		if err != nil || after < 0 {
			http.Error(w, "事件游标无效", 400)
			return
		}
	}
	if s.Read == nil || s.Authorize == nil || !s.Authorize(r.Context(), tenant, resource) {
		http.Error(w, "资源不存在或无权访问", 404)
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "private, no-store")
	w.Header().Set("X-Accel-Buffering", "no")
	controller := http.NewResponseController(w)
	_ = controller.SetWriteDeadline(time.Now().Add(5 * time.Second))
	if _, err := fmt.Fprint(w, ": connected\nretry: 1000\n\n"); err != nil {
		return
	}
	if controller.Flush() != nil {
		return
	}
	_ = controller.SetWriteDeadline(time.Time{})
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	end := time.NewTimer(time.Hour)
	defer end.Stop()
	heartbeat := time.NewTicker(15 * time.Second)
	defer heartbeat.Stop()
	for {
		if !s.Authorize(r.Context(), tenant, resource) {
			return
		}
		items, err := s.Read(r.Context(), tenant, resource, after)
		if err != nil {
			return
		}
		for _, item := range items {
			var compact bytes.Buffer
			if json.Compact(&compact, item.Data) != nil {
				return
			}
			if item.Sequence <= after || !s.Authorize(r.Context(), tenant, resource) {
				return
			}
			_ = controller.SetWriteDeadline(time.Now().Add(5 * time.Second))
			if _, err = fmt.Fprintf(w, "id: %d\nevent: %s\ndata: %s\n\n", item.Sequence, item.Kind, compact.Bytes()); err != nil {
				return
			}
			after = item.Sequence
		}
		if len(items) > 0 {
			if controller.Flush() != nil {
				return
			}
			_ = controller.SetWriteDeadline(time.Time{})
		}
		if len(items) >= 100 {
			continue
		}
		select {
		case <-r.Context().Done():
			return
		case <-end.C:
			return
		case <-ticker.C:
		case <-heartbeat.C:
			_ = controller.SetWriteDeadline(time.Now().Add(5 * time.Second))
			if _, err := fmt.Fprint(w, ": keepalive\n\n"); err != nil {
				return
			}
			if controller.Flush() != nil {
				return
			}
			_ = controller.SetWriteDeadline(time.Time{})
		}
	}
}
