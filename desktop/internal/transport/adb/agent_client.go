package adb

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"autogov.dev/agov-cloud/shared/protocol"
)

type AgentStatus struct {
	OK       bool                   `json:"ok"`
	Agent    string                 `json:"agent"`
	WifiIP   string                 `json:"wifiIp,omitempty"`
	Width    int                    `json:"width"`
	Height   int                    `json:"height"`
	Battery  int                    `json:"battery"`
	Displays []protocol.DisplayInfo `json:"displays"`
}

func ResolveAgentBundleDir() string {
	if env := strings.TrimSpace(os.Getenv("AGOV_ANDROID_AGENT_DIR")); env != "" {
		if _, err := os.Stat(filepath.Join(env, "agov-agent")); err == nil {
			return env
		}
	}
	if exe, err := os.Executable(); err == nil {
		dir := filepath.Dir(exe)
		for _, candidate := range []string{
			filepath.Join(dir, "tools", "android"),
			filepath.Join(dir, "android"),
		} {
			if _, err := os.Stat(filepath.Join(candidate, "agov-agent")); err == nil {
				return candidate
			}
		}
	}
	for _, candidate := range []string{
		`E:\Code\agov-cloud\out\tools\android`,
	} {
		if _, err := os.Stat(filepath.Join(candidate, "agov-agent")); err == nil {
			return candidate
		}
	}
	return ""
}

func (s *Service) agentBase(serial string) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	if port, ok := s.agentPorts[serial]; ok && port > 0 {
		return fmt.Sprintf("http://127.0.0.1:%d", port)
	}
	if lan, ok := s.agentLAN[serial]; ok && lan != "" {
		return lan
	}
	return ""
}

// AgentBaseURL returns the active HTTP base URL for a device's agov-agent, if attached.
func (s *Service) AgentBaseURL(serial string) string {
	return s.agentBase(serial)
}

func (s *Service) SetAgentLAN(serial, ip string) {
	ip = strings.TrimSpace(ip)
	if ip == "" || ip == "127.0.0.1" {
		return
	}
	if !strings.HasPrefix(ip, "http://") && !strings.HasPrefix(ip, "https://") {
		if !strings.Contains(ip, ":") {
			ip += ":18821"
		}
		ip = "http://" + ip
	}
	s.mu.Lock()
	s.agentLAN[serial] = strings.TrimRight(ip, "/")
	s.mu.Unlock()
}

func (s *Service) GetAgentLAN(serial string) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.agentLAN[serial]
}

// SetAgentEndpoint sets a direct HTTP endpoint (including 127.0.0.1:<frpPort> or [ipv6]:18821) for a remote device.
func (s *Service) SetAgentEndpoint(serial, baseURL string) {
	baseURL = strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if baseURL == "" {
		return
	}
	if !strings.HasPrefix(baseURL, "http://") && !strings.HasPrefix(baseURL, "https://") {
		baseURL = "http://" + baseURL
	}
	s.mu.Lock()
	s.agentLAN[serial] = baseURL
	s.mu.Unlock()
}

// BindPhoneCloud pushes cloud server URL + device binding token into the phone's agov-agent.
func (s *Service) BindPhoneCloud(ctx context.Context, serial, serverURL, deviceToken, deviceID, name string) error {
	body, _ := json.Marshal(map[string]string{
		"serverUrl":   serverURL,
		"deviceToken": deviceToken,
		"deviceId":    deviceID,
		"name":        name,
	})
	_, err := s.agentRequest(ctx, serial, http.MethodPost, "/v1/cloud/bind", body, 6*time.Second)
	return err
}

// RemoteFileSHA256 queries remote file size & SHA-256 for instant skip-if-unchanged uploads.
func (s *Service) RemoteFileSHA256(ctx context.Context, serial, remotePath string) (size int64, sha string, ok bool) {
	if s.agentBase(serial) != "" {
		raw, err := s.agentRequest(ctx, serial, http.MethodGet, "/v1/files/stat?path="+url.QueryEscape(remotePath), nil, 5*time.Second)
		if err == nil {
			var st struct {
				Exists bool   `json:"exists"`
				Size   int64  `json:"size"`
				SHA256 string `json:"sha256"`
			}
			if json.Unmarshal(raw, &st) == nil && st.Exists && st.SHA256 != "" {
				return st.Size, strings.ToLower(st.SHA256), true
			}
			if json.Unmarshal(raw, &st) == nil && !st.Exists {
				return 0, "", false
			}
		}
	}
	// Fallback via shell sha256sum (works on existing phones even before re-provisioning agent)
	q := "'" + strings.ReplaceAll(remotePath, "'", "'\\''") + "'"
	out, err := s.RunShell(ctx, serial, "sha256sum "+q+" 2>/dev/null")
	if err != nil {
		return 0, "", false
	}
	fields := strings.Fields(strings.TrimSpace(out))
	if len(fields) >= 1 && len(fields[0]) == 64 {
		return -1, strings.ToLower(fields[0]), true
	}
	return 0, "", false
}

func (s *Service) ClearUSBForward(serial string) {
	s.mu.Lock()
	delete(s.agentPorts, serial)
	s.mu.Unlock()
}

func (s *Service) ProbeLANAgent(ctx context.Context, baseURL string) (*AgentStatus, error) {
	if baseURL == "" {
		return nil, errors.New("empty lan url")
	}
	cctx, cancel := context.WithTimeout(ctx, 1800*time.Millisecond)
	defer cancel()
	req, err := http.NewRequestWithContext(cctx, http.MethodGet, strings.TrimRight(baseURL, "/")+"/v1/status", nil)
	if err != nil {
		return nil, err
	}
	resp, err := s.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("status %d", resp.StatusCode)
	}
	var st AgentStatus
	if err := json.NewDecoder(resp.Body).Decode(&st); err != nil {
		return nil, err
	}
	return &st, nil
}

func (s *Service) allocFreePort() (int, error) {
	ln, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return 0, err
	}
	port := ln.Addr().(*net.TCPAddr).Port
	_ = ln.Close()
	return port, nil
}

func (s *Service) agentRequest(ctx context.Context, serial, method, path string, body []byte, timeout time.Duration) ([]byte, error) {
	base := s.agentBase(serial)
	if base == "" {
		return nil, errors.New("agov-agent not connected")
	}
	if timeout <= 0 {
		timeout = 4 * time.Second
	}
	cctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	req, err := http.NewRequestWithContext(cctx, method, base+path, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	if len(body) > 0 {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := s.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, 16<<20))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("agov-agent %s %s -> %d: %s", method, path, resp.StatusCode, strings.TrimSpace(string(data)))
	}
	return data, nil
}

func (s *Service) AgentStatus(ctx context.Context, serial string) (*AgentStatus, error) {
	raw, err := s.agentRequest(ctx, serial, http.MethodGet, "/v1/status", nil, 1500*time.Millisecond)
	if err != nil {
		return nil, err
	}
	var st AgentStatus
	if err := json.Unmarshal(raw, &st); err != nil {
		return nil, err
	}
	return &st, nil
}

// TryAttachRunningAgent silently re-establishes adb forward if agov-agent is already running on the phone.
func (s *Service) TryAttachRunningAgent(ctx context.Context, serial string) error {
	s.mu.Lock()
	_, hasPort := s.agentPorts[serial]
	s.mu.Unlock()
	if hasPort {
		return nil
	}
	cctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	out, err := s.run(cctx, "-s", serial, "shell", "pidof", "agov-agent")
	if err != nil || strings.TrimSpace(string(out)) == "" {
		return errors.New("agov-agent not running")
	}
	port, err := s.allocFreePort()
	if err != nil {
		return err
	}
	if _, err := s.run(cctx, "-s", serial, "forward", fmt.Sprintf("tcp:%d", port), "tcp:18821"); err != nil {
		return err
	}
	s.mu.Lock()
	s.agentPorts[serial] = port
	s.mu.Unlock()
	return nil
}

// DeployAndStartAgent pushes the precompiled ARM64 agov-agent binary (no source code) to the phone,
// starts it on 0.0.0.0:18821, and forwards it to a local port via adb forward.
func (s *Service) DeployAndStartAgent(ctx context.Context, serial string) (*AgentStatus, error) {
	// Fast path: already running & same binary size on device
	bundleDir := ResolveAgentBundleDir()
	if bundleDir == "" {
		return nil, errors.New("precompiled agov-agent binary not found in tools/android/")
	}
	remoteDir := "/data/local/tmp/agov-cloud/agent"
	needsPush := false
	if localInfo, err := os.Stat(filepath.Join(bundleDir, "agov-agent")); err == nil {
		if szOut, err := s.run(ctx, "-s", serial, "shell", "stat", "-c", "%s", remoteDir+"/agov-agent"); err != nil ||
			strings.TrimSpace(string(szOut)) != strconv.FormatInt(localInfo.Size(), 10) {
			needsPush = true
		}
	}
	if !needsPush {
		if st, err := s.AgentStatus(ctx, serial); err == nil && st.OK {
			return st, nil
		}
		if err := s.TryAttachRunningAgent(ctx, serial); err == nil {
			if st, err := s.AgentStatus(ctx, serial); err == nil && st.OK {
				return st, nil
			}
		}
	}

	if _, err := s.run(ctx, "-s", serial, "shell", "mkdir", "-p", remoteDir); err != nil {
		return nil, err
	}

	// Incremental push: skip re-pushing 20MB agov-agent if exact same byte size already exists on device
	entries, err := os.ReadDir(bundleDir)
	if err != nil {
		return nil, err
	}
	for _, entry := range entries {
		localPath := filepath.Join(bundleDir, entry.Name())
		remotePath := remoteDir + "/" + entry.Name()
		if info, err := entry.Info(); err == nil && !info.IsDir() {
			if szOut, err := s.run(ctx, "-s", serial, "shell", "stat", "-c", "%s", remotePath); err == nil {
				if strings.TrimSpace(string(szOut)) == strconv.FormatInt(info.Size(), 10) {
					continue
				}
			}
		}
		if err := s.adbPushFile(ctx, serial, localPath, remotePath); err != nil {
			return nil, fmt.Errorf("push %s: %w", entry.Name(), err)
		}
	}
	if _, err := s.run(ctx, "-s", serial, "shell", "chmod", "+x", remoteDir+"/agov-agent"); err != nil {
		return nil, err
	}

	// Restart agent cleanly in background using setsid so adb shell returns immediately with exit 0
	_, _ = s.run(ctx, "-s", serial, "shell", "pkill -x agov-agent >/dev/null 2>&1 || true; sleep 0.3")
	launchCmd := fmt.Sprintf(
		"setsid sh -c 'cd %s && LD_LIBRARY_PATH=%s/libs/arm64-v8a:%s exec ./agov-agent >%s/agent.log 2>&1 </dev/null' </dev/null >/dev/null 2>&1 &",
		remoteDir, remoteDir, remoteDir, remoteDir,
	)
	if _, err := s.run(ctx, "-s", serial, "shell", launchCmd); err != nil {
		return nil, err
	}

	port, err := s.allocFreePort()
	if err != nil {
		return nil, err
	}
	if _, err := s.run(ctx, "-s", serial, "forward", fmt.Sprintf("tcp:%d", port), "tcp:18821"); err != nil {
		return nil, err
	}

	s.mu.Lock()
	s.agentPorts[serial] = port
	s.mu.Unlock()

	deadline := time.Now().Add(8 * time.Second)
	var lastErr error
	for time.Now().Before(deadline) {
		if st, err := s.AgentStatus(ctx, serial); err == nil && st.OK {
			if st.WifiIP != "" {
				s.SetAgentLAN(serial, st.WifiIP)
			}
			return st, nil
		} else {
			lastErr = err
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(250 * time.Millisecond):
		}
	}
	return nil, fmt.Errorf("agov-agent did not become ready: %w", lastErr)
}

func (s *Service) AgentScreenshot(ctx context.Context, serial string, displayID, maxWidth, quality int) ([]byte, string, error) {
	if quality <= 0 {
		quality = 72
	}
	path := fmt.Sprintf("/v1/screenshot?displayId=%d&quality=%d&maxWidth=%d", displayID, quality, maxWidth)
	raw, err := s.agentRequest(ctx, serial, http.MethodGet, path, nil, 3*time.Second)
	if err != nil {
		return nil, "", err
	}
	return raw, "image/jpeg", nil
}

func (s *Service) AgentInput(ctx context.Context, serial string, in protocol.NormalizedInput) error {
	raw, _ := json.Marshal(in)
	_, err := s.agentRequest(ctx, serial, http.MethodPost, "/v1/input", raw, 3*time.Second)
	return err
}

func (s *Service) AgentCreateVDisplay(ctx context.Context, serial string, width, height, dpi int, appBundle string) (*protocol.DisplayInfo, error) {
	// Only deploy/start if agov-agent is not already reachable; NEVER kill an active agent (which would wipe existing virtual displays & streams)!
	if st, err := s.AgentStatus(ctx, serial); err != nil || !st.OK {
		if _, err := s.DeployAndStartAgent(ctx, serial); err != nil {
			return nil, err
		}
	}
	body, _ := json.Marshal(map[string]any{
		"width":     width,
		"height":    height,
		"dpi":       dpi,
		"appBundle": appBundle,
	})
	raw, err := s.agentRequest(ctx, serial, http.MethodPost, "/v1/vdisplay/create", body, 10*time.Second)
	if err != nil {
		return nil, err
	}
	var info protocol.DisplayInfo
	if err := json.Unmarshal(raw, &info); err != nil {
		return nil, err
	}
	return &info, nil
}

func (s *Service) AgentDestroyVDisplay(ctx context.Context, serial string, displayID int) error {
	_, err := s.agentRequest(ctx, serial, http.MethodDelete, "/v1/vdisplay/"+strconv.Itoa(displayID), nil, 5*time.Second)
	return err
}

func (s *Service) AgentListApps(ctx context.Context, serial string, includeSystem bool) ([]protocol.AppPackage, error) {
	q := "0"
	if includeSystem {
		q = "1"
	}
	raw, err := s.agentRequest(ctx, serial, http.MethodGet, "/v1/apps?system="+q, nil, 8*time.Second)
	if err != nil {
		return nil, err
	}
	var list []protocol.AppPackage
	if err := json.Unmarshal(raw, &list); err != nil {
		return nil, err
	}
	return list, nil
}

func (s *Service) AgentShell(ctx context.Context, serial, command string) (string, error) {
	body, _ := json.Marshal(map[string]any{"command": command, "timeoutMs": 20000})
	raw, err := s.agentRequest(ctx, serial, http.MethodPost, "/v1/shell", body, 25*time.Second)
	if err != nil {
		return "", err
	}
	var resp struct {
		OK     bool   `json:"ok"`
		Output string `json:"output"`
		Error  string `json:"error"`
	}
	if err := json.Unmarshal(raw, &resp); err != nil {
		return "", err
	}
	if !resp.OK && resp.Error != "" {
		if resp.Output != "" {
			return resp.Output, errors.New(resp.Error)
		}
		return "", errors.New(resp.Error)
	}
	return resp.Output, nil
}

func (s *Service) AgentAppAction(ctx context.Context, serial, action, pkg string, displayID int) (string, error) {
	body, _ := json.Marshal(map[string]any{"action": action, "packageName": pkg, "displayId": displayID})
	raw, err := s.agentRequest(ctx, serial, http.MethodPost, "/v1/app/action", body, 15*time.Second)
	if err != nil {
		return "", err
	}
	var resp struct {
		OK     bool   `json:"ok"`
		Output string `json:"output"`
		Error  string `json:"error"`
	}
	if err := json.Unmarshal(raw, &resp); err != nil {
		return "", err
	}
	if !resp.OK && resp.Error != "" {
		return resp.Output, errors.New(resp.Error)
	}
	return resp.Output, nil
}

func (s *Service) AgentListFiles(ctx context.Context, serial, dir string) ([]protocol.FileEntry, error) {
	raw, err := s.agentRequest(ctx, serial, http.MethodGet, "/v1/files/list?dir="+url.QueryEscape(dir), nil, 8*time.Second)
	if err != nil {
		return nil, err
	}
	var list []protocol.FileEntry
	if err := json.Unmarshal(raw, &list); err != nil {
		return nil, err
	}
	return list, nil
}

func (s *Service) AgentUploadFile(ctx context.Context, serial, localPath, remotePath string) error {
	base := s.agentBase(serial)
	if base == "" {
		return errors.New("agov-agent not connected")
	}
	f, err := os.Open(localPath)
	if err != nil {
		return err
	}
	defer f.Close()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, base+"/v1/files/upload?path="+url.QueryEscape(remotePath), f)
	if err != nil {
		return err
	}
	cli := &http.Client{Timeout: 2 * time.Minute}
	resp, err := cli.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		b, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("upload status %d: %s", resp.StatusCode, strings.TrimSpace(string(b)))
	}
	return nil
}

func (s *Service) AgentDownloadFile(ctx context.Context, serial, remotePath, localPath string) error {
	base := s.agentBase(serial)
	if base == "" {
		return errors.New("agov-agent not connected")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+"/v1/files/download?path="+url.QueryEscape(remotePath), nil)
	if err != nil {
		return err
	}
	cli := &http.Client{Timeout: 2 * time.Minute}
	resp, err := cli.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return fmt.Errorf("download status %d", resp.StatusCode)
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

// StreamAgentFrames consumes the persistent length-prefixed JPEG stream from agov-agent (/v1/stream).
func (s *Service) StreamAgentFrames(ctx context.Context, serial string, displayID, maxWidth, quality, fps int, onFrame func([]byte)) error {
	base := s.agentBase(serial)
	if base == "" {
		return errors.New("agov-agent not connected")
	}
	u := fmt.Sprintf("%s/v1/stream?displayId=%d&maxWidth=%d&quality=%d&fps=%d", base, displayID, maxWidth, quality, fps)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return err
	}
	// Use a dedicated client without an overall request timeout for long-lived streaming
	streamCli := &http.Client{}
	resp, err := streamCli.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("agent stream status %d", resp.StatusCode)
	}
	var hdr [4]byte
	for {
		if _, err := io.ReadFull(resp.Body, hdr[:]); err != nil {
			return err
		}
		n := binary.BigEndian.Uint32(hdr[:])
		if n == 0 || n > 8<<20 {
			return fmt.Errorf("invalid frame length: %d", n)
		}
		frame := make([]byte, n)
		if _, err := io.ReadFull(resp.Body, frame); err != nil {
			return err
		}
		onFrame(frame)
	}
}

// OpenAgentH264Stream opens the v4 SDK native hardware H.264 stream (/v1/h264) on agov-agent
// for both physical screen (displayId=0) and virtual displays (displayId>0), over USB or Wi-Fi LAN.
func (s *Service) OpenAgentH264Stream(ctx context.Context, serial string, displayID, size, bitrate, fps int) (io.ReadCloser, error) {
	base := s.agentBase(serial)
	if base == "" {
		return nil, errors.New("agov-agent not connected")
	}
	u := fmt.Sprintf("%s/v1/h264?displayId=%d&size=%d&bitrate=%d&fps=%d&framed=1", base, displayID, size, bitrate, fps)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	streamCli := &http.Client{}
	resp, err := streamCli.Do(req)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		return nil, fmt.Errorf("agent h264 status %d", resp.StatusCode)
	}
	return resp.Body, nil
}

// OpenAgentAudioStream opens the v4 SDK native AAC audio stream (/v1/audio) on agov-agent (Android 11+).
func (s *Service) OpenAgentAudioStream(ctx context.Context, serial string) (io.ReadCloser, error) {
	base := s.agentBase(serial)
	if base == "" {
		return nil, errors.New("agov-agent not connected")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+"/v1/audio", nil)
	if err != nil {
		return nil, err
	}
	streamCli := &http.Client{}
	resp, err := streamCli.Do(req)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		return nil, fmt.Errorf("agent audio status %d", resp.StatusCode)
	}
	return resp.Body, nil
}
