// Package frp provides an on-demand lazy-loading LRU pool for remote FRP visitor tunnels.
// 本文件实现异地千台设备的 FRP Visitor 按需懒加载与 LRU 自动回收池：待机 0 隧道、可视区/控屏/脚本按需拉起、空闲自动释放。
package frp

import (
	"container/list"
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"sync"
	"time"

	frpclient "github.com/fatedier/frp/client"
	v1 "github.com/fatedier/frp/pkg/config/v1"
)

// TunnelHandle is the minimal duck-typed handle returned by a TunnelOpener for one active remote tunnel.
// TunnelHandle 是单条活跃远端隧道的最小鸭子类型句柄。
type TunnelHandle interface {
	LocalAddr() string
	Mode() string
	Close()
}

// TunnelPolicy controls how visitor tunnels traverse NAT and whether server relay is permitted.
// TunnelPolicy 控制隧道穿透策略及是否允许走服务器中转流量：
//   - PolicyXTCPOnly: strict P2P hole-punching only (0 server video traffic; never silently falls back to STCP).
//   - PolicyXTCPFallbackSTCP: XTCP P2P first, fallback to STCP after 1.5s.
//   - PolicySTCPOnly: force STCP server relay.
type TunnelPolicy string

const (
	PolicyXTCPOnly         TunnelPolicy = "xtcp_only"
	PolicyXTCPFallbackSTCP TunnelPolicy = "xtcp_stcp"
	PolicySTCPOnly         TunnelPolicy = "stcp_only"
)

// TunnelOpener is the duck-typed factory that opens a single on-demand visitor tunnel for a remote device.
// TunnelOpener 是按需建立单设备远端隧道的鸭子类型工厂接口，便于测试与替换传输层。
type TunnelOpener interface {
	OpenTunnel(ctx context.Context, opts Options, dev RemoteDevice, policy TunnelPolicy) (TunnelHandle, error)
}

// PoolStats exposes live metrics for the lazy FRP visitor pool.
// PoolStats 向前端与监控接口暴露 FRP 懒加载隧道池的实时状态。
type PoolStats struct {
	Enabled    bool         `json:"enabled"`
	Policy     TunnelPolicy `json:"policy"`
	ForceSTCP  bool         `json:"forceStcp"`
	Registered int          `json:"registered"`
	Active     int          `json:"active"`
	// Pinned 当前被"使用中"锁定的隧道数量（控屏期间不参与回收）。
	Pinned     int          `json:"pinned"`
	MaxActive  int          `json:"maxActive"`
	IdleTTLSec int          `json:"idleTtlSec"`
	Tunnels    []TunnelInfo `json:"tunnels"`
}

type poolEntry struct {
	dev      RemoteDevice
	handle   TunnelHandle
	lastUsed time.Time
}

type inflightCall struct {
	done chan struct{}
	addr string
	err  error
}

// VisitorPool manages thousands of standby remote devices with 0 idle tunnels,
// lazily opening XTCP/STCP visitors only when a device is viewed or controlled,
// and evicting least-recently-used / idle tunnels automatically.
// VisitorPool 管理数千台待机异地设备（待机 0 隧道），仅在设备进入屏幕墙/单控/脚本时按需建立隧道，并按 LRU + 空闲超时自动回收。
type VisitorPool struct {
	mu         sync.Mutex
	opener     TunnelOpener
	maxActive  int
	idleTTL    time.Duration
	nowFn      func() time.Time
	onEvict    func(deviceID string)
	opts       Options
	policy     TunnelPolicy
	enabled    bool
	registered map[string]RemoteDevice
	active     map[string]*list.Element
	order      *list.List // front = most recently used / 队头为最近使用
	inflight   map[string]*inflightCall
	// pinned 记录"正在被大屏/小屏操控"的设备：pin 期间不参与 LRU 淘汰与空闲回收，
	// 避免用户正在操作时隧道被回收导致"画面还在但触控失效"（切换空窗）。
	pinned map[string]struct{}
	// reuseLogAt 仅用于日志限频：记录每台设备上次打印"复用隧道"的时间。
	reuseLogAt map[string]time.Time
	stopCh     chan struct{}
	stopOnce   sync.Once
}

// NewVisitorPool creates a lazy FRP visitor pool with default cap 64 and idle TTL 60s.
// NewVisitorPool 创建 FRP 懒加载隧道池（默认上限 64 条活跃隧道，空闲 60 秒自动回收）。
func NewVisitorPool(maxActive int, idleTTL time.Duration, opener TunnelOpener) *VisitorPool {
	if maxActive <= 0 {
		maxActive = 64
	}
	if idleTTL <= 0 {
		idleTTL = 60 * time.Second
	}
	if opener == nil {
		opener = frpSingleTunnelOpener{}
	}
	p := &VisitorPool{
		opener:     opener,
		maxActive:  maxActive,
		idleTTL:    idleTTL,
		nowFn:      time.Now,
		registered: make(map[string]RemoteDevice),
		active:     make(map[string]*list.Element),
		order:      list.New(),
		inflight:   make(map[string]*inflightCall),
		pinned:     make(map[string]struct{}),
		reuseLogAt: make(map[string]time.Time),
		stopCh:     make(chan struct{}),
	}
	go p.reapLoop()
	return p
}

// Pin 标记/取消标记设备的"使用中"状态：pin 期间隧道不会被 LRU 淘汰或空闲回收。
// 前端打开大屏操控/开启小屏触控时 pin=true，关闭窗口时 pin=false。
func (p *VisitorPool) Pin(deviceID string, pinned bool) {
	p.mu.Lock()
	if pinned {
		p.pinned[deviceID] = struct{}{}
	} else {
		delete(p.pinned, deviceID)
	}
	p.mu.Unlock()
}

// IsPinned 返回设备当前是否处于 pin（使用中）状态。
func (p *VisitorPool) IsPinned(deviceID string) bool {
	p.mu.Lock()
	_, ok := p.pinned[deviceID]
	p.mu.Unlock()
	return ok
}

// Mode 返回设备当前活跃隧道的穿透模式（xtcp / stcp / xtcp+stcp）；
// 未建立隧道时返回空字符串，供前端展示"直连/中继"状态。
func (p *VisitorPool) Mode(deviceID string) string {
	p.mu.Lock()
	defer p.mu.Unlock()
	if el, ok := p.active[deviceID]; ok {
		entry := el.Value.(*poolEntry)
		return entry.handle.Mode()
	}
	return ""
}

// SetEvictCallback registers an optional callback invoked when an idle/LRU tunnel is evicted.
// SetEvictCallback 注册隧道被 LRU 或空闲回收时的可选回调。
func (p *VisitorPool) SetEvictCallback(fn func(deviceID string)) {
	p.mu.Lock()
	p.onEvict = fn
	p.mu.Unlock()
}

// Configure registers standby remote devices without opening any FRP tunnels (0 idle tunnels).
// When forceSTCP is false, defaults to strict PolicyXTCPOnly (0 server video traffic).
// Configure 登记待机异地设备（待机 0 隧道）；forceSTCP=false 时默认采用纯 XTCP 策略，绝不偷跑服务器流量。
func (p *VisitorPool) Configure(opts Options, forceSTCP bool, remotes []RemoteDevice) {
	pol := PolicyXTCPOnly
	if forceSTCP {
		pol = PolicySTCPOnly
	}
	p.ConfigureWithPolicy(opts, pol, remotes)
}

// ConfigureWithPolicy registers standby remote devices under an explicit TunnelPolicy.
// ConfigureWithPolicy 按指定穿透策略（xtcp_only / xtcp_stcp / stcp_only）登记待机异地设备。
func (p *VisitorPool) ConfigureWithPolicy(opts Options, policy TunnelPolicy, remotes []RemoteDevice) {
	if policy == "" {
		policy = PolicyXTCPOnly
	}
	p.mu.Lock()
	optsChanged := p.opts != opts || p.policy != policy
	p.opts = opts
	p.policy = policy
	p.enabled = true
	nextReg := make(map[string]RemoteDevice, len(remotes))
	for _, r := range remotes {
		if r.DeviceID != "" {
			nextReg[r.DeviceID] = r
		}
	}
	p.registered = nextReg

	var toClose []TunnelHandle
	var evictedIDs []string
	for id, el := range p.active {
		if optsChanged {
			toClose = append(toClose, el.Value.(*poolEntry).handle)
			evictedIDs = append(evictedIDs, id)
			p.order.Remove(el)
			delete(p.active, id)
			continue
		}
		if _, stillPresent := nextReg[id]; !stillPresent {
			toClose = append(toClose, el.Value.(*poolEntry).handle)
			evictedIDs = append(evictedIDs, id)
			p.order.Remove(el)
			delete(p.active, id)
		}
	}
	cb := p.onEvict
	p.mu.Unlock()

	for _, h := range toClose {
		h.Close()
	}
	if cb != nil {
		for _, id := range evictedIDs {
			cb(id)
		}
	}
}

// Disable closes all active tunnels and clears the standby registry.
// Disable 关闭全部活跃隧道并清空待机设备表。
func (p *VisitorPool) Disable() {
	p.mu.Lock()
	p.enabled = false
	p.registered = make(map[string]RemoteDevice)
	var toClose []TunnelHandle
	for id, el := range p.active {
		toClose = append(toClose, el.Value.(*poolEntry).handle)
		p.order.Remove(el)
		delete(p.active, id)
	}
	p.mu.Unlock()

	for _, h := range toClose {
		h.Close()
	}
}

// Close stops the background reaper and closes all active tunnels.
// Close 停止后台回收协程并释放全部活跃隧道。
func (p *VisitorPool) Close() {
	p.stopOnce.Do(func() { close(p.stopCh) })
	p.Disable()
}

// HasRegistered reports whether deviceID is managed by the lazy FRP pool.
// HasRegistered 判断指定设备是否归属于懒加载 FRP 隧道池管理。
func (p *VisitorPool) HasRegistered(deviceID string) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	if !p.enabled {
		return false
	}
	_, ok := p.registered[deviceID]
	return ok
}

// Acquire returns the local loopback endpoint for deviceID, lazily opening a tunnel if needed.
// Concurrent calls for the same deviceID coalesce into a single tunnel creation.
// Acquire 按需返回设备的本地隧道地址；若尚未建链则懒加载拉起（同一设备并发请求自动合并防惊群），超上限时自动按 LRU 淘汰最久未用隧道。
func (p *VisitorPool) Acquire(ctx context.Context, deviceID string) (string, error) {
	p.mu.Lock()
	if !p.enabled {
		p.mu.Unlock()
		return "", errors.New("frp visitor pool not enabled")
	}
	if el, ok := p.active[deviceID]; ok {
		entry := el.Value.(*poolEntry)
		addr := entry.handle.LocalAddr()
		// 观测日志（每设备 30 秒限频）：记录"复用已有隧道"的动作，
		// 用于排查"隧道已失效但池子一直返回旧端口"的问题。
		now := p.nowFn()
		if now.Sub(p.reuseLogAt[deviceID]) > 30*time.Second {
			p.reuseLogAt[deviceID] = now
			log.Printf("[frp-pool] reuse %s addr=%s idle=%ds", deviceID, addr, int(now.Sub(entry.lastUsed).Seconds()))
		}
		entry.lastUsed = now
		p.order.MoveToFront(el)
		p.mu.Unlock()
		return addr, nil
	}
	dev, ok := p.registered[deviceID]
	if !ok {
		p.mu.Unlock()
		return "", fmt.Errorf("device %s not registered in frp pool", deviceID)
	}
	if call, waiting := p.inflight[deviceID]; waiting {
		p.mu.Unlock()
		select {
		case <-call.done:
			return call.addr, call.err
		case <-ctx.Done():
			return "", ctx.Err()
		}
	}

	call := &inflightCall{done: make(chan struct{})}
	p.inflight[deviceID] = call
	opts := p.opts
	policy := p.policy
	p.mu.Unlock()

	handle, err := p.opener.OpenTunnel(ctx, opts, dev, policy)

	var evictedHandle TunnelHandle
	var evictedID string

	p.mu.Lock()
	delete(p.inflight, deviceID)
	if err != nil {
		call.err = err
		close(call.done)
		p.mu.Unlock()
		return "", err
	}

	// If pool was disabled while opening, close handle immediately.
	// 若建链期间隧道池已被关闭，则立即释放句柄。
	if !p.enabled {
		call.err = errors.New("frp visitor pool disabled")
		close(call.done)
		p.mu.Unlock()
		handle.Close()
		return "", call.err
	}

	entry := &poolEntry{
		dev:      dev,
		handle:   handle,
		lastUsed: p.nowFn(),
	}
	el := p.order.PushFront(entry)
	p.active[deviceID] = el

	// Evict least-recently-used tunnel if over maxActive cap.
	// 超出最大活跃隧道数上限时，从队尾向后找第一条"未被 pin"的隧道淘汰。
	// 被 pin 的隧道正在被大屏/小屏操控，淘汰会导致画面还在但触控失效。
	if p.order.Len() > p.maxActive {
		for tail := p.order.Back(); tail != nil; tail = tail.Prev() {
			if tail == el {
				continue
			}
			te := tail.Value.(*poolEntry)
			if _, isPinned := p.pinned[te.dev.DeviceID]; isPinned {
				continue
			}
			evictedHandle = te.handle
			evictedID = te.dev.DeviceID
			p.order.Remove(tail)
			delete(p.active, evictedID)
			log.Printf("[frp-pool] evict %s addr=%s reason=lru", evictedID, te.handle.LocalAddr())
			break
		}
	}
	cb := p.onEvict
	call.addr = handle.LocalAddr()
	// 观测日志：记录每条新隧道的创建（端口/模式/策略），便于对照断线时间线。
	log.Printf("[frp-pool] open %s addr=%s mode=%s policy=%s", deviceID, handle.LocalAddr(), handle.Mode(), p.policy)
	close(call.done)
	p.mu.Unlock()

	if evictedHandle != nil {
		evictedHandle.Close()
		if cb != nil {
			cb(evictedID)
		}
	}
	return call.addr, nil
}

// Touch refreshes the lastUsed timestamp of an active tunnel without opening a new one.
// Touch 刷新活跃隧道的最近使用时间，防止正在使用的隧道被空闲回收。
func (p *VisitorPool) Touch(deviceID string) {
	p.mu.Lock()
	if el, ok := p.active[deviceID]; ok {
		el.Value.(*poolEntry).lastUsed = p.nowFn()
		p.order.MoveToFront(el)
	}
	p.mu.Unlock()
}

// ReapIdle closes all tunnels idle longer than idleTTL.
// ReapIdle 清理空闲时长超过 idleTTL 的隧道，释放本地端口与 frps 连接。
func (p *VisitorPool) ReapIdle() int {
	p.mu.Lock()
	now := p.nowFn()
	cutoff := now.Add(-p.idleTTL)
	type evictedTunnel struct {
		id   string
		addr string
		idle int
	}
	var toClose []TunnelHandle
	var evictedList []evictedTunnel
	for el := p.order.Back(); el != nil; {
		prev := el.Prev()
		entry := el.Value.(*poolEntry)
		// 被 pin 的隧道跳过空闲回收：这正是"控屏中隧道不能被回收"的保护点。
		_, isPinned := p.pinned[entry.dev.DeviceID]
		if !isPinned && entry.lastUsed.Before(cutoff) {
			toClose = append(toClose, entry.handle)
			evictedList = append(evictedList, evictedTunnel{
				id:   entry.dev.DeviceID,
				addr: entry.handle.LocalAddr(),
				idle: int(now.Sub(entry.lastUsed).Seconds()),
			})
			p.order.Remove(el)
			delete(p.active, entry.dev.DeviceID)
		}
		el = prev
	}
	cb := p.onEvict
	p.mu.Unlock()

	for _, h := range toClose {
		h.Close()
	}
	for _, e := range evictedList {
		// 观测日志：记录空闲回收原因/时长（此前完全静默，无法解释"切走后端口消失、回来重建"）。
		log.Printf("[frp-pool] reap %s addr=%s idle=%ds reason=idle", e.id, e.addr, e.idle)
	}
	if cb != nil {
		for _, e := range evictedList {
			cb(e.id)
		}
	}
	return len(toClose)
}

func (p *VisitorPool) reapLoop() {
	tk := time.NewTicker(15 * time.Second)
	defer tk.Stop()
	for {
		select {
		case <-p.stopCh:
			return
		case <-tk.C:
			p.ReapIdle()
		}
	}
}

// Stats returns a snapshot of standby count, active tunnels and cap.
// Stats 返回待机设备数、活跃隧道数与池上限快照。
func (p *VisitorPool) Stats() PoolStats {
	p.mu.Lock()
	defer p.mu.Unlock()
	tunnels := make([]TunnelInfo, 0, len(p.active))
	for el := p.order.Front(); el != nil; el = el.Next() {
		e := el.Value.(*poolEntry)
		tunnels = append(tunnels, TunnelInfo{
			DeviceID:  e.dev.DeviceID,
			Name:      e.dev.Name,
			Platform:  e.dev.Platform,
			Node:      e.dev.Node,
			ProxyName: sanitizeKey(e.dev.DeviceID),
			Mode:      e.handle.Mode(),
			LocalAddr: e.handle.LocalAddr(),
		})
	}
	return PoolStats{
		Enabled:    p.enabled,
		Policy:     p.policy,
		ForceSTCP:  p.policy == PolicySTCPOnly,
		Registered: len(p.registered),
		Active:     len(p.active),
		Pinned:     len(p.pinned),
		MaxActive:  p.maxActive,
		IdleTTLSec: int(p.idleTTL.Seconds()),
		Tunnels:    tunnels,
	}
}

// ---------------------------------------------------------------------------
// Default real FRP single-device tunnel opener / 默认真实单设备 FRP 隧道打开器
// ---------------------------------------------------------------------------

type frpSingleTunnelOpener struct{}

type frpSingleHandle struct {
	addr   string
	mode   string
	svc    *frpclient.Service
	cancel context.CancelFunc
	once   sync.Once
}

func (h *frpSingleHandle) LocalAddr() string { return h.addr }
func (h *frpSingleHandle) Mode() string      { return h.mode }
func (h *frpSingleHandle) Close() {
	h.once.Do(func() {
		if h.cancel != nil {
			h.cancel()
		}
		if h.svc != nil {
			h.svc.GracefulClose(300 * time.Millisecond)
		}
	})
}

func (frpSingleTunnelOpener) OpenTunnel(_ context.Context, opts Options, r RemoteDevice, policy TunnelPolicy) (TunnelHandle, error) {
	common, err := buildCommonConfig(opts)
	if err != nil {
		return nil, err
	}
	localPort, err := allocLoopbackPort()
	if err != nil {
		return nil, err
	}
	key := sanitizeKey(r.DeviceID)
	sk := deriveSecretKey(opts.RelaySecret, r.DeviceID)

	var visitors []v1.VisitorConfigurer
	var mode string
	switch policy {
	case PolicySTCPOnly:
		mode = "stcp"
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
	case PolicyXTCPFallbackSTCP:
		mode = "xtcp+stcp"
		stcpVisitor := &v1.STCPVisitorConfig{
			VisitorBaseConfig: v1.VisitorBaseConfig{
				Name:       key + "-stcp-v",
				Type:       string(v1.VisitorTypeSTCP),
				SecretKey:  sk,
				ServerUser: opts.UserID,
				ServerName: key + "-stcp",
				BindAddr:   "127.0.0.1",
				BindPort:   -1,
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
	default:
		// Strict PolicyXTCPOnly: pure P2P hole-punching, never silently falls back to STCP relay.
		// 纯 XTCP 穿透模式：不配置 STCP 回落，保证绝不偷跑服务器中转流量。
		mode = "xtcp_only"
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
			Protocol:       "quic",
			KeepTunnelOpen: true,
		}
		xtcpVisitor.Complete(common)
		visitors = append(visitors, xtcpVisitor)
	}

	svc, err := frpclient.NewService(frpclient.ServiceOptions{
		Common:      common,
		VisitorCfgs: visitors,
	})
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithCancel(context.Background())
	go func() { _ = svc.Run(ctx) }()

	localAddr := fmt.Sprintf("127.0.0.1:%d", localPort)
	// Wait briefly for the local visitor TCP listener to bind so the first stream request never races with startup.
	// 短暂等待本地 Visitor 端口监听就绪，避免首个拉流请求抢跑报 connection refused。
	deadline := time.Now().Add(2500 * time.Millisecond)
	for time.Now().Before(deadline) {
		if c, derr := net.DialTimeout("tcp", localAddr, 120*time.Millisecond); derr == nil {
			_ = c.Close()
			break
		}
		time.Sleep(100 * time.Millisecond)
	}

	return &frpSingleHandle{
		addr:   localAddr,
		mode:   mode,
		svc:    svc,
		cancel: cancel,
	}, nil
}
