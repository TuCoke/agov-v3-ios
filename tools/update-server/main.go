package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

type ReleaseInfo struct {
	App         string `json:"app"`
	ABI         string `json:"abi"`
	Version     string `json:"version"`
	SHA256      string `json:"sha256"`
	Size        int64  `json:"size"`
	DownloadURL string `json:"downloadUrl"`
}

func fileSHA256(path string) (string, int64, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", 0, err
	}
	defer f.Close()
	h := sha256.New()
	n, err := io.Copy(h, f)
	if err != nil {
		return "", 0, err
	}
	return hex.EncodeToString(h.Sum(nil)), n, nil
}

func safeSegment(s string) bool {
	return s != "" && !strings.ContainsAny(s, `/\..`)
}

func main() {
	addr := flag.String("addr", ":8090", "listen address")
	root := flag.String("dir", "./releases", "directory layout: <dir>/<app>/<abi>/<version>/payload.bin")
	flag.Parse()

	mux := http.NewServeMux()
	mux.HandleFunc("/api/check", func(w http.ResponseWriter, r *http.Request) {
		app := r.URL.Query().Get("app")
		abi := r.URL.Query().Get("abi")
		if !safeSegment(app) || !safeSegment(abi) {
			http.Error(w, "invalid app or abi", http.StatusBadRequest)
			return
		}
		abiDir := filepath.Join(*root, app, abi)
		entries, err := os.ReadDir(abiDir)
		if err != nil {
			http.Error(w, "no release found", http.StatusNotFound)
			return
		}
		latest := ""
		for _, e := range entries {
			if e.IsDir() && e.Name() > latest {
				latest = e.Name()
			}
		}
		if latest == "" {
			http.Error(w, "no release found", http.StatusNotFound)
			return
		}
		payload := filepath.Join(abiDir, latest, "payload.bin")
		sum, size, err := fileSHA256(payload)
		if err != nil {
			http.Error(w, "payload unavailable", http.StatusNotFound)
			return
		}
		info := ReleaseInfo{
			App:         app,
			ABI:         abi,
			Version:     latest,
			SHA256:      sum,
			Size:        size,
			DownloadURL: fmt.Sprintf("/api/download/%s/%s/%s/payload.bin", app, abi, latest),
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(info)
	})
	mux.Handle("/api/download/", http.StripPrefix("/api/download/", http.FileServer(http.Dir(*root))))

	log.Printf("agov update-server listening on %s (root=%s)", *addr, *root)
	log.Fatal(http.ListenAndServe(*addr, mux))
}
