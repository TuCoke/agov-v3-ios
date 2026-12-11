package app

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	qrcode "github.com/skip2/go-qrcode"
)

const (
	agentAPKFilename = "AGOVCloud-Agent.apk"
	apkPresetCfgKey  = "apk_preset_v1"
)

// APKPresetConfig holds user-configurable connection settings dynamically injected into downloaded APKs.
// APKPresetConfig 保存桌面端动态配置的连接参数，手机扫码下载 APK 时自动注入到 v2 签名块中，实现零手输上线。
type APKPresetConfig struct {
	FRPSAddr    string `json:"frpsAddr,omitempty"`
	FRPSToken   string `json:"frpsToken,omitempty"`
	RelaySecret string `json:"relaySecret,omitempty"`
	UserID      string `json:"userId,omitempty"`
	AllowRelay  bool   `json:"allowRelay"`
	ServerURL   string `json:"serverUrl,omitempty"`
	DeviceToken string `json:"deviceToken,omitempty"`
}

func (c APKPresetConfig) isConfigured() bool {
	return (c.FRPSAddr != "" && c.FRPSToken != "") || (c.ServerURL != "" && c.DeviceToken != "")
}

func (s *Server) loadAPKPreset() APKPresetConfig {
	var cfg APKPresetConfig
	if s.Store == nil {
		return cfg
	}
	if kv, err := s.Store.GetAllConfigs(); err == nil {
		if raw := strings.TrimSpace(kv[apkPresetCfgKey]); raw != "" {
			_ = json.Unmarshal([]byte(raw), &cfg)
		}
	}
	return cfg
}

func (s *Server) saveAPKPreset(cfg APKPresetConfig) error {
	cfg.FRPSAddr = strings.TrimSpace(cfg.FRPSAddr)
	cfg.FRPSToken = strings.TrimSpace(cfg.FRPSToken)
	cfg.RelaySecret = strings.TrimSpace(cfg.RelaySecret)
	cfg.UserID = strings.TrimSpace(cfg.UserID)
	cfg.ServerURL = strings.TrimRight(strings.TrimSpace(cfg.ServerURL), "/")
	cfg.DeviceToken = strings.TrimSpace(cfg.DeviceToken)
	if cfg.FRPSAddr != "" && cfg.FRPSToken != "" {
		if cfg.RelaySecret == "" {
			cfg.RelaySecret = cfg.FRPSToken
		}
		if cfg.UserID == "" {
			cfg.UserID = "direct"
		}
	}
	if s.Store == nil {
		return nil
	}
	raw, err := json.Marshal(cfg)
	if err != nil {
		return err
	}
	return s.Store.SetConfigs(map[string]string{apkPresetCfgKey: string(raw)})
}

// findAgentAPK locates the built Android agent APK next to the desktop binary or workspace out/.
// findAgentAPK 在桌面端程序同级目录或工程 out/ 目录中查找已编译的安卓底座 APK。
func findAgentAPK() (string, os.FileInfo) {
	candidates := []string{}
	if exe, err := os.Executable(); err == nil {
		exeDir := filepath.Dir(exe)
		candidates = append(candidates,
			filepath.Join(exeDir, agentAPKFilename),
			filepath.Join(exeDir, "downloads", agentAPKFilename),
		)
	}
	candidates = append(candidates,
		filepath.Join("out", agentAPKFilename),
		filepath.Join("..", "out", agentAPKFilename),
		filepath.Join("..", "..", "out", agentAPKFilename),
	)
	for _, p := range candidates {
		if info, err := os.Stat(p); err == nil && !info.IsDir() && info.Size() > 0 {
			return p, info
		}
	}
	return "", nil
}

// isPrivateLANIPv4 returns true only for RFC1918 private LAN addresses (excludes Clash/TUN 198.18/15, CGNAT 100.64/10, etc.).
// isPrivateLANIPv4 仅匹配真正的 RFC1918 局域网私有 IPv4，过滤 Clash/TUN（198.18.x.x）等虚拟网卡地址。
func isPrivateLANIPv4(ip net.IP) bool {
	ip4 := ip.To4()
	if ip4 == nil || ip4.IsLoopback() || ip4.IsLinkLocalUnicast() {
		return false
	}
	if ip4[0] == 192 && ip4[1] == 168 {
		return true
	}
	if ip4[0] == 10 {
		return true
	}
	if ip4[0] == 172 && ip4[1] >= 16 && ip4[1] <= 31 {
		return true
	}
	return false
}

// isVirtualIfaceName checks common VPN/VM/TUN adapter name keywords.
// isVirtualIfaceName 判断网卡名称是否属于常见代理/虚拟机虚拟网卡。
func isVirtualIfaceName(name string) bool {
	lower := strings.ToLower(name)
	for _, kw := range []string{"tun", "tap", "clash", "mihomo", "wintun", "meta", "vmware", "virtualbox", "vethernet", "docker", "wsl", "tailscale", "zerotier"} {
		if strings.Contains(lower, kw) {
			return true
		}
	}
	return false
}

// detectLANIPv4 returns the host's primary private LAN IPv4 address for phone QR downloads.
// detectLANIPv4 自动获取本机局域网 IPv4 地址，用于生成手机扫码下载 APK 的局域网链接。
func detectLANIPv4() string {
	// Prefer the outbound default-route interface only when it is a real RFC1918 LAN IP.
	// 优先检查默认出口网卡，仅当其为真实 RFC1918 局域网 IP 时直接采用（避开 198.18.x.x 代理虚拟网卡）。
	if conn, err := net.Dial("udp", "223.5.5.5:53"); err == nil {
		defer conn.Close()
		if addr, ok := conn.LocalAddr().(*net.UDPAddr); ok {
			if isPrivateLANIPv4(addr.IP) {
				return addr.IP.To4().String()
			}
		}
	}
	ifaces, err := net.Interfaces()
	if err != nil {
		return "127.0.0.1"
	}
	var best192, best10, best172, virtualFallback string
	for _, iface := range ifaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		isVirt := isVirtualIfaceName(iface.Name)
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
			if !isPrivateLANIPv4(ip) {
				continue
			}
			s := ip.To4().String()
			if isVirt {
				if virtualFallback == "" {
					virtualFallback = s
				}
				continue
			}
			if strings.HasPrefix(s, "192.168.") && best192 == "" {
				best192 = s
			} else if strings.HasPrefix(s, "10.") && best10 == "" {
				best10 = s
			} else if best172 == "" {
				best172 = s
			}
		}
	}
	for _, c := range []string{best192, best10, best172, virtualFallback} {
		if c != "" {
			return c
		}
	}
	return "127.0.0.1"
}

// extractRequestPort extracts the HTTP port from Host header with fallback to 18820.
// extractRequestPort 从请求 Host 头解析当前服务端口，默认回退为 18820。
func extractRequestPort(r *http.Request) string {
	if _, port, err := net.SplitHostPort(r.Host); err == nil && port != "" {
		return port
	}
	return "18820"
}

// registerAPKRoutes registers local APK download and offline QR code endpoints.
// registerAPKRoutes 注册安卓底座 APK 下载与离线二维码图片接口，供局域网手机直接扫码安装。
func (s *Server) registerAPKRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /download/agov-agent.apk", func(w http.ResponseWriter, r *http.Request) {
		apkPath, info := findAgentAPK()
		if apkPath == "" || info == nil {
			writeJSON(w, http.StatusNotFound, map[string]string{
				"error": "未找到 AGOVCloud-Agent.apk，请先编译打包安卓 APK",
			})
			return
		}
		w.Header().Set("Content-Type", "application/vnd.android.package-archive")
		w.Header().Set("Content-Disposition", `attachment; filename="`+agentAPKFilename+`"`)
		w.Header().Set("Cache-Control", "no-store")

		preset := s.loadAPKPreset()
		if preset.isConfigured() {
			if raw, err := os.ReadFile(apkPath); err == nil {
				if payload, err := json.Marshal(preset); err == nil {
					if injected, err := InjectAPKChannelConfig(raw, payload); err == nil {
						w.Header().Set("Content-Length", strconv.Itoa(len(injected)))
						if r.Method != http.MethodHead {
							_, _ = w.Write(injected)
						}
						return
					}
				}
			}
		}
		http.ServeFile(w, r, apkPath)
	})

	mux.HandleFunc("GET /api/apk/preset", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, s.loadAPKPreset())
	})

	mux.HandleFunc("POST /api/apk/preset", func(w http.ResponseWriter, r *http.Request) {
		var cfg APKPresetConfig
		if err := json.NewDecoder(r.Body).Decode(&cfg); err != nil {
			writeErr(w, http.StatusBadRequest, err)
			return
		}
		if err := s.saveAPKPreset(cfg); err != nil {
			writeErr(w, http.StatusInternalServerError, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "preset": s.loadAPKPreset()})
	})

	mux.HandleFunc("GET /api/apk/info", func(w http.ResponseWriter, r *http.Request) {
		apkPath, info := findAgentAPK()
		lanIP := detectLANIPv4()
		port := extractRequestPort(r)
		downloadURL := "http://" + lanIP + ":" + port + "/download/agov-agent.apk"
		var sizeBytes int64
		available := false
		version := ""
		if apkPath != "" && info != nil {
			available = true
			sizeBytes = info.Size()
			verFile := filepath.Join(filepath.Dir(apkPath), "AGOVCloud-Agent.version")
			if rawVer, err := os.ReadFile(verFile); err == nil {
				version = strings.TrimSpace(string(rawVer))
			}
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"available":   available,
			"filename":    agentAPKFilename,
			"version":     version,
			"sizeBytes":   sizeBytes,
			"lanIp":       lanIP,
			"port":        port,
			"downloadUrl": downloadURL,
			"qrUrl":       "/api/apk/qr.png",
			"preset":      s.loadAPKPreset(),
		})
	})

	mux.HandleFunc("GET /api/apk/qr.png", func(w http.ResponseWriter, r *http.Request) {
		text := strings.TrimSpace(r.URL.Query().Get("text"))
		if text == "" {
			lanIP := detectLANIPv4()
			port := extractRequestPort(r)
			text = "http://" + lanIP + ":" + port + "/download/agov-agent.apk"
		}
		png, err := qrcode.Encode(text, qrcode.Medium, 256)
		if err != nil {
			writeErr(w, http.StatusInternalServerError, err)
			return
		}
		w.Header().Set("Content-Type", "image/png")
		w.Header().Set("Cache-Control", "no-store")
		_, _ = w.Write(png)
	})

	// Wireless ADB one-click pairing & APK activation (no USB cable, no third-party Shizuku app required).
	// 无线调试一键配对并激活手机端 AGOV云控 APK（免插线、免安装第三方 Shizuku）。
	mux.HandleFunc("POST /api/adb/wireless-activate", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			PairAddr    string `json:"pairAddr"`
			PairCode    string `json:"pairCode"`
			ConnectAddr string `json:"connectAddr"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeErr(w, http.StatusBadRequest, err)
			return
		}
		req.PairAddr = strings.TrimSpace(req.PairAddr)
		req.PairCode = strings.TrimSpace(req.PairCode)
		req.ConnectAddr = strings.TrimSpace(req.ConnectAddr)
		if req.ConnectAddr == "" {
			writeErr(w, http.StatusBadRequest, errors.New("请填写无线调试连接地址（如 192.168.10.163:42093）"))
			return
		}
		adbBin := resolveADBBinary()
		ctx, cancel := context.WithTimeout(r.Context(), 25*time.Second)
		defer cancel()

		var logs []string
		if req.PairAddr != "" && req.PairCode != "" {
			out, err := exec.CommandContext(ctx, adbBin, "pair", req.PairAddr, req.PairCode).CombinedOutput()
			logs = append(logs, "pair: "+strings.TrimSpace(string(out)))
			if err != nil {
				writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "无线配对失败: " + strings.TrimSpace(string(out)), "logs": logs})
				return
			}
		}
		out, err := exec.CommandContext(ctx, adbBin, "connect", req.ConnectAddr).CombinedOutput()
		logs = append(logs, "connect: "+strings.TrimSpace(string(out)))
		if err != nil || strings.Contains(strings.ToLower(string(out)), "failed") || strings.Contains(strings.ToLower(string(out)), "cannot") {
			writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "无线连接失败: " + strings.TrimSpace(string(out)), "logs": logs})
			return
		}

		// Locate libagov_script.so inside installed dev.agov.host APK and start it detached under shell UID 2000.
		// 查找手机已安装的 dev.agov.host 内置底座二进制，并以 shell 权限后台脱离启动。
		launchCmd := `BIN=$(ls /data/app/*/dev.agov.host*/lib/arm64/libagov_script.so /data/app/*/*/dev.agov.host*/lib/arm64/libagov_script.so 2>/dev/null | head -n 1); ` +
			`if [ -z "$BIN" ]; then echo "NOT_INSTALLED"; exit 2; fi; ` +
			`DIR=$(dirname "$BIN"); ` +
			`pkill -9 -f libagov_script.so 2>/dev/null || true; ` +
			`nohup env LD_LIBRARY_PATH="$DIR" "$BIN" >/data/local/tmp/agov-agent.log 2>&1 </dev/null & ` +
			`sleep 1; echo "STARTED:$BIN"`
		out, err = exec.CommandContext(ctx, adbBin, "-s", req.ConnectAddr, "shell", launchCmd).CombinedOutput()
		outStr := strings.TrimSpace(string(out))
		logs = append(logs, "activate: "+outStr)
		if err != nil || strings.Contains(outStr, "NOT_INSTALLED") {
			writeJSON(w, http.StatusBadRequest, map[string]any{
				"ok":    false,
				"error": "手机尚未安装 AGOV云控 APK 或激活失败: " + outStr,
				"logs":  logs,
			})
			return
		}
		go s.Transport.Refresh(context.Background())
		writeJSON(w, http.StatusOK, map[string]any{
			"ok":   true,
			"msg":  "无线调试激活成功！底座已在后台运行，无需 Shizuku",
			"logs": logs,
		})
	})
}

// resolveADBBinary finds bundled or system adb.exe for wireless activation.
// resolveADBBinary 查找内置或系统 adb 可执行文件路径。
func resolveADBBinary() string {
	candidates := []string{}
	if exe, err := os.Executable(); err == nil {
		candidates = append(candidates, filepath.Join(filepath.Dir(exe), "adb", "adb.exe"))
	}
	candidates = append(candidates,
		`C:\Users\Public\android-sdk\platform-tools\adb.exe`,
		filepath.Join("out", "adb", "adb.exe"),
	)
	for _, p := range candidates {
		if info, err := os.Stat(p); err == nil && !info.IsDir() {
			return p
		}
	}
	return "adb"
}
