package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
)

var applicationReady atomic.Bool

func handleHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		http.Error(w, "请求方法不支持", 405)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write([]byte(`{"status":"alive"}`))
}

func handleReady(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		http.Error(w, "请求方法不支持", 405)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), time.Second)
	defer cancel()
	if !applicationReady.Load() || db == nil || db.Ping(ctx) != nil {
		http.Error(w, "not ready", 503)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write([]byte(`{"status":"ready"}`))
}

// serveApplication 在收到停止信号后先撤销就绪状态，再取消执行并关闭长连接。
func serveApplication(addr string, handler http.Handler) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	server := &http.Server{Addr: addr, Handler: handler, ReadHeaderTimeout: 10 * time.Second, IdleTimeout: 2 * time.Minute, MaxHeaderBytes: 1 << 20}
	errorsCh := make(chan error, 1)
	applicationReady.Store(true)
	go func() { errorsCh <- server.ListenAndServe() }()
	var listenErr error
	select {
	case <-ctx.Done():
	case listenErr = <-errorsCh:
	}
	applicationReady.Store(false)
	h.Close()
	rtr.StopBackground()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	var pending sync.WaitGroup
	closeStep := func(name string, fn func(context.Context) error) {
		pending.Add(1)
		go func() {
			defer pending.Done()
			if err := fn(shutdownCtx); err != nil {
				log.Printf("关闭%s未完成: %v", name, err)
			}
		}()
	}
	closeStep("HTTP服务", server.Shutdown)
	if scheduleWorker != nil {
		closeStep("定时调度", scheduleWorker.Shutdown)
	}
	closeStep("派发队列", dispatchQ.Shutdown)
	closeStep("任务执行", rtr.TaskManager().Shutdown)
	closeStep("AI执行", rtr.BrainManager().Shutdown)
	if operations != nil {
		closeStep("工具执行", operations.Shutdown)
	}
	pending.Wait()
	if errors.Is(listenErr, http.ErrServerClosed) {
		return nil
	}
	return listenErr
}
