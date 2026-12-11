package adb

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"autogov.dev/agov-cloud/shared/agpkg"
	"autogov.dev/agov-cloud/shared/protocol"
)

var (
	sizeRe    = regexp.MustCompile(`(\d+)x(\d+)`)
	batteryRe = regexp.MustCompile(`level:\s*(\d+)`)
)

type cachedDeviceInfo struct {
	width    int
	height   int
	osVer    string
	wifiIP   string
	hwSerial string // canonical hardware ro.serialno (deduplicates USB / wireless ADB / LAN / FRP)
}

type Service struct {
	adbPath    string
	httpClient *http.Client
	mu         sync.Mutex
	running    map[string]context.CancelFunc // deviceID -> cancel running script
	agentPorts map[string]int                // serial -> forwarded local port for agov-agent
	agentLAN   map[string]string             // serial -> http://<wifi-ip>:18821 for USB-unplugged failover
	infoCache  map[string]cachedDeviceInfo   // static props queried once per device to avoid adb spam
}

func NewService() *Service {
	// Dedicated direct Transport (Proxy: nil) with Keep-Alive pool so Clash/HTTP_PROXY never hijacks
	// loopback FRP tunnels, LAN IPs, or public IPv6 P2P endpoints.
	// 专用直连 Transport（显式禁用代理 + Keep-Alive 连接池），防止 Clash/HTTP_PROXY 劫持本地隧道、局域网或 IPv6 直连。
	tr := &http.Transport{
		Proxy: nil,
		DialContext: (&net.Dialer{
			Timeout:   4 * time.Second,
			KeepAlive: 30 * time.Second,
		}).DialContext,
		MaxIdleConns:        128,
		MaxIdleConnsPerHost: 32,
		IdleConnTimeout:     90 * time.Second,
		DisableCompression:  true,
	}
	return &Service{
		adbPath:    ResolveADBPath(),
		httpClient: &http.Client{Transport: tr, Timeout: 8 * time.Second},
		running:    make(map[string]context.CancelFunc),
		agentPorts: make(map[string]int),
		agentLAN:   make(map[string]string),
		infoCache:  make(map[string]cachedDeviceInfo),
	}
}

func (s *Service) ADBPath() string {
	return s.adbPath
}

func ResolveADBPath() string {
	for _, envKey := range []string{"AGOV_ADB", "OPENIDEA_ADB"} {
		if env := strings.TrimSpace(os.Getenv(envKey)); env != "" {
			if _, err := os.Stat(env); err == nil {
				return env
			}
		}
	}
	// Prefer the shared .autogov platform-tools adb first so OpenIDEA and AGOV Cloud never fight over mismatched ADB server versions!
	if home, err := os.UserHomeDir(); err == nil {
		shared := filepath.Join(home, ".autogov", "platform-tools", "platform-tools", "adb.exe")
		if _, err := os.Stat(shared); err == nil {
			return shared
		}
	}
	if exe, err := os.Executable(); err == nil {
		dir := filepath.Dir(exe)
		for _, rel := range []string{
			filepath.Join(dir, "adb", "adb.exe"),
			filepath.Join(dir, "tools", "adb", "adb.exe"),
			filepath.Join(dir, "adb.exe"),
		} {
			if _, err := os.Stat(rel); err == nil {
				return rel
			}
		}
	}
	for _, candidate := range []string{
		filepath.Join(os.Getenv("ANDROID_HOME"), "platform-tools", "adb.exe"),
		filepath.Join(os.Getenv("ANDROID_SDK_ROOT"), "platform-tools", "adb.exe"),
		filepath.Join(os.Getenv("LOCALAPPDATA"), "Android", "Sdk", "platform-tools", "adb.exe"),
		`D:\Program Files\AS_SDK\platform-tools\adb.exe`,
		`D:\11\platform-tools\adb.exe`,
		`C:\platform-tools\adb.exe`,
	} {
		if candidate != "" && !strings.HasPrefix(candidate, string(os.PathSeparator)+"platform-tools") {
			if _, err := os.Stat(candidate); err == nil {
				return candidate
			}
		}
	}
	if p, err := exec.LookPath("adb"); err == nil {
		return p
	}
	return "adb"
}

func (s *Service) run(ctx context.Context, args ...string) ([]byte, error) {
	cmd := silentCmd(ctx, s.adbPath, args...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return out, fmt.Errorf("adb %s: %w (%s)", strings.Join(args, " "), err, strings.TrimSpace(string(out)))
	}
	return out, nil
}

func (s *Service) Discover(ctx context.Context) ([]protocol.Device, error) {
	cctx, cancel := context.WithTimeout(ctx, 6*time.Second)
	defer cancel()
	out, err := s.run(cctx, "devices", "-l")
	if err != nil {
		return nil, err
	}
	var devices []protocol.Device
	for _, line := range strings.Split(string(out), "\n") {
		fields := strings.Fields(line)
		if len(fields) < 2 || fields[0] == "List" || fields[0] == "*" {
			continue
		}
		serial, state := fields[0], fields[1]
		if state != "device" {
			continue
		}
		model := serial
		for _, f := range fields[2:] {
			if strings.HasPrefix(f, "model:") {
				model = strings.ReplaceAll(strings.TrimPrefix(f, "model:"), "_", " ")
			}
		}
		transport := protocol.TransportUSB
		if strings.Contains(serial, ":") {
			transport = protocol.TransportLAN
		}
		// Query static device info once and cache it (avoid spamming 4 adb shells every few seconds!)
		s.mu.Lock()
		ci, hasCache := s.infoCache[serial]
		s.mu.Unlock()
		if !hasCache {
			w, h := s.querySize(ctx, serial)
			osVer := s.queryProp(ctx, serial, "ro.build.version.release")
			wifiIP := s.queryWifiIP(ctx, serial)
			hwSerial := serial
			// Normalize wireless ADB endpoints (e.g. "192.168.10.163:42093") to hardware ro.serialno
			// so the same physical phone never appears as duplicate cards across USB/WiFi/FRP.
			// 将无线 ADB 端点归一化为硬件 ro.serialno，确保同一台真机在 USB/Wi-Fi/FRP 切换时永远只有一张卡片。
			if strings.Contains(serial, ":") {
				if realSer := strings.TrimSpace(s.queryProp(ctx, serial, "ro.serialno")); realSer != "" && !strings.Contains(realSer, ":") {
					hwSerial = realSer
				}
			}
			ci = cachedDeviceInfo{width: w, height: h, osVer: osVer, wifiIP: wifiIP, hwSerial: hwSerial}
			s.mu.Lock()
			s.infoCache[serial] = ci
			s.mu.Unlock()
			if wifiIP != "" {
				s.SetAgentLAN(serial, wifiIP)
				if hwSerial != serial {
					s.SetAgentLAN(hwSerial, wifiIP)
				}
			}
		}
		canonicalID := ci.hwSerial
		if canonicalID == "" {
			canonicalID = serial
		}
		w, h, osVer := ci.width, ci.height, ci.osVer
		bat := -1
		displays := []protocol.DisplayInfo{
			{DisplayID: 0, Name: "物理主屏", Width: w, Height: h, Virtual: false},
		}
		// Self-heal: if agov-agent is running on phone without an active local forward, re-attach silently
		if st, err := s.AgentStatus(ctx, serial); err == nil && st.OK {
			if st.Width > 0 && st.Height > 0 {
				w, h = st.Width, st.Height
			}
			if st.Battery >= 0 {
				bat = st.Battery
			}
			if len(st.Displays) > 0 {
				displays = st.Displays
			}
			if st.WifiIP != "" {
				s.SetAgentLAN(serial, st.WifiIP)
				if canonicalID != serial {
					s.SetAgentLAN(canonicalID, st.WifiIP)
				}
			}
		} else {
			_ = s.TryAttachRunningAgent(ctx, serial)
		}
		devices = append(devices, protocol.Device{
			ID:        canonicalID,
			Platform:  protocol.PlatformAndroid,
			Transport: transport,
			Endpoint:  serial,
			Model:     model,
			OSVersion: osVer,
			LanIP:     ci.wifiIP,
			Online:    true,
			Battery:   bat,
			Width:     w,
			Height:    h,
			Displays:  displays,
			LastSeen:  time.Now().UTC(),
		})
	}
	return devices, nil
}

func (s *Service) querySize(ctx context.Context, serial string) (int, int) {
	cctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	out, err := s.run(cctx, "-s", serial, "shell", "wm", "size")
	if err != nil {
		return 1080, 2400
	}
	matches := sizeRe.FindAllStringSubmatch(string(out), -1)
	if len(matches) == 0 {
		return 1080, 2400
	}
	last := matches[len(matches)-1]
	w, _ := strconv.Atoi(last[1])
	h, _ := strconv.Atoi(last[2])
	if w <= 0 || h <= 0 {
		return 1080, 2400
	}
	return w, h
}

func (s *Service) queryBattery(ctx context.Context, serial string) int {
	cctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	out, err := s.run(cctx, "-s", serial, "shell", "dumpsys", "battery")
	if err != nil {
		return -1
	}
	m := batteryRe.FindStringSubmatch(string(out))
	if len(m) < 2 {
		return -1
	}
	v, err := strconv.Atoi(m[1])
	if err != nil {
		return -1
	}
	return v
}

func (s *Service) queryProp(ctx context.Context, serial, prop string) string {
	cctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	out, err := s.run(cctx, "-s", serial, "shell", "getprop", prop)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

func (s *Service) queryWifiIP(ctx context.Context, serial string) string {
	cctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	out, err := s.run(cctx, "-s", serial, "shell", "ip", "-f", "inet", "addr", "show", "wlan0")
	if err != nil {
		return ""
	}
	ipRe := regexp.MustCompile(`inet\s+(\d+\.\d+\.\d+\.\d+)`)
	if m := ipRe.FindStringSubmatch(string(out)); len(m) >= 2 {
		return m[1]
	}
	return ""
}

func (s *Service) Screenshot(ctx context.Context, serial string, displayID int) ([]byte, string, error) {
	// Prefer SDK agov-agent when active (supports both physical screen 0 and virtual displays 1..N)
	if data, ct, err := s.AgentScreenshot(ctx, serial, displayID, 720, 75); err == nil && len(data) > 0 {
		return data, ct, nil
	}
	if displayID > 0 {
		return nil, "", errors.New("虚拟屏画面需要先执行「一键烧录」启动 SDK 底座 (agov-agent)")
	}
	cctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	cmd := silentCmd(cctx, s.adbPath, "-s", serial, "exec-out", "screencap", "-p")
	var out bytes.Buffer
	cmd.Stdout = &out
	if err := cmd.Run(); err != nil {
		return nil, "", fmt.Errorf("screencap %s: %w", serial, err)
	}
	data := out.Bytes()
	if len(data) < 8 {
		return nil, "", errors.New("empty screenshot")
	}
	return data, "image/png", nil
}

func (s *Service) SendInput(ctx context.Context, serial string, w, h int, in protocol.NormalizedInput) error {
	// Prefer SDK agov-agent (<10ms latency, native Chinese input, full manufacturer & virtual display compatibility)
	if err := s.AgentInput(ctx, serial, in); err == nil {
		return nil
	}
	if in.DisplayID > 0 {
		return errors.New("操控虚拟屏需要先执行「一键烧录」启动 SDK 底座 (agov-agent)")
	}
	if w <= 0 || h <= 0 {
		w, h = s.querySize(ctx, serial)
	}
	clamp := func(v float64) float64 {
		if v < 0 {
			return 0
		}
		if v > 1 {
			return 1
		}
		return v
	}
	px := int(math.Round(clamp(in.X) * float64(w)))
	py := int(math.Round(clamp(in.Y) * float64(h)))

	cctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	switch in.Action {
	case "tap":
		_, err := s.run(cctx, "-s", serial, "shell", "input", "tap", strconv.Itoa(px), strconv.Itoa(py))
		return err
	case "swipe":
		px2 := int(math.Round(clamp(in.X2) * float64(w)))
		py2 := int(math.Round(clamp(in.Y2) * float64(h)))
		dur := in.Duration
		if dur <= 0 {
			dur = 260
		}
		_, err := s.run(cctx, "-s", serial, "shell", "input", "swipe",
			strconv.Itoa(px), strconv.Itoa(py), strconv.Itoa(px2), strconv.Itoa(py2), strconv.Itoa(dur))
		return err
	case "key":
		code := mapKeyCode(in.Key)
		if code == "" {
			return fmt.Errorf("unsupported key: %s", in.Key)
		}
		_, err := s.run(cctx, "-s", serial, "shell", "input", "keyevent", code)
		return err
	case "text":
		escaped := strings.ReplaceAll(in.Text, " ", "%s")
		_, err := s.run(cctx, "-s", serial, "shell", "input", "text", escaped)
		return err
	default:
		return fmt.Errorf("unsupported input action: %s", in.Action)
	}
}

func mapKeyCode(key string) string {
	switch strings.ToLower(key) {
	case "home":
		return "3"
	case "back":
		return "4"
	case "recent", "app_switch":
		return "187"
	case "power":
		return "26"
	case "vol_up":
		return "24"
	case "vol_down":
		return "25"
	case "enter":
		return "66"
	case "del", "backspace":
		return "67"
	default:
		if _, err := strconv.Atoi(key); err == nil {
			return key
		}
		return ""
	}
}

func (s *Service) QuickAction(ctx context.Context, serial, action string, params map[string]any) error {
	cctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	switch action {
	case "screen_off":
		_, err := s.run(cctx, "-s", serial, "shell", "input", "keyevent", "223")
		return err
	case "screen_on":
		_, err := s.run(cctx, "-s", serial, "shell", "input", "keyevent", "224")
		return err
	case "clear_bg":
		_, err := s.run(cctx, "-s", serial, "shell", "am", "kill-all")
		return err
	case "reboot":
		_, err := s.run(cctx, "-s", serial, "reboot")
		return err
	case "reset_res":
		_, err := s.run(cctx, "-s", serial, "shell", "wm", "size", "reset")
		return err
	case "set_res":
		val, _ := params["size"].(string)
		if val == "" {
			val = "720x1280"
		}
		_, err := s.run(cctx, "-s", serial, "shell", "wm", "size", val)
		return err
	case "wifi_adb":
		_, err := s.run(cctx, "-s", serial, "tcpip", "5555")
		return err
	case "open_url":
		u, _ := params["url"].(string)
		if u == "" {
			return errors.New("url is required")
		}
		_, err := s.run(cctx, "-s", serial, "shell", "am", "start", "-a", "android.intent.action.VIEW", "-d", u)
		return err
	case "open_dev":
		_, err := s.run(cctx, "-s", serial, "shell", "am", "start", "-a", "android.settings.APPLICATION_DEVELOPMENT_SETTINGS")
		return err
	case "open_acc":
		_, err := s.run(cctx, "-s", serial, "shell", "am", "start", "-a", "android.settings.ACCESSIBILITY_SETTINGS")
		return err
	case "proxy_set":
		addr, _ := params["proxy"].(string)
		if addr == "" {
			return errors.New("proxy address required")
		}
		_, err := s.run(cctx, "-s", serial, "shell", "settings", "put", "global", "http_proxy", addr)
		return err
	case "proxy_clear":
		_, err := s.run(cctx, "-s", serial, "shell", "settings", "put", "global", "http_proxy", ":0")
		return err
	default:
		return fmt.Errorf("unsupported quick action: %s", action)
	}
}

func (s *Service) ListFiles(ctx context.Context, serial, dir string) ([]protocol.FileEntry, error) {
	if dir == "" {
		dir = "/sdcard"
	}
	if list, err := s.AgentListFiles(ctx, serial, dir); err == nil {
		return list, nil
	}
	cctx, cancel := context.WithTimeout(ctx, 6*time.Second)
	defer cancel()
	out, err := s.run(cctx, "-s", serial, "shell", "ls", "-la", dir)
	if err != nil {
		return nil, err
	}
	entries := []protocol.FileEntry{}
	for _, line := range strings.Split(string(out), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "total ") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 7 {
			continue
		}
		name := fields[len(fields)-1]
		if name == "." || name == ".." {
			continue
		}
		isDir := strings.HasPrefix(fields[0], "d")
		var size int64
		if len(fields) >= 5 {
			size, _ = strconv.ParseInt(fields[4], 10, 64)
		}
		entries = append(entries, protocol.FileEntry{
			Name:  name,
			Path:  strings.TrimRight(dir, "/") + "/" + name,
			IsDir: isDir,
			Size:  size,
		})
	}
	return entries, nil
}

func (s *Service) adbPushFile(ctx context.Context, serial, localPath, remotePath string) error {
	cctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	_, err := s.run(cctx, "-s", serial, "push", localPath, remotePath)
	return err
}

func (s *Service) PushFile(ctx context.Context, serial, localPath, remotePath string) error {
	if err := s.AgentUploadFile(ctx, serial, localPath, remotePath); err == nil {
		return nil
	}
	return s.adbPushFile(ctx, serial, localPath, remotePath)
}

func (s *Service) PullFile(ctx context.Context, serial, remotePath, localPath string) error {
	if err := s.AgentDownloadFile(ctx, serial, remotePath, localPath); err == nil {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(localPath), 0o755); err != nil {
		return err
	}
	cctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	_, err := s.run(cctx, "-s", serial, "pull", remotePath, localPath)
	return err
}

// DeployAndRun unpacks a .agpkg, pushes android-arm64 + resources to /data/local/tmp/agov-cloud/<id>, and streams logs.
func (s *Service) DeployAndRun(ctx context.Context, serial string, pkgPath, scriptID string, params map[string]any, onLog func(level, line string)) (int, error) {
	stage, err := os.MkdirTemp("", "agov-cloud-and-*")
	if err != nil {
		return -1, err
	}
	defer os.RemoveAll(stage)

	if err := agpkg.ExtractTo(pkgPath, stage); err != nil {
		return -1, err
	}
	binLocal := filepath.Join(stage, "bin", "android-arm64")
	if _, err := os.Stat(binLocal); err != nil {
		return -1, errors.New("script package missing bin/android-arm64")
	}

	remoteDir := "/data/local/tmp/agov-cloud/" + sanitizeID(scriptID)
	if _, err := s.run(ctx, "-s", serial, "shell", "mkdir", "-p", remoteDir); err != nil {
		return -1, err
	}
	onLog("info", "正在推送 Android 脚本程序到 "+remoteDir)
	if err := s.PushFile(ctx, serial, binLocal, remoteDir+"/script"); err != nil {
		return -1, err
	}
	resDir := filepath.Join(stage, "resources")
	if st, err := os.Stat(resDir); err == nil && st.IsDir() {
		onLog("info", "正在同步资源目录 resources/")
		if err := s.PushFile(ctx, serial, resDir, remoteDir+"/"); err != nil {
			return -1, err
		}
	}
	if params != nil {
		raw, _ := json.Marshal(params)
		pFile := filepath.Join(stage, "task_params.json")
		if err := os.WriteFile(pFile, raw, 0o644); err == nil {
			_ = s.PushFile(ctx, serial, pFile, remoteDir+"/task_params.json")
		}
	}
	if _, err := s.run(ctx, "-s", serial, "shell", "chmod", "+x", remoteDir+"/script"); err != nil {
		return -1, err
	}

	runCtx, cancel := context.WithCancel(ctx)
	s.mu.Lock()
	if prev, ok := s.running[serial]; ok {
		prev()
	}
	s.running[serial] = cancel
	s.mu.Unlock()
	defer func() {
		cancel()
		s.mu.Lock()
		delete(s.running, serial)
		s.mu.Unlock()
	}()

	onLog("info", "脚本已启动")
	shellCmd := fmt.Sprintf("cd %s && AGOV_TASK_PARAMS=%s/task_params.json ./script", remoteDir, remoteDir)
	cmd := silentCmd(runCtx, s.adbPath, "-s", serial, "shell", shellCmd)
	stdout, _ := cmd.StdoutPipe()
	stderr, _ := cmd.StderrPipe()
	if err := cmd.Start(); err != nil {
		return -1, err
	}

	var wg sync.WaitGroup
	readPipe := func(r io.Reader, level string) {
		defer wg.Done()
		sc := bufio.NewScanner(r)
		sc.Buffer(make([]byte, 64*1024), 1024*1024)
		for sc.Scan() {
			onLog(level, sc.Text())
		}
	}
	wg.Add(2)
	go readPipe(stdout, "info")
	go readPipe(stderr, "error")
	wg.Wait()

	if err := cmd.Wait(); err != nil {
		var ee *exec.ExitError
		if errors.As(err, &ee) {
			return ee.ExitCode(), err
		}
		return -1, err
	}
	return 0, nil
}

func (s *Service) StopScript(ctx context.Context, serial string) error {
	s.mu.Lock()
	if cancel, ok := s.running[serial]; ok {
		cancel()
		delete(s.running, serial)
	}
	s.mu.Unlock()
	cctx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()
	_, _ = s.run(cctx, "-s", serial, "shell", "pkill", "-f", "/data/local/tmp/agov-cloud/")
	return nil
}

func sanitizeID(s string) string {
	var b strings.Builder
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' || r == '_' {
			b.WriteRune(r)
		}
	}
	if b.Len() == 0 {
		return "default"
	}
	return b.String()
}

type ProvisionOptions struct {
	StayAwake       bool `json:"stayAwake"`
	DisableAnim     bool `json:"disableAnim"`
	EnableWifiADB   bool `json:"enableWifiAdb"`
	LowBrightness   bool `json:"lowBrightness"`
	MuteMedia       bool `json:"muteMedia"`
}

type ProvisionStepResult struct {
	Name   string `json:"name"`
	OK     bool   `json:"ok"`
	Detail string `json:"detail"`
}

type ProvisionResult struct {
	DeviceID string                `json:"deviceId"`
	ABI      string                `json:"abi"`
	WifiIP   string                `json:"wifiIp,omitempty"`
	OK       bool                  `json:"ok"`
	Steps    []ProvisionStepResult `json:"steps"`
}

// Provision prepares a freshly connected Android device for 24/7 AGOV Cloud automation in one click.
func (s *Service) Provision(ctx context.Context, serial string, opts ProvisionOptions) ProvisionResult {
	res := ProvisionResult{DeviceID: serial, OK: true}
	addStep := func(name string, err error, okDetail string) {
		if err != nil {
			res.OK = false
			res.Steps = append(res.Steps, ProvisionStepResult{Name: name, OK: false, Detail: err.Error()})
		} else {
			res.Steps = append(res.Steps, ProvisionStepResult{Name: name, OK: true, Detail: okDetail})
		}
	}

	cctx, cancel := context.WithTimeout(ctx, 25*time.Second)
	defer cancel()

	// 0. If user explicitly requested wireless ADB, run tcpip 5555 FIRST and wait for adbd to come back
	// BEFORE starting agov-agent & creating adb forward (otherwise tcpip restarts adbd and kills the tunnel!).
	if opts.EnableWifiADB {
		_, err := s.run(cctx, "-s", serial, "tcpip", "5555")
		if err == nil {
			_, _ = s.run(cctx, "-s", serial, "wait-for-device")
			time.Sleep(1200 * time.Millisecond)
		}
		wifiIP := s.queryWifiIP(cctx, serial)
		if wifiIP != "" {
			res.WifiIP = wifiIP + ":5555"
			s.SetAgentLAN(serial, wifiIP)
		}
		detail := "已开启 TCP 5555"
		if res.WifiIP != "" {
			detail = "无线地址 " + res.WifiIP
		}
		addStep("开启无线网络 ADB", err, detail)
	}

	// 1. Detect ABI & initialize AGOV working directory on device
	abi := s.queryProp(cctx, serial, "ro.product.cpu.abi")
	if abi == "" {
		abi = "arm64-v8a"
	}
	res.ABI = abi
	if wifiIP := s.queryWifiIP(cctx, serial); wifiIP != "" {
		s.SetAgentLAN(serial, wifiIP)
		if res.WifiIP == "" {
			res.WifiIP = wifiIP + ":18821"
		}
	}
	_, err := s.run(cctx, "-s", serial, "shell", "mkdir", "-p", "/data/local/tmp/agov-cloud/bin", "/data/local/tmp/agov-cloud/resources")
	addStep("初始化手机 AGOV 运行目录", err, "ABI="+abi+" · /data/local/tmp/agov-cloud")

	// 1b. Deploy and start precompiled SDK agov-agent binary (zero source code)
	if st, agentErr := s.DeployAndStartAgent(cctx, serial); agentErr != nil {
		addStep("烧录并启动 SDK 底座 (agov-agent)", agentErr, "")
	} else {
		lanNote := ""
		if lan := s.GetAgentLAN(serial); lan != "" {
			lanNote = " · 局域网 " + lan
		}
		addStep("烧录并启动 SDK 底座 (agov-agent)", nil, fmt.Sprintf("%s 已就绪 (%dx%d)%s", st.Agent, st.Width, st.Height, lanNote))
	}

	// 2. Stay awake while plugged in
	if opts.StayAwake {
		_, err := s.run(cctx, "-s", serial, "shell", "svc", "power", "stayon", "usb")
		addStep("开启充电常亮（防锁屏断流）", err, "已开启 USB 供电常亮")
	}

	// 3. Disable system animations for faster UI response
	if opts.DisableAnim {
		_, e1 := s.run(cctx, "-s", serial, "shell", "settings", "put", "global", "window_animation_scale", "0")
		_, e2 := s.run(cctx, "-s", serial, "shell", "settings", "put", "global", "transition_animation_scale", "0")
		_, e3 := s.run(cctx, "-s", serial, "shell", "settings", "put", "global", "animator_duration_scale", "0")
		var animErr error
		for _, e := range []error{e1, e2, e3} {
			if e != nil {
				animErr = e
				break
			}
		}
		addStep("关闭系统过渡动画（提速省电）", animErr, "3 项动画缩放已设为 0")
	}

	// 4. Low brightness for 24/7 heat reduction
	if opts.LowBrightness {
		_, e1 := s.run(cctx, "-s", serial, "shell", "settings", "put", "system", "screen_brightness_mode", "0")
		_, e2 := s.run(cctx, "-s", serial, "shell", "settings", "put", "system", "screen_brightness", "25")
		if e1 != nil {
			e2 = e1
		}
		addStep("调低屏幕亮度（防发热烧屏）", e2, "亮度已调至低功耗档")
	}

	// 5. Mute media volume
	if opts.MuteMedia {
		_, err := s.run(cctx, "-s", serial, "shell", "cmd", "media_session", "volume", "--stream", "3", "--set", "0")
		if err != nil {
			// Fallback on older Android versions
			_, err = s.run(cctx, "-s", serial, "shell", "media", "volume", "--stream", "3", "--set", "0")
		}
		addStep("静音媒体音量", err, "媒体音量已静音")
	}

	return res
}

// ListPackages lists installed third-party (and optionally system) Android packages on the device.
// Prefers v4 SDK agov-agent (/v1/apps) which works over both USB and Wi-Fi LAN and returns localized Chinese app names.
func (s *Service) ListPackages(ctx context.Context, serial string, includeSystem bool) ([]protocol.AppPackage, error) {
	if list, err := s.AgentListApps(ctx, serial, includeSystem); err == nil && len(list) > 0 {
		return list, nil
	}
	args := []string{"-s", serial, "shell", "pm", "list", "packages"}
	if !includeSystem {
		args = append(args, "-3")
	}
	out, err := s.run(ctx, args...)
	if err != nil {
		return nil, err
	}
	var list []protocol.AppPackage
	for _, line := range strings.Split(string(out), "\n") {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, "package:") {
			continue
		}
		pkg := strings.TrimPrefix(line, "package:")
		if pkg == "" {
			continue
		}
		parts := strings.Split(pkg, ".")
		label := parts[len(parts)-1]
		list = append(list, protocol.AppPackage{
			PackageName: pkg,
			Label:       label,
			System:      includeSystem && (strings.HasPrefix(pkg, "com.android.") || strings.HasPrefix(pkg, "android")),
		})
	}
	return list, nil
}

// AppAction performs launch / stop / clear / uninstall on an Android package.
// Prefers v4 SDK agov-agent (/v1/app/action) so it works over both USB and Wi-Fi LAN without ADB.
func (s *Service) AppAction(ctx context.Context, serial, action, pkg string) (string, error) {
	if pkg == "" {
		return "", errors.New("package name is required")
	}
	if out, err := s.AgentAppAction(ctx, serial, action, pkg, 0); err == nil {
		return out, nil
	}
	var out []byte
	var err error
	switch action {
	case "launch":
		out, err = s.run(ctx, "-s", serial, "shell", "monkey", "-p", pkg, "-c", "android.intent.category.LAUNCHER", "1")
	case "stop":
		out, err = s.run(ctx, "-s", serial, "shell", "am", "force-stop", pkg)
	case "clear":
		out, err = s.run(ctx, "-s", serial, "shell", "pm", "clear", pkg)
	case "uninstall":
		out, err = s.run(ctx, "-s", serial, "uninstall", pkg)
	default:
		return "", fmt.Errorf("unsupported app action: %s", action)
	}
	return strings.TrimSpace(string(out)), err
}

// RunShell executes an arbitrary shell command on an Android device and returns combined output.
// Prefers v4 SDK agov-agent (/v1/shell) so it works over both USB and Wi-Fi LAN without ADB.
func (s *Service) RunShell(ctx context.Context, serial, command string) (string, error) {
	command = strings.TrimSpace(command)
	if command == "" {
		return "", errors.New("empty command")
	}
	if out, err := s.AgentShell(ctx, serial, command); err == nil {
		return out, nil
	}
	cctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	out, err := s.run(cctx, "-s", serial, "shell", command)
	return strings.TrimSpace(string(out)), err
}

// WriteRemoteTextFile writes text content to a file path on the Android device.
func (s *Service) WriteRemoteTextFile(ctx context.Context, serial, remotePath, content string) error {
	if remotePath == "" {
		remotePath = "/sdcard/Download/agov_text.txt"
	}
	tmp, err := os.CreateTemp("", "agov-txt-*.txt")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	defer os.Remove(tmpPath)
	if _, err := tmp.WriteString(content); err != nil {
		tmp.Close()
		return err
	}
	tmp.Close()
	return s.PushFile(ctx, serial, tmpPath, remotePath)
}
