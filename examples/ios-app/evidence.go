//go:build sdkprobe

package main

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

var evidenceKey = regexp.MustCompile("^[a-f0-9]{32}$")

// Only the diagnostic build serves its own test artifacts. The bearer is
// generated on the workstation per run and is never included in the URL.
func evidenceHandler(dir string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		key, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		if r.Method != "GET" || !ok || !evidenceKey.MatchString(key) {
			http.NotFound(w, r)
			return
		}
		var file string
		switch r.URL.Path {
		case "/result":
			file = "sdk-" + key + ".json"
		case "/trace":
			file = "sdk-trace-" + key + ".log"
		case "/clip":
			file = "sdk-" + key + ".h264"
		case "/coverage":
			folder := filepath.Join(dir, "sdk-coverage-"+key)
			entries, err := os.ReadDir(folder)
			if err != nil {
				http.NotFound(w, r)
				return
			}
			var buf bytes.Buffer
			z := zip.NewWriter(&buf)
			for _, e := range entries {
				if !e.Type().IsRegular() || !(strings.HasPrefix(e.Name(), "covmeta.") || strings.HasPrefix(e.Name(), "covcounters.")) {
					continue
				}
				b, err := os.ReadFile(filepath.Join(folder, e.Name()))
				if err != nil {
					http.Error(w, "coverage read failed", 500)
					return
				}
				dst, err := z.Create(e.Name())
				if err == nil {
					_, err = dst.Write(b)
				}
				if err != nil {
					http.Error(w, "coverage archive failed", 500)
					return
				}
			}
			if err := z.Close(); err != nil {
				http.Error(w, "coverage archive failed", 500)
				return
			}
			w.Write(buf.Bytes())
			return
		default:
			http.NotFound(w, r)
			return
		}
		f, err := os.Open(filepath.Join(dir, file))
		if err != nil {
			http.NotFound(w, r)
			return
		}
		defer f.Close()
		if r.URL.Path == "/trace" {
			if st, err := f.Stat(); err == nil && st.Size() > 8192 {
				f.Seek(-8192, io.SeekEnd)
			}
		}
		io.Copy(w, f)
	}
}

func startEvidence(dir string) error {
	l, err := net.Listen("tcp4", "127.0.0.1:48658")
	if err != nil {
		return err
	}
	s := &http.Server{Handler: evidenceHandler(dir), ReadHeaderTimeout: 4 * time.Second, WriteTimeout: 30 * time.Second, IdleTimeout: 4 * time.Second, MaxHeaderBytes: 4096}
	go func() {
		if err := s.Serve(l); err != nil {
			fmt.Println("USB evidence:", err)
		}
	}()
	return nil
}
