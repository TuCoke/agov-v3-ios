package ios

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"autogov.dev/agov-cloud/shared/agpkg"
	"autogov.dev/agov-cloud/shared/protocol"
)

type Service struct {
	client *http.Client
}

func NewService() *Service {
	return &Service{
		client: &http.Client{Timeout: 8 * time.Second},
	}
}

func NormalizeHost(host string) string {
	h := strings.TrimSpace(host)
	h = strings.TrimRight(h, "/")
	if h == "" {
		return ""
	}
	if !strings.HasPrefix(h, "http://") && !strings.HasPrefix(h, "https://") {
		if !strings.Contains(h, ":") {
			h += ":8820"
		}
		h = "http://" + h
	}
	return h
}

func (s *Service) request(ctx context.Context, base, token, method, path string, body []byte) ([]byte, string, error) {
	req, err := http.NewRequestWithContext(ctx, method, strings.TrimRight(base, "/")+path, bytes.NewReader(body))
	if err != nil {
		return nil, "", err
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := s.client.Do(req)
	if err != nil {
		return nil, "", err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, 16<<20))
	if err != nil {
		return nil, "", err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return data, resp.Header.Get("Content-Type"), fmt.Errorf("iOS host %s %s -> %d: %s", method, path, resp.StatusCode, strings.TrimSpace(string(data)))
	}
	return data, resp.Header.Get("Content-Type"), nil
}

type StatusResp struct {
	Running  bool   `json:"running"`
	ExitCode int    `json:"exitCode"`
	Version  string `json:"version,omitempty"`
	Model    string `json:"model,omitempty"`
	OS       string `json:"os,omitempty"`
	Width    int    `json:"width,omitempty"`
	Height   int    `json:"height,omitempty"`
}

func (s *Service) Probe(ctx context.Context, host, token string) (*StatusResp, error) {
	cctx, cancel := context.WithTimeout(ctx, 2500*time.Millisecond)
	defer cancel()
	raw, _, err := s.request(cctx, host, token, http.MethodGet, "/v1/status", nil)
	if err != nil {
		return nil, err
	}
	var st StatusResp
	if err := json.Unmarshal(raw, &st); err != nil {
		// Some older AGScript builds return plain text or minimal JSON
		return &StatusResp{}, nil
	}
	return &st, nil
}

func (s *Service) Screenshot(ctx context.Context, host, token string, displayID int) ([]byte, string, error) {
	path := fmt.Sprintf("/v1/screenshot?displayId=%d", displayID)
	data, ct, err := s.request(ctx, host, token, http.MethodGet, path, nil)
	if err != nil {
		return nil, "", err
	}
	if ct == "" {
		ct = "image/jpeg"
	}
	return data, ct, nil
}

func (s *Service) SendInput(ctx context.Context, host, token string, in protocol.NormalizedInput) error {
	raw, _ := json.Marshal(in)
	_, _, err := s.request(ctx, host, token, http.MethodPost, "/v1/input", raw)
	return err
}

func (s *Service) DeployAndRun(ctx context.Context, host, token, pkgPath string, params map[string]any, onLog func(level, line string)) (int, error) {
	stage, err := os.MkdirTemp("", "agov-cloud-ios-*")
	if err != nil {
		return -1, err
	}
	defer os.RemoveAll(stage)

	if err := agpkg.ExtractTo(pkgPath, stage); err != nil {
		return -1, err
	}
	binLocal := filepath.Join(stage, "bin", "ios-arm64")
	if _, err := os.Stat(binLocal); err != nil {
		return -1, errors.New("script package missing bin/ios-arm64")
	}

	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	addFile := func(src, dst string) error {
		f, err := os.Open(src)
		if err != nil {
			return err
		}
		defer f.Close()
		w, err := zw.Create(dst)
		if err != nil {
			return err
		}
		_, err = io.Copy(w, f)
		return err
	}
	if err := addFile(binLocal, "Program.app/AGScript"); err != nil {
		return -1, err
	}
	resDir := filepath.Join(stage, "resources")
	if st, err := os.Stat(resDir); err == nil && st.IsDir() {
		_ = filepath.WalkDir(resDir, func(path string, d os.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return nil
			}
			rel, _ := filepath.Rel(stage, path)
			return addFile(path, "Program.app/"+filepath.ToSlash(rel))
		})
	}
	if params != nil {
		raw, _ := json.Marshal(params)
		w, err := zw.Create("Program.app/resources/task_params.json")
		if err == nil {
			_, _ = w.Write(raw)
		}
	}
	if err := zw.Close(); err != nil {
		return -1, err
	}

	onLog("info", "正在推送 iOS 程序包到 "+host)
	putCtx, putCancel := context.WithTimeout(ctx, 60*time.Second)
	_, _, err = s.request(putCtx, host, token, http.MethodPut, "/v1/program", buf.Bytes())
	putCancel()
	if err != nil {
		return -1, err
	}

	onLog("info", "正在启动 iOS 脚本…")
	if _, _, err := s.request(ctx, host, token, http.MethodPost, "/v1/start", nil); err != nil {
		return -1, err
	}

	offset := 0
	ticker := time.NewTicker(400 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			_ = s.StopScript(context.Background(), host, token)
			return -1, ctx.Err()
		case <-ticker.C:
			if logRaw, _, err := s.request(ctx, host, token, http.MethodGet, "/v1/log", nil); err == nil {
				if len(logRaw) < offset {
					offset = 0
				}
				if len(logRaw) > offset {
					chunk := string(logRaw[offset:])
					offset = len(logRaw)
					for _, line := range strings.Split(strings.TrimRight(chunk, "\r\n"), "\n") {
						if line != "" {
							onLog("info", line)
						}
					}
				}
			}
			st, err := s.Probe(ctx, host, token)
			if err != nil {
				return -1, err
			}
			if !st.Running {
				return st.ExitCode, nil
			}
		}
	}
}

func (s *Service) StopScript(ctx context.Context, host, token string) error {
	cctx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()
	_, _, err := s.request(cctx, host, token, http.MethodPost, "/v1/stop", nil)
	return err
}
