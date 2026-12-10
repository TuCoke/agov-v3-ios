package main

import (
	"context"
	"embed"
	"flag"
	"fmt"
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
	addr := flag.String("addr", "127.0.0.1:18820", "listen address (use 127.0.0.1:0 for random port)")
	noOpen := flag.Bool("no-open", false, "do not launch desktop app window automatically")
	flag.Parse()

	cfgDir, err := os.UserConfigDir()
	if err != nil {
		cfgDir = "."
	}
	dataDir := filepath.Join(cfgDir, "AGOVCloud")
	_ = os.MkdirAll(dataDir, 0o755)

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
	url := "http://" + ln.Addr().String()
	log.Printf("AGOV Cloud v4 已启动: %s (数据目录: %s)", url, dataDir)

	httpSrv := &http.Server{Handler: srv.Handler()}
	go func() {
		if err := httpSrv.Serve(ln); err != nil && err != http.ErrServerClosed {
			log.Printf("http server error: %v", err)
		}
	}()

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
