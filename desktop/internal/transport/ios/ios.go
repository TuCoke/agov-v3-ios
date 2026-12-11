package ios

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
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
	Running  bool                   `json:"running"`
	ExitCode int                    `json:"exitCode"`
	Version  string                 `json:"version,omitempty"`
	Model    string                 `json:"model,omitempty"`
	OS       string                 `json:"os,omitempty"`
	WifiIP   string                 `json:"wifiIp,omitempty"`
	Battery  int                    `json:"battery,omitempty"`
	Width    int                    `json:"width,omitempty"`
	Height   int                    `json:"height,omitempty"`
	Displays []protocol.DisplayInfo `json:"displays,omitempty"`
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

func (s *Service) StreamFrames(ctx context.Context, host, token string, displayID, maxWidth, quality, fps int, onFrame func([]byte)) error {
	base := strings.TrimRight(NormalizeHost(host), "/")
	u := fmt.Sprintf("%s/v1/stream?displayId=%d&maxWidth=%d&quality=%d&fps=%d", base, displayID, maxWidth, quality, fps)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return err
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	cli := &http.Client{}
	resp, err := cli.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("ios stream status %d", resp.StatusCode)
	}
	var hdr [4]byte
	for {
		if _, err := io.ReadFull(resp.Body, hdr[:]); err != nil {
			return err
		}
		n := binary.BigEndian.Uint32(hdr[:])
		if n == 0 || n > 8<<20 {
			return fmt.Errorf("invalid ios frame length: %d", n)
		}
		frame := make([]byte, n)
		if _, err := io.ReadFull(resp.Body, frame); err != nil {
			return err
		}
		onFrame(frame)
	}
}

func (s *Service) OpenH264Stream(ctx context.Context, host, token string, displayID, size, bitrate, fps int) (io.ReadCloser, error) {
	base := strings.TrimRight(NormalizeHost(host), "/")
	u := fmt.Sprintf("%s/v1/h264?displayId=%d&size=%d&bitrate=%d&fps=%d&framed=1", base, displayID, size, bitrate, fps)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	cli := &http.Client{}
	resp, err := cli.Do(req)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		return nil, fmt.Errorf("ios h264 status %d", resp.StatusCode)
	}
	return resp.Body, nil
}

func (s *Service) OpenAudioStream(ctx context.Context, host, token string) (io.ReadCloser, error) {
	base := strings.TrimRight(NormalizeHost(host), "/")
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+"/v1/audio", nil)
	if err != nil {
		return nil, err
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	cli := &http.Client{}
	resp, err := cli.Do(req)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		return nil, fmt.Errorf("ios audio status %d", resp.StatusCode)
	}
	return resp.Body, nil
}

func (s *Service) ListPackages(ctx context.Context, host, token string, includeSystem bool) ([]protocol.AppPackage, error) {
	q := "0"
	if includeSystem {
		q = "1"
	}
	raw, _, err := s.request(ctx, host, token, http.MethodGet, "/v1/apps?system="+q, nil)
	if err != nil {
		return nil, err
	}
	var list []protocol.AppPackage
	if err := json.Unmarshal(raw, &list); err != nil {
		return nil, err
	}
	return list, nil
}

func (s *Service) AppAction(ctx context.Context, host, token, action, pkg string, displayID int) (string, error) {
	body, _ := json.Marshal(map[string]any{"action": action, "packageName": pkg, "displayId": displayID})
	raw, _, err := s.request(ctx, host, token, http.MethodPost, "/v1/app/action", body)
	if err != nil {
		return "", err
	}
	var resp struct {
		OK     bool   `json:"ok"`
		Output string `json:"output"`
		Error  string `json:"error"`
	}
	_ = json.Unmarshal(raw, &resp)
	if !resp.OK && resp.Error != "" {
		return resp.Output, errors.New(resp.Error)
	}
	return resp.Output, nil
}

func (s *Service) RunShell(ctx context.Context, host, token, command string) (string, error) {
	body, _ := json.Marshal(map[string]any{"command": command, "timeoutMs": 20000})
	raw, _, err := s.request(ctx, host, token, http.MethodPost, "/v1/shell", body)
	if err != nil {
		return "", err
	}
	var resp struct {
		OK     bool   `json:"ok"`
		Output string `json:"output"`
		Error  string `json:"error"`
	}
	_ = json.Unmarshal(raw, &resp)
	if !resp.OK && resp.Error != "" {
		return resp.Output, errors.New(resp.Error)
	}
	return resp.Output, nil
}

func (s *Service) CreateVDisplay(ctx context.Context, host, token string, width, height, dpi int, appBundle string) (*protocol.DisplayInfo, error) {
	body, _ := json.Marshal(map[string]any{"width": width, "height": height, "dpi": dpi, "appBundle": appBundle})
	raw, _, err := s.request(ctx, host, token, http.MethodPost, "/v1/vdisplay/create", body)
	if err != nil {
		return nil, err
	}
	var info protocol.DisplayInfo
	if err := json.Unmarshal(raw, &info); err != nil {
		return nil, err
	}
	return &info, nil
}

func (s *Service) DestroyVDisplay(ctx context.Context, host, token string, displayID int) error {
	_, _, err := s.request(ctx, host, token, http.MethodDelete, "/v1/vdisplay/"+strconv.Itoa(displayID), nil)
	return err
}

func (s *Service) ListFiles(ctx context.Context, host, token, dir string) ([]protocol.FileEntry, error) {
	raw, _, err := s.request(ctx, host, token, http.MethodGet, "/v1/files/list?dir="+url.QueryEscape(dir), nil)
	if err != nil {
		return nil, err
	}
	var list []protocol.FileEntry
	if err := json.Unmarshal(raw, &list); err != nil {
		return nil, err
	}
	return list, nil
}

func (s *Service) UploadFile(ctx context.Context, host, token, localPath, remotePath string) error {
	base := strings.TrimRight(NormalizeHost(host), "/")
	f, err := os.Open(localPath)
	if err != nil {
		return err
	}
	defer f.Close()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, base+"/v1/files/upload?path="+url.QueryEscape(remotePath), f)
	if err != nil {
		return err
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	cli := &http.Client{Timeout: 2 * time.Minute}
	resp, err := cli.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return fmt.Errorf("ios upload status %d", resp.StatusCode)
	}
	return nil
}

func (s *Service) DownloadFile(ctx context.Context, host, token, remotePath, localPath string) error {
	base := strings.TrimRight(NormalizeHost(host), "/")
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+"/v1/files/download?path="+url.QueryEscape(remotePath), nil)
	if err != nil {
		return err
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	cli := &http.Client{Timeout: 2 * time.Minute}
	resp, err := cli.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return fmt.Errorf("ios download status %d", resp.StatusCode)
	}
	if err := os.MkdirAll(filepath.Dir(localPath), 0o755); err != nil {
		return err
	}
	out, err := os.Create(localPath)
	if err != nil {
		return err
	}
	defer out.Close()
	_, err = io.Copy(out, resp.Body)
	return err
}

func (s *Service) WriteRemoteTextFile(ctx context.Context, host, token, remotePath, content string) error {
	base := strings.TrimRight(NormalizeHost(host), "/")
	if remotePath == "" {
		remotePath = "/var/mobile/Documents/agov_text.txt"
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, base+"/v1/files/upload?path="+url.QueryEscape(remotePath), strings.NewReader(content))
	if err != nil {
		return err
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := s.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return fmt.Errorf("ios text write status %d", resp.StatusCode)
	}
	return nil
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

func (s *Service) BindPhoneCloud(ctx context.Context, host, token, serverURL, deviceToken, deviceID, name string) error {
	cctx, cancel := context.WithTimeout(ctx, 6*time.Second)
	defer cancel()
	body, _ := json.Marshal(map[string]string{
		"serverUrl":   serverURL,
		"deviceToken": deviceToken,
		"deviceId":    deviceID,
		"name":        name,
	})
	_, _, err := s.request(cctx, host, token, http.MethodPost, "/v1/cloud/bind", body)
	return err
}

func (s *Service) RemoteFileSHA256(ctx context.Context, host, token, remotePath string) (int64, string, bool) {
	cctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	raw, _, err := s.request(cctx, host, token, http.MethodGet, "/v1/files/stat?path="+url.QueryEscape(remotePath), nil)
	if err != nil {
		return 0, "", false
	}
	var st struct {
		Exists bool   `json:"exists"`
		Size   int64  `json:"size"`
		SHA256 string `json:"sha256"`
	}
	if json.Unmarshal(raw, &st) == nil && st.Exists && st.SHA256 != "" {
		return st.Size, strings.ToLower(st.SHA256), true
	}
	return 0, "", false
}
