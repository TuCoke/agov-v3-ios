package main

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	frpclient "github.com/fatedier/frp/client"
	v1 "github.com/fatedier/frp/pkg/config/v1"
)

type cloudBindConfig struct {
	// Cloud-managed mode fields / 云端托管模式字段（连接 HotGo 服务端）
	ServerURL   string `json:"serverUrl,omitempty"`
	DeviceToken string `json:"deviceToken,omitempty"`
	// Direct FRP mode fields (works without HotGo server) / 直连 FRP 模式字段（免 HotGo 独立穿透）
	FRPSAddr    string `json:"frpsAddr,omitempty"`
	FRPSToken   string `json:"frpsToken,omitempty"`
	RelaySecret string `json:"relaySecret,omitempty"`
	UserID      string `json:"userId,omitempty"`
	// AllowRelay controls whether STCP server relay fallback is exposed (default false = strict XTCP P2P 0-traffic).
	// AllowRelay 控制是否暴露 STCP 云转发兜底（默认 false = 纯 XTCP P2P 穿透，0 服务器视频流量）。
	AllowRelay bool   `json:"allowRelay,omitempty"`
	DeviceID   string `json:"deviceId"`
	Name       string `json:"name"`
}

type cloudRelayStatus struct {
	Bound      bool   `json:"bound"`
	DirectMode bool   `json:"directMode"`
	FRPMode    string `json:"frpMode,omitempty"` // xtcp_only | xtcp+stcp
	ServerURL  string `json:"serverUrl,omitempty"`
	DeviceID   string `json:"deviceId,omitempty"`
	FRPRunning bool   `json:"frpRunning"`
	FRPSAddr   string `json:"frpsAddr,omitempty"`
	PublicIPv6 string `json:"publicIpv6,omitempty"`
	LastSync   string `json:"lastSync,omitempty"`
	LastError  string `json:"lastError,omitempty"`
}

type phoneCloudRelay struct {
	platform   string
	localPort  int
	configPath string

	mu        sync.Mutex
	cfg       cloudBindConfig
	status    cloudRelayStatus
	frpSvc    *frpclient.Service
	frpCancel context.CancelFunc
	lastKey   string
	wakeCh    chan struct{}
}

func newPhoneCloudRelay(platform string, listenAddr string, defaultCfgPath string) *phoneCloudRelay {
	port := 18821
	if platform == "ios" {
		port = 8820
	}
	if _, pStr, err := net.SplitHostPort(listenAddr); err == nil {
		if p, err := strconv.Atoi(pStr); err == nil && p > 0 {
			port = p
		}
	}
	cfgPath := os.Getenv("AGOV_CLOUD_CONFIG")
	if cfgPath == "" {
		cfgPath = defaultCfgPath
	}
	r := &phoneCloudRelay{
		platform:   platform,
		localPort:  port,
		configPath: cfgPath,
		wakeCh:     make(chan struct{}, 1),
	}
	r.loadConfig()
	return r
}

// detectHardwareSerial returns Android's immutable ro.serialno (falls back to hostname).
// detectHardwareSerial reads a stable canonical Android hardware ID with 3-tier fallback
// (ro.serialno -> ro.boot.serialno -> settings secure android_id) for Huawei/Honor/OPPO/vivo/Xiaomi compatibility.
// detectHardwareSerial 按三级回退（ro.serialno -> ro.boot.serialno -> android_id）读取稳定的硬件唯一 ID，兼容华为/荣耀等全品牌机型。
func detectHardwareSerial(platform string) string {
	if platform == "android" {
		for _, prop := range []string{"ro.serialno", "ro.boot.serialno"} {
			if out, err := exec.Command("getprop", prop).Output(); err == nil {
				if s := strings.TrimSpace(string(out)); s != "" && !strings.EqualFold(s, "unknown") {
					return s
				}
			}
		}
		if out, err := exec.Command("settings", "get", "secure", "android_id").Output(); err == nil {
			if s := strings.TrimSpace(string(out)); s != "" && s != "null" && !strings.EqualFold(s, "unknown") {
				return s
			}
		}
	}
	if host, err := os.Hostname(); err == nil && host != "" && host != "localhost" {
		return host
	}
	return platform + "-phone"
}

func (r *phoneCloudRelay) loadConfig() {
	if raw, err := os.ReadFile(r.configPath); err == nil {
		var saved cloudBindConfig
		if json.Unmarshal(raw, &saved) == nil {
			r.cfg = saved
		}
	}
	if v := strings.TrimSpace(os.Getenv("AGOV_CLOUD_SERVER")); v != "" {
		r.cfg.ServerURL = strings.TrimRight(v, "/")
	}
	if v := strings.TrimSpace(os.Getenv("AGOV_CLOUD_TOKEN")); v != "" {
		r.cfg.DeviceToken = v
	}
	if v := strings.TrimSpace(os.Getenv("AGOV_DEVICE_ID")); v != "" {
		r.cfg.DeviceID = v
	}
	if r.cfg.DeviceID == "" || r.cfg.DeviceID == "localhost" {
		r.cfg.DeviceID = detectHardwareSerial(r.platform)
	}
	if r.cfg.Name == "" {
		r.cfg.Name = r.cfg.DeviceID
	}
	r.status.DirectMode = r.cfg.FRPSAddr != "" && r.cfg.FRPSToken != ""
	r.status.Bound = (r.cfg.ServerURL != "" && r.cfg.DeviceToken != "") || r.status.DirectMode
	r.status.ServerURL = cfgOrEmpty(r.cfg.ServerURL)
	r.status.FRPSAddr = r.cfg.FRPSAddr
	r.status.DeviceID = r.cfg.DeviceID
}

func cfgOrEmpty(s string) string { return strings.TrimSpace(s) }

func (r *phoneCloudRelay) Bind(cfg cloudBindConfig) error {
	cfg.ServerURL = strings.TrimRight(strings.TrimSpace(cfg.ServerURL), "/")
	cfg.DeviceToken = strings.TrimSpace(cfg.DeviceToken)
	cfg.FRPSAddr = strings.TrimSpace(cfg.FRPSAddr)
	cfg.FRPSToken = strings.TrimSpace(cfg.FRPSToken)
	cfg.RelaySecret = strings.TrimSpace(cfg.RelaySecret)
	cfg.UserID = strings.TrimSpace(cfg.UserID)
	cfg.DeviceID = strings.TrimSpace(cfg.DeviceID)
	cfg.Name = strings.TrimSpace(cfg.Name)

	isDirect := cfg.FRPSAddr != "" && cfg.FRPSToken != ""
	isCloud := cfg.ServerURL != "" && cfg.DeviceToken != ""
	if !isDirect && !isCloud {
		return fmt.Errorf("请提供云端地址+令牌，或直连 FRP 地址+Token")
	}
	if isDirect {
		if cfg.UserID == "" {
			cfg.UserID = "direct"
		}
		if cfg.RelaySecret == "" {
			cfg.RelaySecret = cfg.FRPSToken
		}
	}
	if cfg.DeviceID == "" {
		cfg.DeviceID = r.cfg.DeviceID
	}
	if cfg.Name == "" {
		cfg.Name = cfg.DeviceID
	}
	_ = os.MkdirAll(filepath.Dir(r.configPath), 0o755)
	b, _ := json.MarshalIndent(cfg, "", "  ")
	_ = os.WriteFile(r.configPath, b, 0o600)

	r.mu.Lock()
	r.cfg = cfg
	r.lastKey = ""
	r.status.Bound = true
	r.status.DirectMode = isDirect
	r.status.ServerURL = cfg.ServerURL
	r.status.FRPSAddr = cfg.FRPSAddr
	r.status.DeviceID = cfg.DeviceID
	r.status.LastError = ""
	r.mu.Unlock()

	select {
	case r.wakeCh <- struct{}{}:
	default:
	}
	return nil
}

func (r *phoneCloudRelay) Status() cloudRelayStatus {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.status
}

func (r *phoneCloudRelay) Start() {
	go func() {
		r.syncOnce()
		tk := time.NewTicker(30 * time.Second)
		defer tk.Stop()
		for {
			select {
			case <-tk.C:
				r.syncOnce()
			case <-r.wakeCh:
				r.syncOnce()
			}
		}
	}()
}

func detectPublicIPv6() string {
	ifaces, err := net.Interfaces()
	if err != nil {
		return ""
	}
	for _, iface := range ifaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}
		for _, a := range addrs {
			var ip net.IP
			switch v := a.(type) {
			case *net.IPNet:
				ip = v.IP
			case *net.IPAddr:
				ip = v.IP
			}
			if ip == nil || ip.To4() != nil || !ip.IsGlobalUnicast() || ip.IsPrivate() {
				continue
			}
			return ip.String()
		}
	}
	return ""
}

func sanitizeProxyKey(id string) string {
	var b strings.Builder
	for _, r := range id {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' || r == '_' {
			b.WriteRune(r)
		} else {
			b.WriteByte('_')
		}
	}
	out := b.String()
	if out == "" {
		return "dev"
	}
	if len(out) > 48 {
		sum := sha256.Sum256([]byte(id))
		return out[:32] + "_" + hex.EncodeToString(sum[:4])
	}
	return out
}

func derivePhoneSecretKey(relaySecret, deviceID string) string {
	mac := hmac.New(sha256.New, []byte(relaySecret))
	mac.Write([]byte("sk:" + deviceID))
	return hex.EncodeToString(mac.Sum(nil))[:32]
}

func (r *phoneCloudRelay) syncOnce() {
	r.mu.Lock()
	cfg := r.cfg
	r.mu.Unlock()

	ipv6 := detectPublicIPv6()
	// Direct FRP mode (no HotGo server required): maintain embedded frpc directly against frpsAddr.
	// 直连 FRP 模式（免 HotGo 后端）：直接对接 frpsAddr 维持嵌入式 frpc 隧道。
	if cfg.FRPSAddr != "" && cfg.FRPSToken != "" {
		userID := cfg.UserID
		if userID == "" {
			userID = "direct"
		}
		relaySec := cfg.RelaySecret
		if relaySec == "" {
			relaySec = cfg.FRPSToken
		}
		wantKey := fmt.Sprintf("direct|%s|%s|%s|%v", cfg.FRPSAddr, userID, cfg.DeviceID, cfg.AllowRelay)
		r.mu.Lock()
		r.status.LastSync = time.Now().UTC().Format(time.RFC3339)
		r.status.PublicIPv6 = ipv6
		r.status.FRPSAddr = cfg.FRPSAddr
		needRestart := r.frpSvc == nil || r.lastKey != wantKey
		r.mu.Unlock()
		if needRestart {
			r.startEmbeddedFRP(cfg.DeviceID, cfg.FRPSAddr, cfg.FRPSToken, "", relaySec, userID, cfg.AllowRelay, wantKey)
		}
		return
	}

	if cfg.ServerURL == "" || cfg.DeviceToken == "" {
		return
	}
	body, _ := json.Marshal(map[string]any{
		"deviceId": cfg.DeviceID,
		"name":     cfg.Name,
		"platform": r.platform,
		"ipv6":     ipv6,
		"port":     r.localPort,
	})
	req, err := http.NewRequest(http.MethodPost, cfg.ServerURL+"/api/v1/device/checkin", bytes.NewReader(body))
	if err != nil {
		return
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+cfg.DeviceToken)
	cli := &http.Client{Timeout: 8 * time.Second}
	resp, err := cli.Do(req)
	if err != nil {
		r.mu.Lock()
		r.status.LastError = err.Error()
		r.status.PublicIPv6 = ipv6
		r.mu.Unlock()
		return
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		r.mu.Lock()
		r.status.LastError = fmt.Sprintf("checkin HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(raw)))
		r.mu.Unlock()
		return
	}
	var ck struct {
		Ticket      string `json:"ticket"`
		FRPSAddr    string `json:"frpsAddr"`
		FRPSToken   string `json:"frpsToken"`
		RelaySecret string `json:"relaySecret"`
		UserID      string `json:"userId"`
	}
	if err := json.Unmarshal(raw, &ck); err != nil {
		return
	}

	wantKey := fmt.Sprintf("cloud|%s|%s|%s|%v", ck.FRPSAddr, ck.UserID, cfg.DeviceID, cfg.AllowRelay)
	r.mu.Lock()
	r.status.LastSync = time.Now().UTC().Format(time.RFC3339)
	r.status.PublicIPv6 = ipv6
	r.status.FRPSAddr = ck.FRPSAddr
	r.status.LastError = ""
	needRestart := r.frpSvc == nil || r.lastKey != wantKey
	r.mu.Unlock()

	if !needRestart || ck.FRPSAddr == "" || ck.Ticket == "" || ck.UserID == "" || ck.RelaySecret == "" {
		return
	}
	r.startEmbeddedFRP(cfg.DeviceID, ck.FRPSAddr, ck.FRPSToken, ck.Ticket, ck.RelaySecret, ck.UserID, cfg.AllowRelay, wantKey)
}

func (r *phoneCloudRelay) startEmbeddedFRP(deviceID, frpsAddr, frpsToken, ticket, relaySecret, userID string, allowRelay bool, keyTag string) {
	host, portStr, err := net.SplitHostPort(strings.TrimSpace(frpsAddr))
	port := 7001
	if err != nil {
		host = strings.TrimSpace(frpsAddr)
	} else if p, e := strconv.Atoi(portStr); e == nil && p > 0 {
		port = p
	}

	loginFailExit := false
	common := &v1.ClientCommonConfig{
		User:          userID,
		ServerAddr:    host,
		ServerPort:    port,
		LoginFailExit: &loginFailExit,
	}
	if ticket != "" {
		common.Metadatas = map[string]string{"token": ticket}
	}
	if frpsToken != "" {
		common.Auth.Method = v1.AuthMethodToken
		common.Auth.Token = frpsToken
	}
	// 打洞 STUN 指向自建 coturn（49.235.187.13:3478），替换默认国外 STUN。
	common.NatHoleSTUNServer = pickBestSTUN()
	// 与 frps 的 transport.heartbeatTimeout=90 对齐：tcpMux 下默认不发应用层心跳会被服务端每 90 秒踢掉，
	// 导致代理反复重注册、XTCP 隧道周期中断。这里显式开启应用层心跳（30s/90s）。
	common.Transport.HeartbeatInterval = 30
	common.Transport.HeartbeatTimeout = 90
	common.Complete()

	key := sanitizeProxyKey(deviceID)
	sk := derivePhoneSecretKey(relaySecret, deviceID)
	xtcp := &v1.XTCPProxyConfig{
		ProxyBaseConfig: v1.ProxyBaseConfig{
			Name: key + "-xtcp",
			Type: string(v1.ProxyTypeXTCP),
			ProxyBackend: v1.ProxyBackend{
				LocalIP:   "127.0.0.1",
				LocalPort: r.localPort,
			},
		},
		Secretkey:  sk,
		AllowUsers: []string{userID},
	}
	xtcp.Complete(common.User)

	proxies := []v1.ProxyConfigurer{xtcp}
	modeLabel := "xtcp_only"
	if allowRelay {
		// Only expose STCP relay proxy when explicitly enabled (prevents unintended server bandwidth usage).
		// 仅在显式开启云转发时才注册 STCP 中继代理，默认纯 XTCP 绝不消耗服务器视频流量。
		stcp := &v1.STCPProxyConfig{
			ProxyBaseConfig: v1.ProxyBaseConfig{
				Name: key + "-stcp",
				Type: string(v1.ProxyTypeSTCP),
				ProxyBackend: v1.ProxyBackend{
					LocalIP:   "127.0.0.1",
					LocalPort: r.localPort,
				},
			},
			Secretkey:  sk,
			AllowUsers: []string{userID},
		}
		stcp.Complete(common.User)
		proxies = append(proxies, stcp)
		modeLabel = "xtcp+stcp"
	}

	svc, err := frpclient.NewService(frpclient.ServiceOptions{
		Common:    common,
		ProxyCfgs: proxies,
	})
	if err != nil {
		r.mu.Lock()
		r.status.LastError = "frpc init: " + err.Error()
		r.mu.Unlock()
		return
	}

	r.mu.Lock()
	if r.frpCancel != nil {
		r.frpCancel()
	}
	if r.frpSvc != nil {
		r.frpSvc.GracefulClose(300 * time.Millisecond)
	}
	ctx, cancel := context.WithCancel(context.Background())
	r.frpSvc = svc
	r.frpCancel = cancel
	r.lastKey = keyTag
	r.status.FRPRunning = true
	r.status.FRPMode = modeLabel
	r.mu.Unlock()

	log.Printf("[cloud-relay] phone frpc started -> %s (%s mode=%s)", frpsAddr, key, modeLabel)
	go func() {
		err := svc.Run(ctx)
		r.mu.Lock()
		if r.frpSvc == svc {
			r.frpSvc = nil
			r.frpCancel = nil
			r.status.FRPRunning = false
			if err != nil && ctx.Err() == nil {
				r.status.LastError = err.Error()
			}
		}
		r.mu.Unlock()
	}()
}

func (r *phoneCloudRelay) registerRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /v1/cloud/status", func(w http.ResponseWriter, req *http.Request) {
		writeJSON(w, 200, r.Status())
	})
	mux.HandleFunc("POST /v1/cloud/bind", func(w http.ResponseWriter, req *http.Request) {
		var cfg cloudBindConfig
		if err := json.NewDecoder(req.Body).Decode(&cfg); err != nil {
			writeJSON(w, 400, map[string]string{"error": err.Error()})
			return
		}
		if err := r.Bind(cfg); err != nil {
			writeJSON(w, 400, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, 200, r.Status())
	})
	mux.HandleFunc("GET /v1/files/stat", func(w http.ResponseWriter, req *http.Request) {
		p := strings.TrimSpace(req.URL.Query().Get("path"))
		if p == "" {
			writeJSON(w, 400, map[string]string{"error": "path required"})
			return
		}
		f, err := os.Open(p)
		if err != nil {
			writeJSON(w, 200, map[string]any{"exists": false})
			return
		}
		defer f.Close()
		info, err := f.Stat()
		if err != nil || info.IsDir() {
			writeJSON(w, 200, map[string]any{"exists": false})
			return
		}
		h := sha256.New()
		_, _ = io.Copy(h, f)
		writeJSON(w, 200, map[string]any{
			"exists": true,
			"size":   info.Size(),
			"sha256": hex.EncodeToString(h.Sum(nil)),
		})
	})
}
