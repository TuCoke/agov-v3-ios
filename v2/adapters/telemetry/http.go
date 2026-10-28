// Package telemetry 提供有界 HTTP 指标和关联标识；不以 URL、用户或租户作为无限增长标签。
package telemetry

import (
	"bufio"
	"context"
	"crypto/rand"
	"fmt"
	"net"
	"net/http"
	"sync/atomic"
	"time"
)

type requestKey struct{}

func RequestID(ctx context.Context) string { id, _ := ctx.Value(requestKey{}).(string); return id }

type HTTP struct {
	requests atomic.Uint64
	active   atomic.Int64
	elapsed  atomic.Uint64
	classes  [6]atomic.Uint64
}
type writer struct {
	http.ResponseWriter
	status int
}

func (w *writer) Unwrap() http.ResponseWriter { return w.ResponseWriter }
func (w *writer) WriteHeader(status int) {
	if w.status == 0 {
		w.status = status
		w.ResponseWriter.WriteHeader(status)
	}
}
func (w *writer) Write(body []byte) (int, error) {
	if w.status == 0 {
		w.WriteHeader(200)
	}
	return w.ResponseWriter.Write(body)
}
func (w *writer) Flush() {
	if w.status == 0 {
		w.WriteHeader(200)
	}
	_ = http.NewResponseController(w.ResponseWriter).Flush()
}
func (w *writer) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	conn, rw, err := http.NewResponseController(w.ResponseWriter).Hijack()
	if err == nil {
		w.status = 101
	}
	return conn, rw, err
}

func (m *HTTP) Wrap(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		m.active.Add(1)
		m.requests.Add(1)
		response := &writer{ResponseWriter: w}
		defer func() {
			m.active.Add(-1)
			m.elapsed.Add(uint64(time.Since(start).Microseconds()))
			status := response.status
			if status == 0 {
				status = 200
			}
			if status/100 >= 0 && status/100 < len(m.classes) {
				m.classes[status/100].Add(1)
			}
		}()
		id := "req" + rand.Text()
		w.Header().Set("X-Request-ID", id)
		next.ServeHTTP(response, r.WithContext(context.WithValue(r.Context(), requestKey{}, id)))
	})
}
func (m *HTTP) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; version=0.0.4")
	fmt.Fprintf(w, "agent_http_requests_total %d\nagent_http_active %d\nagent_http_duration_seconds_sum %.6f\n", m.requests.Load(), m.active.Load(), float64(m.elapsed.Load())/1e6)
	for i := 1; i < len(m.classes); i++ {
		fmt.Fprintf(w, "agent_http_responses_total{class=\"%dxx\"} %d\n", i, m.classes[i].Load())
	}
}
