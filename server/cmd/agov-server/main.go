package main

import (
	"embed"
	"flag"
	"io/fs"
	"log"
	"net/http"
	"os"
	"path/filepath"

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

	srv := api.New(st, sub)
	log.Printf("AGOV Server 已启动: http://127.0.0.1%s (默认管理员: admin / admin123)", *addr)
	if err := http.ListenAndServe(*addr, srv.Handler()); err != nil {
		log.Fatalf("server stopped: %v", err)
	}
}
