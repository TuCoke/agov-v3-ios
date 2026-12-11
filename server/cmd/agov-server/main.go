package main

import (
	"context"
	"embed"
	"flag"
	"io/fs"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"autogov.dev/agov-cloud/server/internal/api"
	"autogov.dev/agov-cloud/server/internal/db"
)

//go:embed all:dist
var adminDist embed.FS

func main() {
	addr := flag.String("addr", ":18880", "listen address")
	dataDir := flag.String("data", "./data", "data directory")
	flag.Parse()

	_ = os.MkdirAll(*dataDir, 0o755)
	st, err := db.Open(filepath.Join(*dataDir, "agov-server.db"))
	if err != nil {
		log.Fatalf("open server db: %v", err)
	}
	defer st.Close()

	sub, err := fs.Sub(adminDist, "dist")
	if err != nil {
		log.Fatalf("admin web assets missing: %v", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		st.Cleanup()
		tk := time.NewTicker(30 * time.Minute)
		defer tk.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-tk.C:
				st.Cleanup()
			}
		}
	}()

	srv := api.New(st, sub)
	httpSrv := &http.Server{
		Addr:              *addr,
		Handler:           srv.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		log.Printf("AGOV Server 已启动: http://127.0.0.1%s (默认管理员: admin / admin123，可用 AGOV_ADMIN_PASSWORD 覆盖)", *addr)
		if err := httpSrv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server stopped: %v", err)
		}
	}()

	<-ctx.Done()
	shutCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = httpSrv.Shutdown(shutCtx)
}
