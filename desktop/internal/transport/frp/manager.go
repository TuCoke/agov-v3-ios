package frp

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"log"
	"net"
	"strconv"
	"strings"
	"sync"
	"time"

	frpclient "github.com/fatedier/frp/client"
	v1 "github.com/fatedier/frp/pkg/config/v1"
)

// Target describes one local device endpoint exposed by a Host node.
// Target 描述宿主机（Host 节点）通过 FRP 向外暴露的单个设备本地端点。
type Target struct {
	DeviceID  string `json:"deviceId"`
	Name      string `json:"name"`
	Platform  string `json:"platform"`
	LocalIP   string `json:"localIp"`
	LocalPort int    `json:"localPort"`
}

// TunnelInfo describes an active proxy (host mode) or local mapped visitor (viewer mode).
type TunnelInfo struct {
	DeviceID  string `json:"deviceId"`
	Name      string `json:"name"`
	Platform  string `json:"platform"`
	Node      string `json:"node,omitempty"`
	ProxyName string `json:"proxyName"`
	Mode      string `json:"mode"` // xtcp+stcp
	LocalAddr string `json:"localAddr"`
}

// Status is returned to the UI and HTTP API.
type Status struct {
	Running   bool         `json:"running"`
	Mode      string       `json:"mode"` // off | host | viewer
	FRPSAddr  string       `json:"frpsAddr,omitempty"`
	UserID    string       `json:"userId,omitempty"`
	StartedAt string       `json:"startedAt,omitempty"`
	LastError string       `json:"lastError,omitempty"`
	Tunnels   []TunnelInfo `json:"tunnels"`
}

// Options contains credentials returned by agov-server /api/v1/relay/ticket.
type Options struct {
	FRPSAddr    string
	FRPSToken   string
	Ticket      string
	RelaySecret string
	UserID      string
}

type Manager struct {
	mu     sync.Mutex
	svc    *frpclient.Service
	cancel context.CancelFunc
	status Status
}

func NewManager() *Manager {
	return &Manager{
		status: Status{Mode: "off", Tunnels: []TunnelInfo{}},
	}
}

func (m *Manager) Status() Status {
	m.mu.Lock()
	defer m.mu.Unlock()
	cp := m.status
	cp.Tunnels = append([]TunnelInfo(nil), m.status.Tunnels...)
	return cp
}

func (m *Manager) Stop() {
	m.mu.Lock()
	cancel := m.cancel
	svc := m.svc
	m.cancel = nil
	m.svc = nil
	m.status = Status{Mode: "off", Tunnels: []TunnelInfo{}}
	m.mu.Unlock()

	if cancel != nil {
		cancel()
	}
	if svc != nil {
		svc.GracefulClose(500 * time.Millisecond)
	}
}

func parseHostPort(addr string) (string, int, error) {
	addr = strings.TrimSpace(addr)
	if addr == "" {
		return "", 0, errors.New("frps 地址为空")
	}
	host, portStr, err := net.SplitHostPort(addr)
	if err != nil {
		return addr, 7000, nil
	}
	port, err := strconv.Atoi(portStr)
	if err != nil || port <= 0 || port > 65535 {
		return "", 0, fmt.Errorf("无效的 frps 端口: %s", portStr)
	}
	return host, port, nil
}

func sanitizeKey(id string) string {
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

func deriveSecretKey(relaySecret, deviceID string) string {
	mac := hmac.New(sha256.New, []byte(relaySecret))
	mac.Write([]byte("sk:" + deviceID))
	return hex.EncodeToString(mac.Sum(nil))[:32]
}

// detectDirectPhysicalIPv4 returns the host's primary physical LAN IPv4 address (excluding Clash/TUN/VM virtual adapters)
// so frpc can bind ConnectServerLocalIP directly to the physical NIC and bypass VPN/TUN proxy interception.
// detectDirectPhysicalIPv4 自动识别物理网卡（以太网/Wi-Fi）的真实局域网 IPv4，过滤 Clash/Mihomo/TUN 等虚拟代理网卡，
// 让 frpc 直接绑定物理网卡直连 frps，彻底绕过系统代理与 TUN 劫持。
func detectDirectPhysicalIPv4() string {
	ifaces, err := net.Interfaces()
	if err != nil {
		return ""
	}
	var best192, best10, best172 string
	for _, ifc := range ifaces {
		if ifc.Flags&net.FlagUp == 0 || ifc.Flags&net.FlagLoopback != 0 {
			continue
		}
		lower := strings.ToLower(ifc.Name)
		isVirt := false
		for _, kw := range []string{"tun", "tap", "clash", "mihomo", "wintun", "meta", "vmware", "virtualbox", "vethernet", "docker", "wsl", "tailscale", "zerotier"} {
			if strings.Contains(lower, kw) {
				isVirt = true
				break
			}
		}
		if isVirt {
			continue
		}
		addrs, err := ifc.Addrs()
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
			ip4 := ip.To4()
			if ip4 == nil || ip4.IsLoopback() || ip4.IsLinkLocalUnicast() {
				continue
			}
			s := ip4.String()
			if ip4[0] == 192 && ip4[1] == 168 && best192 == "" {
				best192 = s
			} else if ip4[0] == 10 && best10 == "" {
				best10 = s
			} else if ip4[0] == 172 && ip4[1] >= 16 && ip4[1] <= 31 && best172 == "" {
				best172 = s
			}
		}
	}
	for _, c := range []string{best192, best10, best172} {
		if c != "" {
			return c
		}
	}
	return ""
}

func buildCommonConfig(opts Options) (*v1.ClientCommonConfig, error) {
	host, port, err := parseHostPort(opts.FRPSAddr)
	if err != nil {
		return nil, err
	}
	// Direct FRP mode uses FRPSToken without a HotGo ticket; HotGo mode supplies Ticket.
	// 直连 FRP 模式仅需 FRPSToken（无需 HotGo 票据）；HotGo 云控模式携带动态 Ticket。
	if opts.UserID == "" || opts.RelaySecret == "" || (opts.Ticket == "" && opts.FRPSToken == "") {
		return nil, errors.New("缺少 FRP 认证参数（需提供 FRPSToken 或 HotGo 票据）与账号密钥")
	}
	loginFailExit := false
	cfg := &v1.ClientCommonConfig{
		User:          opts.UserID,
		ServerAddr:    host,
		ServerPort:    port,
		LoginFailExit: &loginFailExit,
	}
	if opts.Ticket != "" {
		cfg.Metadatas = map[string]string{
			"token": opts.Ticket,
		}
	}
	if opts.FRPSToken != "" {
		cfg.Auth.Method = v1.AuthMethodToken
		cfg.Auth.Token = opts.FRPSToken
	}
	// Bind to real physical NIC IPv4 to bypass Clash/Mihomo TUN virtual interfaces automatically.
	// 自动绑定真实物理网卡 IPv4，彻底绕过 Clash/Mihomo TUN 虚拟代理网卡。
	if physIP := detectDirectPhysicalIPv4(); physIP != "" {
		cfg.Transport.ConnectServerLocalIP = physIP
	}
	cfg.Transport.DialServerTimeout = 5
	// 打洞 STUN 指向我们自己的服务器（49.235.187.13 上 coturn 3478），
	// 替换 frp 默认的国外 stun.easyvoip.com（经常超时导致打洞失败）。
	// 打洞 STUN 自动选优：并发探测多个"已验证支持 OTHER-ADDRESS"的公共 STUN，
	// 选延迟最低的一个（结果缓存 10 分钟），避免单个 STUN 被墙/抖动时打洞失败。
	cfg.NatHoleSTUNServer = PickBestSTUN()
	// 服务端 frps 显式配置了 transport.heartbeatTimeout=90（tcpMux 模式默认是 -1）。
	// frp 客户端在 tcpMux=true 时默认不发应用层心跳，会被服务端每 90 秒判定超时并关闭控制连接。
	// 按服务端 toml 要求显式开启客户端心跳：30 秒一次、90 秒超时（必须先于 Complete() 设置）。
	cfg.Transport.HeartbeatInterval = 30
	cfg.Transport.HeartbeatTimeout = 90
	cfg.Complete()
	// Explicitly clear ProxyURL after Complete() so HTTP_PROXY / ALL_PROXY env vars never hijack frpc.
	// 在 Complete() 之后强制清空 ProxyURL，防止系统环境变量 HTTP_PROXY / ALL_PROXY 劫持 FRP 连接。
	cfg.Transport.ProxyURL = ""
	return cfg, nil
}

// StartHost exposes local device endpoints to frps as dual XTCP (P2P) + STCP (fallback) proxies.
// StartHost 将本地设备端点同时注册为 XTCP（P2P 打洞优先）与 STCP（加密中继兜底）双代理。
func (m *Manager) StartHost(opts Options, targets []Target) (Status, error) {
	if len(targets) == 0 {
		return m.Status(), errors.New("当前没有可暴露的在线设备")
	}
	common, err := buildCommonConfig(opts)
	if err != nil {
		return m.Status(), err
	}

	var proxies []v1.ProxyConfigurer
	tunnels := make([]TunnelInfo, 0, len(targets))
	for _, t := range targets {
		if t.LocalPort <= 0 {
			continue
		}
		localIP := t.LocalIP
		if localIP == "" {
			localIP = "127.0.0.1"
		}
		key := sanitizeKey(t.DeviceID)
		sk := deriveSecretKey(opts.RelaySecret, t.DeviceID)

		stcp := &v1.STCPProxyConfig{
			ProxyBaseConfig: v1.ProxyBaseConfig{
				Name: key + "-stcp",
				Type: string(v1.ProxyTypeSTCP),
				ProxyBackend: v1.ProxyBackend{
					LocalIP:   localIP,
					LocalPort: t.LocalPort,
				},
			},
			Secretkey:  sk,
			AllowUsers: []string{opts.UserID},
		}
		stcp.Complete(common.User)

		xtcp := &v1.XTCPProxyConfig{
			ProxyBaseConfig: v1.ProxyBaseConfig{
				Name: key + "-xtcp",
				Type: string(v1.ProxyTypeXTCP),
				ProxyBackend: v1.ProxyBackend{
					LocalIP:   localIP,
					LocalPort: t.LocalPort,
				},
			},
			Secretkey:  sk,
			AllowUsers: []string{opts.UserID},
		}
		xtcp.Complete(common.User)

		proxies = append(proxies, stcp, xtcp)
		tunnels = append(tunnels, TunnelInfo{
			DeviceID:  t.DeviceID,
			Name:      t.Name,
			Platform:  t.Platform,
			ProxyName: xtcp.Name,
			Mode:      "xtcp+stcp",
			LocalAddr: fmt.Sprintf("%s:%d", localIP, t.LocalPort),
		})
	}
	if len(proxies) == 0 {
		return m.Status(), errors.New("没有找到可用的设备本地端口")
	}

	return m.startService("host", opts, common, proxies, nil, tunnels)
}

func allocLoopbackPort() (int, error) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return 0, err
	}
	port := ln.Addr().(*net.TCPAddr).Port
	_ = ln.Close()
	return port, nil
}

// RemoteDevice represents a remote device reported by a Host node to agov-server.
type RemoteDevice struct {
	DeviceID string `json:"deviceId"`
	Name     string `json:"name"`
	Platform string `json:"platform"`
	Node     string `json:"node"`
}

// StartViewer connects to frps and maps each remote device onto a local 127.0.0.1:<port>
// using XTCP P2P first with automatic fallback to STCP relay.
func (m *Manager) StartViewer(opts Options, remotes []RemoteDevice) (Status, error) {
	return m.StartViewerWithPolicy(opts, remotes, false)
}

// StartViewerWithPolicy maps each remote device onto 127.0.0.1:<port>.
// When forceSTCP is true ("cloud" relay mode), traffic always goes through STCP relay;
// otherwise ("frp" mode), XTCP P2P is tried first with automatic 1.5s fallback to STCP.
// StartViewerWithPolicy 将每台远程设备映射到本地 127.0.0.1:<port>：
// forceSTCP=true（云转发模式）强制走 STCP 中继；false（FRP 模式）优先 XTCP 打洞，1.5s 不通自动回落 STCP。
func (m *Manager) StartViewerWithPolicy(opts Options, remotes []RemoteDevice, forceSTCP bool) (Status, error) {
	if len(remotes) == 0 {
		return m.Status(), errors.New("云端暂无在线的远程托管设备")
	}
	common, err := buildCommonConfig(opts)
	if err != nil {
		return m.Status(), err
	}

	var visitors []v1.VisitorConfigurer
	tunnels := make([]TunnelInfo, 0, len(remotes))
	for _, r := range remotes {
		if r.DeviceID == "" {
			continue
		}
		localPort, err := allocLoopbackPort()
		if err != nil {
			return m.Status(), err
		}
		key := sanitizeKey(r.DeviceID)
		sk := deriveSecretKey(opts.RelaySecret, r.DeviceID)

		if forceSTCP {
			stcpVisitor := &v1.STCPVisitorConfig{
				VisitorBaseConfig: v1.VisitorBaseConfig{
					Name:       key + "-stcp-v",
					Type:       string(v1.VisitorTypeSTCP),
					SecretKey:  sk,
					ServerUser: opts.UserID,
					ServerName: key + "-stcp",
					BindAddr:   "127.0.0.1",
					BindPort:   localPort,
				},
			}
			stcpVisitor.Complete(common)
			visitors = append(visitors, stcpVisitor)
			tunnels = append(tunnels, TunnelInfo{
				DeviceID:  r.DeviceID,
				Name:      r.Name,
				Platform:  r.Platform,
				Node:      r.Node,
				ProxyName: stcpVisitor.ServerName,
				Mode:      "stcp",
				LocalAddr: fmt.Sprintf("127.0.0.1:%d", localPort),
			})
			continue
		}

		stcpVisitor := &v1.STCPVisitorConfig{
			VisitorBaseConfig: v1.VisitorBaseConfig{
				Name:       key + "-stcp-v",
				Type:       string(v1.VisitorTypeSTCP),
				SecretKey:  sk,
				ServerUser: opts.UserID,
				ServerName: key + "-stcp",
				BindAddr:   "127.0.0.1",
				BindPort:   -1, // internal fallback target for xtcp visitor
			},
		}
		stcpVisitor.Complete(common)

		xtcpVisitor := &v1.XTCPVisitorConfig{
			VisitorBaseConfig: v1.VisitorBaseConfig{
				Name:       key + "-xtcp-v",
				Type:       string(v1.VisitorTypeXTCP),
				SecretKey:  sk,
				ServerUser: opts.UserID,
				ServerName: key + "-xtcp",
				BindAddr:   "127.0.0.1",
				BindPort:   localPort,
			},
			Protocol:          "quic",
			KeepTunnelOpen:    true,
			FallbackTo:        stcpVisitor.Name,
			FallbackTimeoutMs: 1500,
		}
		xtcpVisitor.Complete(common)

		visitors = append(visitors, stcpVisitor, xtcpVisitor)
		tunnels = append(tunnels, TunnelInfo{
			DeviceID:  r.DeviceID,
			Name:      r.Name,
			Platform:  r.Platform,
			Node:      r.Node,
			ProxyName: xtcpVisitor.ServerName,
			Mode:      "xtcp+stcp",
			LocalAddr: fmt.Sprintf("127.0.0.1:%d", localPort),
		})
	}
	if len(visitors) == 0 {
		return m.Status(), errors.New("没有可映射的远程设备")
	}

	modeName := "viewer"
	if forceSTCP {
		modeName = "cloud"
	}
	return m.startService(modeName, opts, common, nil, visitors, tunnels)
}

func (m *Manager) startService(
	mode string,
	opts Options,
	common *v1.ClientCommonConfig,
	proxies []v1.ProxyConfigurer,
	visitors []v1.VisitorConfigurer,
	tunnels []TunnelInfo,
) (Status, error) {
	m.Stop()

	svc, err := frpclient.NewService(frpclient.ServiceOptions{
		Common:      common,
		ProxyCfgs:   proxies,
		VisitorCfgs: visitors,
	})
	if err != nil {
		return m.Status(), fmt.Errorf("初始化内嵌 frpc 失败: %w", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	st := Status{
		Running:   true,
		Mode:      mode,
		FRPSAddr:  opts.FRPSAddr,
		UserID:    opts.UserID,
		StartedAt: time.Now().UTC().Format(time.RFC3339),
		Tunnels:   tunnels,
	}

	m.mu.Lock()
	m.svc = svc
	m.cancel = cancel
	m.status = st
	m.mu.Unlock()

	go func() {
		err := svc.Run(ctx)
		m.mu.Lock()
		if m.svc == svc {
			m.svc = nil
			m.cancel = nil
			m.status.Running = false
			m.status.Mode = "off"
			if err != nil && !errors.Is(err, context.Canceled) {
				m.status.LastError = err.Error()
				log.Printf("[frp] 内嵌 frpc 退出: %v", err)
			}
		}
		m.mu.Unlock()
	}()

	return st, nil
}
