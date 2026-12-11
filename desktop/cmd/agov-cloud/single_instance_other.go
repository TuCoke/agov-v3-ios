//go:build !windows

package main

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// SingleInstanceGuard prevents multiple concurrent AGOV Cloud desktop instances on non-Windows platforms.
// SingleInstanceGuard 在非 Windows 平台上通过健康探测与地址文件防止多开。
type SingleInstanceGuard struct {
	urlFile string
}

func acquireSingleInstance(dataDir, _ string) (*SingleInstanceGuard, string, bool, error) {
	urlFile := filepath.Join(dataDir, "instance.url")
	if b, err := os.ReadFile(urlFile); err == nil {
		existingURL := strings.TrimSpace(string(b))
		if existingURL != "" {
			cli := &http.Client{Timeout: 800 * time.Millisecond}
			if resp, err := cli.Get(strings.TrimRight(existingURL, "/") + "/api/health"); err == nil {
				resp.Body.Close()
				return nil, existingURL, true, nil
			}
		}
	}
	return &SingleInstanceGuard{urlFile: urlFile}, "", false, nil
}

func (g *SingleInstanceGuard) WriteURL(url string) {
	if g == nil || g.urlFile == "" {
		return
	}
	_ = os.WriteFile(g.urlFile, []byte(url), 0o600)
}

func (g *SingleInstanceGuard) Close() {
	if g != nil && g.urlFile != "" {
		_ = os.Remove(g.urlFile)
	}
}

func focusExistingInstance(existingURL string) {
	if existingURL != "" {
		openDesktopWindow(existingURL)
	}
}
