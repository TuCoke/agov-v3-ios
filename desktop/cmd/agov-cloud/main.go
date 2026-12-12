package main

import (
	"context"
	"embed"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"syscall"
	"time"

	"autogov.dev/agov-cloud/desktop/internal/app"
)

//go:embed all:dist
var embeddedDist embed.FS

func main() {
	addr := flag.String("addr", "0.0.0.0:18820", "listen address (use 0.0.0.0:18820 for LAN APK QR download, 127.0.0.1:0 for random port)")
	noOpen := flag.Bool("no-open", false, "do not launch desktop app window automatically")
	flag.Parse()

	cfgDir, err := os.UserConfigDir()
	if err != nil {
		cfgDir = "."
	}
	dataDir := filepath.Join(cfgDir, "AGOVCloud")
	_ = os.MkdirAll(dataDir, 0o755)

	// 桌面端以 windowsgui 子系统编译（无控制台黑窗），因此日志统一写入数据目录文件：
	// %APPDATA%\AGOVCloud\agov-cloud.log
	// 单文件超过 5MB 时启动阶段截断重建，避免长期运行无限增长。
	logPath := filepath.Join(dataDir, "agov-cloud.log")
	if lf, lerr := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644); lerr == nil {
		if st, serr := lf.Stat(); serr == nil && st.Size() > 5<<20 {
			_ = lf.Truncate(0)
			_, _ = lf.Seek(0, 0)
		}
		log.SetOutput(io.MultiWriter(lf, os.Stderr))
		log.SetFlags(log.LstdFlags)
	}
	log.Printf("=== AGOV Cloud v4 启动 (日志文件: %s) ===", logPath)

	// Acquire OS single-instance lock before opening SQLite to prevent duplicate processes & DB contention.
	// 在打开 SQLite 前先获取系统级单实例互斥锁，彻底防止双开进程与数据库冲突。
	guard, existingURL, alreadyRunning, err := acquireSingleInstance(dataDir, `Local\AGOVCloudV4SingleInstance`)
	if err != nil {
		log.Printf("warning: single-instance mutex check failed: %v", err)
	} else if alreadyRunning {
		log.Printf("AGOV Cloud 已在运行 (%s)，正在唤起已有窗口并退出重复实例", existingURL)
		if !*noOpen {
			focusExistingInstance(existingURL)
		}
		return
	}
	defer guard.Close()

	subFS, err := fs.Sub(embeddedDist, "dist")
	if err != nil {
		log.Fatalf("embedded frontend missing: %v", err)
	}

	srv, err := app.NewServer(dataDir, subFS)
	if err != nil {
		log.Fatalf("init AGOV Cloud server: %v", err)
	}
	defer srv.Close()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	srv.Transport.StartLoop(ctx)
	srv.StartCloudHeartbeat(ctx)

	ln, err := net.Listen("tcp", *addr)
	if err != nil {
		// Fallback to random port if default port is busy
		ln, err = net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			log.Fatalf("listen failed: %v", err)
		}
	}
	// Normalize wildcard listen address (0.0.0.0 / ::) to 127.0.0.1 for local desktop window URL.
	// 将通配监听地址（0.0.0.0 / ::）规范化为 127.0.0.1，确保 Edge 桌面窗口正常打开。
	listenHost, listenPort, _ := net.SplitHostPort(ln.Addr().String())
	if listenHost == "" || listenHost == "::" || listenHost == "0.0.0.0" {
		listenHost = "127.0.0.1"
	}
	url := fmt.Sprintf("http://%s:%s", listenHost, listenPort)
	guard.WriteURL(url)
	log.Printf("AGOV Cloud v4 已启动: %s (监听: %s, 数据目录: %s)", url, ln.Addr().String(), dataDir)

	// 明确设置连接超时：避免慢客户端/半开连接长期占用 fd 与 handler goroutine，
	// 造成"看起来卡住"（WebSocket 升级后会 hijack，不受这些超时影响）。
	httpSrv := &http.Server{
		Handler:           srv.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       120 * time.Second,
	}
	go func() {
		if err := httpSrv.Serve(ln); err != nil && err != http.ErrServerClosed {
			log.Printf("http server error: %v", err)
		}
	}()

	// 清理上次异常退出/更新重启残留的旧 UI 窗口，
	// 保证桌面上始终只有一个 AGOV Cloud 界面窗口。
	if closed := closeStaleAppWindows("AGOV Cloud"); closed > 0 {
		log.Printf("已关闭 %d 个残留旧窗口", closed)
	}

	if !*noOpen {
		go openDesktopWindow(url)
	}

	<-ctx.Done()
	shutCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	_ = httpSrv.Shutdown(shutCtx)
}

func openDesktopWindow(url string) {
	time.Sleep(350 * time.Millisecond)
	if runtime.GOOS == "windows" {
		// Prefer Edge App Mode for a native frameless desktop app experience (same WebView2 engine)
		for _, edge := range []string{
			`C:\Program Files (x86)\Microsoft\Edge\Application\msedge.exe`,
			`C:\Program Files\Microsoft\Edge\Application\msedge.exe`,
		} {
			if _, err := os.Stat(edge); err == nil {
				cmd := exec.Command(edge, "--app="+url, "--window-size=1440,900")
				if err := cmd.Start(); err == nil {
					return
				}
			}
		}
		_ = exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
		return
	}
	fmt.Printf("Open %s in your browser\n", url)
}
