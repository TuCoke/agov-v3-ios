// Package transport implements automatic public IPv6 P2P prioritization (Happy Eyeballs style):
// when both the desktop host and remote phone hold global unicast IPv6 addresses,
// it probes direct IPv6 reachability in <=600ms (bypassing HTTP proxies) to skip XTCP hole-punch delay.
// 本文件实现双端公网 IPv6 直连 P2P 自动优先（Happy Eyeballs 思路）：
// 当电脑与异地手机均具备公网 IPv6 时，优先 600ms 快速直连探测（自动绕过代理），直连成功即跳过 XTCP 打洞延迟且不占 FRP 隧道槽位。
package transport

import (
	"context"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

type ipv6Entry struct {
	addr      string
	port      int
	lastProbe time.Time
	reachable bool
}

// IPv6Router caches remote device public IPv6 endpoints and probes direct P2P reachability.
// IPv6Router 管理异地设备的公网 IPv6 候选地址与可达性探测缓存。
type IPv6Router struct {
	mu          sync.Mutex
	entries     map[string]*ipv6Entry
	client      *http.Client
	cacheTTL    time.Duration
	probeFunc   func(ctx context.Context, baseURL string) bool // overridable for unit tests
	hostHasIPv6 func() bool                                    // overridable for unit tests
}

// NewIPv6Router creates an IPv6Router with a direct (proxy-free) 600ms probe client.
// NewIPv6Router 创建禁用系统代理的 600ms 快速直连 IPv6 路由器。
func NewIPv6Router() *IPv6Router {
	tr := &http.Transport{
		Proxy: nil, // Bypass Clash / HTTP_PROXY so IPv6 P2P goes directly over the physical NIC / 绕过代理直连物理网卡
		DialContext: (&net.Dialer{
			Timeout:   600 * time.Millisecond,
			KeepAlive: 15 * time.Second,
		}).DialContext,
	}
	r := &IPv6Router{
		entries:  make(map[string]*ipv6Entry),
		client:   &http.Client{Transport: tr, Timeout: 650 * time.Millisecond},
		cacheTTL: 60 * time.Second,
	}
	r.probeFunc = r.defaultProbe
	r.hostHasIPv6 = HostHasGlobalIPv6
	return r
}

// HostHasGlobalIPv6 reports whether the local machine has at least one usable global unicast IPv6 address.
// HostHasGlobalIPv6 检测本机物理网卡是否拥有可用的公网单播 IPv6 地址（自动排除隧道/本地链路/私网地址）。
func HostHasGlobalIPv6() bool {
	ifaces, err := net.Interfaces()
	if err != nil {
		return false
	}
	for _, iface := range ifaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		name := strings.ToLower(iface.Name)
		if strings.Contains(name, "meta") || strings.Contains(name, "clash") ||
			strings.Contains(name, "mihomo") || strings.Contains(name, "utun") ||
			strings.Contains(name, "wintun") || strings.Contains(name, "tailscale") {
			continue
		}
		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}
		for _, a := range addrs {
			ipNet, ok := a.(*net.IPNet)
			if !ok || ipNet.IP == nil {
				continue
			}
			if IsPublicIPv6(ipNet.IP) {
				return true
			}
		}
	}
	return false
}

// IsPublicIPv6 returns true for global unicast IPv6 addresses (excluding IPv4-mapped, link-local, ULA, multicast).
// IsPublicIPv6 判断是否为公网可路由 IPv6 单播地址。
func IsPublicIPv6(ip net.IP) bool {
	if ip == nil || ip.To4() != nil || len(ip) != net.IPv6len {
		return false
	}
	if !ip.IsGlobalUnicast() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsLoopback() {
		return false
	}
	return true
}

// Register stores or updates a remote device's public IPv6 candidate.
// Register 登记或更新异地设备的公网 IPv6 候选地址。
func (r *IPv6Router) Register(deviceID, rawIPv6 string, port int) {
	ipStr := strings.TrimSpace(strings.Trim(rawIPv6, "[]"))
	ip := net.ParseIP(ipStr)
	if !IsPublicIPv6(ip) {
		return
	}
	if port <= 0 {
		port = 18821
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if existing, ok := r.entries[deviceID]; ok && existing.addr == ip.String() && existing.port == port {
		return
	}
	r.entries[deviceID] = &ipv6Entry{addr: ip.String(), port: port}
}

// Clear removes all registered IPv6 candidates.
// Clear 清空已登记的 IPv6 候选地址。
func (r *IPv6Router) Clear() {
	r.mu.Lock()
	r.entries = make(map[string]*ipv6Entry)
	r.mu.Unlock()
}

// TryDirectURL returns ("http://[ipv6]:port", true) if both ends have public IPv6 and direct reachability succeeds.
// TryDirectURL 在双端均具备公网 IPv6 且 600ms 直连探测成功时返回直连 URL（带 60 秒缓存，失败即无缝回落 XTCP）。
func (r *IPv6Router) TryDirectURL(ctx context.Context, deviceID string) (string, bool) {
	if r == nil || !r.hostHasIPv6() {
		return "", false
	}
	r.mu.Lock()
	entry := r.entries[deviceID]
	if entry == nil {
		r.mu.Unlock()
		return "", false
	}
	baseURL := "http://" + net.JoinHostPort(entry.addr, strconv.Itoa(entry.port))
	if !entry.lastProbe.IsZero() && time.Since(entry.lastProbe) < r.cacheTTL {
		ok := entry.reachable
		r.mu.Unlock()
		if ok {
			return baseURL, true
		}
		return "", false
	}
	r.mu.Unlock()

	ok := r.probeFunc(ctx, baseURL)

	r.mu.Lock()
	if cur := r.entries[deviceID]; cur != nil && cur.addr == entry.addr && cur.port == entry.port {
		cur.lastProbe = time.Now()
		cur.reachable = ok
	}
	r.mu.Unlock()
	if ok {
		return baseURL, true
	}
	return "", false
}

// IsActive reports whether deviceID is currently verified reachable over direct public IPv6 P2P.
// IsActive 返回指定设备当前是否处于已验证的公网 IPv6 直连 P2P 状态。
func (r *IPv6Router) IsActive(deviceID string) bool {
	if r == nil {
		return false
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	e := r.entries[deviceID]
	return e != nil && e.reachable && !e.lastProbe.IsZero() && time.Since(e.lastProbe) < r.cacheTTL
}

func (r *IPv6Router) defaultProbe(ctx context.Context, baseURL string) bool {
	pctx, cancel := context.WithTimeout(ctx, 600*time.Millisecond)
	defer cancel()
	req, err := http.NewRequestWithContext(pctx, http.MethodGet, baseURL+"/v1/status", nil)
	if err != nil {
		return false
	}
	resp, err := r.client.Do(req)
	if err != nil {
		return false
	}
	_ = resp.Body.Close()
	return resp.StatusCode >= 200 && resp.StatusCode < 300
}
