package app

import (
	"autogov1/v2/adapters/telemetry"
	"context"
	"errors"
	"log"
	"net/http"
	_ "net/http/pprof"
	"os"
	"os/signal"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
)

var applicationReady atomic.Bool
var httpTelemetry telemetry.HTTP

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
	retentionCtx, stopRetention := context.WithCancel(ctx)
	retentionDone := startArtifactRetention(retentionCtx)
	runtimeLogsDone := startRuntimeLogs(retentionCtx)
	resultsDone := startResultArchiving(retentionCtx)
	defer stopRetention()
	dispatchCtx, stopDispatchRecovery := context.WithCancel(ctx)
	dispatchQ.OnRecoveryError = func(err error) { log.Printf("持久派发恢复暂未完成: %v", err) }
	dispatchRecoveryDone := dispatchQ.StartRecovery(dispatchCtx)
	sharedControlsDone := startSharedControls(dispatchCtx)
	ownershipDone := h.StartOwnershipWatch(dispatchCtx)
	verificationJobsDone := startVerificationJobs(dispatchCtx)
	// 设备锁兜底回收：任务结束/会话结束都没收掉的 unknown 锁，由它按冷却期收掉。
	holdReaperDone := startHoldReaper(dispatchCtx)
	// 内核自动升级的兜底扫描:设备上线时已有即时比对,这里只管"一直在线、中途才空闲下来"的。
	kernelPolicyDone := startKernelPolicySweeper(dispatchCtx)
	defer stopDispatchRecovery()
	server := &http.Server{Addr: addr, Handler: httpTelemetry.Wrap(handler), ReadHeaderTimeout: 10 * time.Second, IdleTimeout: 2 * time.Minute, MaxHeaderBytes: 1 << 20}
	errorsCh := make(chan error, 1)
	applicationReady.Store(true)
	// 【诊断端口,只在配置了才开】卡死类问题(锁顺序、阻塞写)没法靠日志定位,
	// 必须有协程栈。默认不开,运维在 unit 里设 AUTOGO_V2_PPROF_ADDR=127.0.0.1:9099 即可;
	// 只监听本机回环,不对外暴露。卡住时:
	//   curl -s 'http://127.0.0.1:9099/debug/pprof/goroutine?debug=2' > /tmp/g.stack
	// 栈里能直接看到谁持着锁在等谁。
	if pprofAddr := strings.TrimSpace(os.Getenv("AUTOGO_V2_PPROF_ADDR")); pprofAddr != "" {
		go func() {
			log.Printf("[诊断] pprof 监听 %s(/debug/pprof/goroutine?debug=2 可导出全部协程栈)", pprofAddr)
			if err := http.ListenAndServe(pprofAddr, nil); err != nil {
				log.Printf("[诊断] pprof 启动失败: %v", err)
			}
		}()
	}
	go func() { errorsCh <- server.ListenAndServe() }()
	var listenErr error
	select {
	case <-ctx.Done():
	case listenErr = <-errorsCh:
	}
	applicationReady.Store(false)
	stopRetention()
	stopDispatchRecovery()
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
	closeStep("后台业务核对", func(ctx context.Context) error {
		select {
		case <-verificationJobsDone:
			return nil
		case <-ctx.Done():
			return ctx.Err()
		}
	})
	closeStep("证据保留清理", func(ctx context.Context) error {
		select {
		case <-retentionDone:
			return nil
		case <-ctx.Done():
			return ctx.Err()
		}
	})
	closeStep("设备锁回收", func(ctx context.Context) error {
		select {
		case <-holdReaperDone:
			return nil
		case <-ctx.Done():
			return ctx.Err()
		}
	})
	closeStep("成果归档", func(ctx context.Context) error {
		select {
		case <-resultsDone:
			return nil
		case <-ctx.Done():
			return ctx.Err()
		}
	})
	if scheduleWorker != nil {
		closeStep("定时调度", scheduleWorker.Shutdown)
	}
	closeStep("派发队列", dispatchQ.Shutdown)
	if scriptRunner != nil {
		closeStep("JS 执行器", scriptRunner.Shutdown)
	}
	closeStep("派发恢复", func(ctx context.Context) error {
		select {
		case <-dispatchRecoveryDone:
			return nil
		case <-ctx.Done():
			return ctx.Err()
		}
	})
	closeStep("共享设备控制", func(ctx context.Context) error {
		select {
		case <-sharedControlsDone:
			return nil
		case <-ctx.Done():
			return ctx.Err()
		}
	})
	closeStep("设备归属巡检", func(ctx context.Context) error {
		select {
		case <-ownershipDone:
			return nil
		case <-ctx.Done():
			return ctx.Err()
		}
	})
	closeStep("内核策略扫描", func(ctx context.Context) error {
		select {
		case <-kernelPolicyDone:
			return nil
		case <-ctx.Done():
			return ctx.Err()
		}
	})
	closeStep("诊断日志落盘", func(ctx context.Context) error {
		select {
		case <-runtimeLogsDone:
			return nil
		case <-ctx.Done():
			return ctx.Err()
		}
	})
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
