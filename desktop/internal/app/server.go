package app

import (
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"log"
	"net"
	"net/http"
	"net/http/pprof"
	"net/url"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	frplog "github.com/fatedier/frp/pkg/util/log"

	"autogov.dev/agov-cloud/desktop/internal/auth"
	"autogov.dev/agov-cloud/desktop/internal/files"
	"autogov.dev/agov-cloud/desktop/internal/media"
	"autogov.dev/agov-cloud/desktop/internal/script"
	"autogov.dev/agov-cloud/desktop/internal/storage"
	"autogov.dev/agov-cloud/desktop/internal/transport"
	"autogov.dev/agov-cloud/desktop/internal/transport/adb"
	"autogov.dev/agov-cloud/desktop/internal/transport/frp"
	"autogov.dev/agov-cloud/desktop/internal/ws"
	"autogov.dev/agov-cloud/shared/protocol"
)

// serverStartedAt 记录进程启动时间，供 /api/debug/stats 计算运行时长。
var serverStartedAt = time.Now()

type Server struct {
	Store     *storage.Store
	Hub       *ws.Hub
	Transport *transport.Manager
	Media     *media.Service
	Streams   *media.StreamHub
	Scripts   *script.Service
	Files     *files.Service
	Cloud     *auth.Client
	FRP       *frp.Manager
	FRPPool   *frp.VisitorPool
	IPv6      *transport.IPv6Router
	staticFS  fs.FS
	// perf 记录慢请求/并发峰值（/api/debug/slow），用于排查卡顿。
	perf perfStats
	// poolLogAt 对 FRP 池"acquired"日志做每设备 5 秒限频，避免高频刷盘。
	poolLogMu sync.Mutex
	poolLogAt map[string]time.Time
}

func NewServer(dataDir string, staticFS fs.FS) (*Server, error) {
	st, err := storage.Open(dataDir + "/agov-cloud.db")
	if err != nil {
		return nil, err
	}
	// FRP 客户端库默认把日志写到 stdout；桌面端无控制台后这些日志会全部丢失，
	// 导致无法判断"隧道为什么断/打洞为什么失败/有没有回落 STCP"。
	// 这里把 frp 库日志重定向到独立文件，便于和主日志对照排查断线。
	frpLogPath := filepath.Join(dataDir, "agov-cloud-frp.log")
	frplog.InitLogger(frpLogPath, "info", 3, true)
	log.Printf("[frp] 客户端日志文件: %s", frpLogPath)
	hub := ws.NewHub()
	mgr := transport.NewManager(st, func(devs []protocol.Device) {
		hub.Broadcast(protocol.EventEnvelope{Type: "devices.updated", Payload: devs})
	})
	// Broadcast compact incremental deltas instead of full multi-thousand device arrays.
	// 启用增量 Delta 推送，替代数千台设备的全量 JSON 广播。
	mgr.SetDeltaCallback(func(delta transport.DeviceDelta) {
		hub.Broadcast(protocol.EventEnvelope{Type: "devices.delta", Payload: delta})
	})
	mediaSvc := media.NewService(mgr)
	streamHub := media.NewStreamHub(mgr, mediaSvc)
	scriptSvc := script.NewService(st, mgr, mediaSvc, dataDir, hub.Broadcast)
	fileSvc := files.NewService(mgr)
	cloudCli := auth.NewClient(dataDir)

	srv := &Server{
		Store:     st,
		Hub:       hub,
		Transport: mgr,
		Media:     mediaSvc,
		Streams:   streamHub,
		Scripts:   scriptSvc,
		Files:     fileSvc,
		Cloud:     cloudCli,
		FRP:       frp.NewManager(),
		FRPPool:   frp.NewVisitorPool(64, 180*time.Second, nil),
		IPv6:      transport.NewIPv6Router(),
		staticFS:  staticFS,
	}
	// Keep lazy-FRP registered devices online even after idle tunnel eviction so UI can re-acquire on demand.
	// 懒加载 FRP 设备在空闲隧道回收后仍保持在线，防止定时探活将其误判为离线死锁。
	mgr.SetStandbyChecker(func(id string) bool {
		return srv.FRPPool != nil && srv.FRPPool.HasRegistered(id)
	})
	// Wire lazy FRP visitor tunnel pool into StreamHub via duck-typed EndpointEnsurer.
	// 通过鸭子类型 EndpointEnsurer 将懒加载 FRP 隧道池挂载到 StreamHub，仅在观看/控屏时按需建链。
	streamHub.SetEndpointEnsurer(srv)
	// 通道健康自愈：当设备端点失效（隧道被回收/端口变化）时，由健康恢复周期回调重新拉隧道。
	// 异步执行，避免在 Manager 健康检查里阻塞。
	mgr.SetEndpointRefresher(func(id string) {
		go func() { _ = srv.EnsureDeviceEndpoint(id) }()
	})
	if cfgs, err := st.GetAllConfigs(); err == nil {
		if raw := cfgs["globalSettings"]; raw != "" {
			srv.applyGlobalQuality(raw)
		}
		if raw := cfgs["frpDirectConfig"]; raw != "" {
			srv.restoreDirectFRP(raw)
		}
	}
	return srv, nil
}

type directFRPDeviceSpec struct {
	DeviceID string `json:"deviceId"`
	Name     string `json:"name"`
	Platform string `json:"platform"`
	IPv6     string `json:"ipv6,omitempty"`
	Port     int    `json:"port,omitempty"`
}

type directFRPConfig struct {
	FRPSAddr    string                `json:"frpsAddr"`
	FRPSToken   string                `json:"frpsToken"`
	RelaySecret string                `json:"relaySecret"`
	UserID      string                `json:"userId"`
	Policy      string                `json:"policy"`
	Devices     []directFRPDeviceSpec `json:"devices"`
}

// restoreDirectFRP restores persisted direct-FRP standby devices automatically on desktop startup.
// restoreDirectFRP 在桌面端重启时自动恢复上次保存的直连 FRP 异地设备列表（待机 0 隧道、免重复配置）。
func (s *Server) restoreDirectFRP(rawJSON string) {
	var cfg directFRPConfig
	if err := json.Unmarshal([]byte(rawJSON), &cfg); err != nil {
		return
	}
	if strings.TrimSpace(cfg.FRPSAddr) == "" || strings.TrimSpace(cfg.FRPSToken) == "" || len(cfg.Devices) == 0 {
		return
	}
	_, attached := s.applyDirectFRPConfig(cfg, false)
	if attached > 0 {
		log.Printf("[frp-direct] restored %d standby remote device(s) from SQLite", attached)
	}
}

func (s *Server) applyDirectFRPConfig(req directFRPConfig, persist bool) (frp.TunnelPolicy, int) {
	req.FRPSAddr = strings.TrimSpace(req.FRPSAddr)
	req.FRPSToken = strings.TrimSpace(req.FRPSToken)
	if req.UserID == "" {
		req.UserID = "direct"
	}
	if req.RelaySecret == "" {
		req.RelaySecret = req.FRPSToken
	}
	pol := frp.TunnelPolicy(strings.TrimSpace(req.Policy))
	if pol == "" {
		pol = frp.PolicyXTCPOnly
	}
	frpRemotes := make([]frp.RemoteDevice, 0, len(req.Devices))
	standby := make([]transport.StandbyRemote, 0, len(req.Devices))
	for _, d := range req.Devices {
		if strings.TrimSpace(d.DeviceID) == "" {
			continue
		}
		if d.IPv6 != "" && s.IPv6 != nil {
			port := d.Port
			if port <= 0 {
				if d.Platform == "ios" {
					port = 8820
				} else {
					port = 18821
				}
			}
			s.IPv6.Register(d.DeviceID, d.IPv6, port)
		}
		plat := d.Platform
		if plat == "" {
			plat = "android"
		}
		frpRemotes = append(frpRemotes, frp.RemoteDevice{
			DeviceID: d.DeviceID, Name: d.Name, Platform: plat, Node: "direct",
		})
		standby = append(standby, transport.StandbyRemote{
			DeviceID: d.DeviceID, Name: d.Name, Platform: plat,
		})
	}
	s.FRP.Stop()
	s.FRPPool.ConfigureWithPolicy(frp.Options{
		FRPSAddr:    req.FRPSAddr,
		FRPSToken:   req.FRPSToken,
		RelaySecret: req.RelaySecret,
		UserID:      req.UserID,
	}, pol, frpRemotes)
	trMode := protocol.TransportFRP
	if pol == frp.PolicySTCPOnly {
		trMode = protocol.TransportCloud
	}
	attached := s.Transport.AttachStandbyRemoteDevices(standby, trMode)
	for _, d := range standby {
		s.Streams.RestartDeviceStreams(d.DeviceID)
	}
	if persist && s.Store != nil {
		if raw, err := json.Marshal(req); err == nil {
			_ = s.Store.SetConfigs(map[string]string{"frpDirectConfig": string(raw)})
		}
	}
	return pol, attached
}

func (s *Server) applyGlobalQuality(rawJSON string) {
	var gs struct {
		WallFps        int `json:"wallFps"`
		WallRes        int `json:"wallRes"`
		WallQuality    int `json:"wallQuality"`
		ControlFps     int `json:"controlFps"`
		ControlRes     int `json:"controlRes"`
		ControlBitrate int `json:"controlBitrate"`
	}
	if err := json.Unmarshal([]byte(rawJSON), &gs); err != nil {
		return
	}
	q := media.DefaultQualityConfig()
	if gs.WallRes > 0 {
		q.WallWidth = gs.WallRes
	}
	if gs.WallQuality > 0 {
		q.WallQuality = gs.WallQuality
	}
	if gs.WallFps > 0 {
		q.WallFPS = gs.WallFps
	}
	if gs.ControlRes > 0 {
		q.ControlMaxSide = gs.ControlRes
	}
	if gs.ControlBitrate > 0 {
		q.ControlBitrate = gs.ControlBitrate
	}
	if gs.ControlFps > 0 {
		q.ControlFPS = gs.ControlFps
	}
	s.Streams.UpdateQualityConfig(q)
}

func (s *Server) StartCloudHeartbeat(ctx context.Context) {
	s.StartFRPAutoDiscovery(ctx)
	s.Streams.StartTrafficLoop(ctx, func(snap media.TrafficSnapshot) {
		s.Hub.Broadcast(protocol.EventEnvelope{Type: "traffic.tick", Payload: snap})
	})
	go func() {
		ticker := time.NewTicker(25 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				var andCnt, iosCnt, vdCnt int
				for _, d := range s.Transport.List() {
					if !d.Online {
						continue
					}
					if d.Platform == protocol.PlatformAndroid {
						andCnt++
					} else {
						iosCnt++
					}
					for _, dp := range d.Displays {
						if dp.Virtual {
							vdCnt++
						}
					}
				}
				_ = s.Cloud.SendHeartbeat(ctx, andCnt, iosCnt, vdCnt)
			}
		}
	}()
}

func (s *Server) Close() error {
	if s.FRPPool != nil {
		s.FRPPool.Close()
	}
	if s.FRP != nil {
		s.FRP.Stop()
	}
	return s.Store.Close()
}

// TouchDeviceEndpoint satisfies media.EndpointToucher so active streams keep their lazy FRP tunnel warm.
// TouchDeviceEndpoint 实现 media.EndpointToucher 鸭子接口，活跃拉流期间刷新隧道热度防止空闲回收。
func (s *Server) TouchDeviceEndpoint(deviceID string) {
	if s.FRPPool != nil {
		s.FRPPool.Touch(deviceID)
	}
}

// logPoolAcquire 对 FRP 隧道"acquired"日志按设备做 5 秒限频。
// 屏幕墙/大屏每帧都会复用隧道，不加限频会把日志文件刷爆并拖慢主流程。
func (s *Server) logPoolAcquire(deviceID, addr string) {
	s.poolLogMu.Lock()
	if s.poolLogAt == nil {
		s.poolLogAt = make(map[string]time.Time)
	}
	now := time.Now()
	if now.Sub(s.poolLogAt[deviceID]) < 5*time.Second {
		s.poolLogMu.Unlock()
		return
	}
	s.poolLogAt[deviceID] = now
	s.poolLogMu.Unlock()
	log.Printf("[frp-pool] acquired %s -> http://%s", deviceID, addr)
}

// it opens (or reuses) its XTCP/STCP visitor tunnel on demand and binds the local loopback URL.
// EnsureDeviceEndpoint 实现 media.EndpointEnsurer 鸭子接口：若设备属于懒加载 FRP 池，则按需拉起/复用隧道并绑定本地代理地址。
func (s *Server) EnsureDeviceEndpoint(deviceID string) error {
	// 1. Prefer direct public IPv6 P2P when both sides have global IPv6 (0 hole-punch delay, 0 FRP slot).
	// 1. 双端均具备公网 IPv6 时优先尝试 600ms 快速直连 P2P，跳过 XTCP 打洞延迟且不占用 FRP 隧道配额。
	if s.IPv6 != nil {
		pctx, pcancel := context.WithTimeout(context.Background(), 700*time.Millisecond)
		ipv6URL, ok := s.IPv6.TryDirectURL(pctx, deviceID)
		pcancel()
		if ok {
			log.Printf("[ipv6-p2p] direct %s -> %s", deviceID, ipv6URL)
			if err := s.Transport.SetDeviceEndpoint(deviceID, ipv6URL); err != nil {
				return err
			}
			s.Transport.SetDeviceTransportMode(deviceID, "ipv6")
			return nil
		}
	}
	if s.FRPPool == nil || !s.FRPPool.HasRegistered(deviceID) {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	addr, err := s.FRPPool.Acquire(ctx, deviceID)
	if err != nil {
		log.Printf("[frp-pool] acquire %s failed: %v", deviceID, err)
		return err
	}
	// 限频日志：媒体/输入会频繁复用同一隧道，每帧打日志会造成大量磁盘写入并淹没错误信息。
	s.logPoolAcquire(deviceID, addr)
	if err := s.Transport.SetDeviceEndpoint(deviceID, "http://"+addr); err != nil {
		return err
	}
	// 上报当前 tunnels 的穿透模式（xtcp / stcp / xtcp+stcp），供前端展示"直连/中继"。
	if s.FRPPool != nil {
		s.Transport.SetDeviceTransportMode(deviceID, s.FRPPool.Mode(deviceID))
	}
	return nil
}

func parseHostPortFromURL(raw string, defaultPort int) (string, int, bool) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", 0, false
	}
	if !strings.Contains(raw, "://") {
		raw = "http://" + raw
	}
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return "", 0, false
	}
	host, portStr, err := net.SplitHostPort(u.Host)
	if err != nil {
		return u.Host, defaultPort, true
	}
	p, err := strconv.Atoi(portStr)
	if err != nil || p <= 0 {
		return host, defaultPort, true
	}
	return host, p, true
}

func (s *Server) collectFRPHostTargets() ([]frp.Target, []auth.RelayDevice) {
	var targets []frp.Target
	var relayDevs []auth.RelayDevice
	for _, d := range s.Transport.List() {
		if !d.Online {
			continue
		}
		name := d.Alias
		if name == "" {
			name = d.Model
		}
		if name == "" {
			name = d.ID
		}
		base, defPort, hasBase := s.Transport.DeviceAgentHostPort(d.ID)
		if !hasBase {
			continue
		}
		host, port, ok := parseHostPortFromURL(base, defPort)
		if !ok {
			continue
		}
		targets = append(targets, frp.Target{
			DeviceID:  d.ID,
			Name:      name,
			Platform:  string(d.Platform),
			LocalIP:   host,
			LocalPort: port,
		})
		relayDevs = append(relayDevs, auth.RelayDevice{
			DeviceID: d.ID,
			Name:     name,
			Platform: string(d.Platform),
		})
	}
	return targets, relayDevs
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()

	// WebSocket event stream, multiplexed wall stream, binary H.264 control stream & AAC audio stream
	mux.Handle("/ws", s.Hub)
	mux.HandleFunc("GET /ws/wall", func(w http.ResponseWriter, r *http.Request) {
		s.Streams.ServeWallMuxWS(w, r)
	})
	mux.HandleFunc("GET /ws/video/{id}", func(w http.ResponseWriter, r *http.Request) {
		displayID, _ := strconv.Atoi(r.URL.Query().Get("displayId"))
		profile := r.URL.Query().Get("profile")
		s.Streams.ServeVideoWS(w, r, r.PathValue("id"), displayID, profile)
	})
	mux.HandleFunc("GET /ws/input/{id}", s.handleInputWS)
	mux.HandleFunc("GET /ws/audio/{id}", func(w http.ResponseWriter, r *http.Request) {
		s.Streams.ServeAudioWS(w, r, r.PathValue("id"))
	})

	// Health & Environment Check
	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 200, map[string]any{
			"status":  "ok",
			"version": "4.0.0-phase1",
			"adbPath": s.Transport.ADB().ADBPath(),
		})
	})

	// 性能诊断接口（仅本机回环可访问）：
	// 卡顿发生时先看 /api/debug/stats（goroutine/内存/隧道数），
	// 再抓 /debug/pprof/goroutine?debug=2 定位阻塞栈。
	debugOnly := func(h http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			host, _, _ := net.SplitHostPort(r.RemoteAddr)
			if host != "127.0.0.1" && host != "::1" && host != "" {
				http.NotFound(w, r)
				return
			}
			h(w, r)
		}
	}
	mux.HandleFunc("GET /debug/pprof/", debugOnly(pprof.Index))
	mux.HandleFunc("GET /debug/pprof/goroutine", debugOnly(pprof.Handler("goroutine").ServeHTTP))
	mux.HandleFunc("GET /debug/pprof/heap", debugOnly(pprof.Handler("heap").ServeHTTP))
	mux.HandleFunc("GET /debug/pprof/allocs", debugOnly(pprof.Handler("allocs").ServeHTTP))
	mux.HandleFunc("GET /debug/pprof/profile", debugOnly(pprof.Profile))
	mux.HandleFunc("GET /api/debug/slow", debugOnly(func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 200, s.perfSnapshot())
	}))
	// 前端卡顿上报：主线程卡顿/长任务由浏览器端检测后 POST 到这里，便于定位"界面卡住"。
	mux.HandleFunc("POST /api/debug/client-stall", debugOnly(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Kind string `json:"kind"`
			Ms   int64  `json:"ms"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		if req.Kind != "" {
			// 事件类（window-hidden/window-visible）ms 为 0，也要记录，用于对齐断线时间线。
			log.Printf("[perf] client event kind=%s ms=%d", req.Kind, req.Ms)
			s.perf.mu.Lock()
			s.perf.slow = append(s.perf.slow, slowEntry{Path: "CLIENT " + req.Kind, Ms: req.Ms, At: time.Now()})
			if len(s.perf.slow) > 50 {
				s.perf.slow = s.perf.slow[len(s.perf.slow)-50:]
			}
			s.perf.mu.Unlock()
		}
		writeJSON(w, 200, map[string]bool{"ok": true})
	}))
	mux.HandleFunc("GET /api/debug/stats", debugOnly(func(w http.ResponseWriter, r *http.Request) {
		var ms runtime.MemStats
		runtime.ReadMemStats(&ms)
		devs := s.Transport.List()
		online, notReady := 0, 0
		for _, d := range devs {
			if d.Online {
				online++
			}
			if d.Online && !d.InputReady && d.Platform == protocol.PlatformAndroid {
				notReady++
			}
		}
		writeJSON(w, 200, map[string]any{
			"uptimeSec":   int64(time.Since(serverStartedAt).Seconds()),
			"goroutines":  runtime.NumGoroutine(),
			"heapAllocMB": float64(ms.HeapAlloc) / (1 << 20),
			"heapInuseMB": float64(ms.HeapInuse) / (1 << 20),
			"sysMB":       float64(ms.Sys) / (1 << 20),
			"gcCount":     ms.NumGC,
			"devices":     len(devs),
			"online":      online,
			"inputNotRdy": notReady,
			"frpPool":     s.FRPPool.Stats(),
		})
	}))

	// Groups
	mux.HandleFunc("GET /api/groups", func(w http.ResponseWriter, r *http.Request) {
		list, err := s.Store.ListGroups()
		if err != nil {
			writeErr(w, 500, err)
			return
		}
		writeJSON(w, 200, list)
	})
	mux.HandleFunc("POST /api/groups", func(w http.ResponseWriter, r *http.Request) {
		var g protocol.DeviceGroup
		if err := json.NewDecoder(r.Body).Decode(&g); err != nil {
			writeErr(w, 400, err)
			return
		}
		if g.ID == "" {
			g.ID = "grp-" + strconv.FormatInt(time.Now().UnixNano(), 36)
		}
		if err := s.Store.UpsertGroup(g); err != nil {
			writeErr(w, 400, err)
			return
		}
		writeJSON(w, 200, g)
	})
	mux.HandleFunc("DELETE /api/groups/{id}", func(w http.ResponseWriter, r *http.Request) {
		if err := s.Store.DeleteGroup(r.PathValue("id")); err != nil {
			writeErr(w, 400, err)
			return
		}
		writeJSON(w, 200, map[string]bool{"ok": true})
	})
	mux.HandleFunc("POST /api/groups/{id}/clear", func(w http.ResponseWriter, r *http.Request) {
		if err := s.Store.ClearGroup(r.PathValue("id")); err != nil {
			writeErr(w, 400, err)
			return
		}
		_ = s.Transport.Refresh(r.Context())
		writeJSON(w, 200, map[string]bool{"ok": true})
	})
	mux.HandleFunc("POST /api/groups/reorder", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			IDs []string `json:"ids"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeErr(w, 400, err)
			return
		}
		if err := s.Store.ReorderGroups(req.IDs); err != nil {
			writeErr(w, 400, err)
			return
		}
		writeJSON(w, 200, map[string]bool{"ok": true})
	})

	// Devices
	mux.HandleFunc("GET /api/devices", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 200, s.Transport.List())
	})
	mux.HandleFunc("POST /api/devices/refresh", func(w http.ResponseWriter, r *http.Request) {
		_ = s.Transport.Refresh(r.Context())
		writeJSON(w, 200, s.Transport.List())
	})
	mux.HandleFunc("POST /api/devices/ios", func(w http.ResponseWriter, r *http.Request) {
		var req protocol.AddIOSDeviceRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeErr(w, 400, err)
			return
		}
		dev, err := s.Transport.AddIOSDevice(r.Context(), req)
		if dev == nil && err != nil {
			writeErr(w, 400, err)
			return
		}
		writeJSON(w, 200, map[string]any{"device": dev, "warning": errString(err)})
	})
	mux.HandleFunc("PATCH /api/devices/{id}", func(w http.ResponseWriter, r *http.Request) {
		var req protocol.UpdateDeviceRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeErr(w, 400, err)
			return
		}
		if err := s.Transport.UpdateDevice(r.PathValue("id"), req); err != nil {
			writeErr(w, 400, err)
			return
		}
		writeJSON(w, 200, map[string]bool{"ok": true})
	})
	mux.HandleFunc("DELETE /api/devices/{id}", func(w http.ResponseWriter, r *http.Request) {
		if err := s.Transport.DeleteDevice(r.PathValue("id")); err != nil {
			writeErr(w, 400, err)
			return
		}
		writeJSON(w, 200, map[string]bool{"ok": true})
	})
	// POST /api/devices/{id}/pin：控屏期间锁定 FRP 隧道，避免被 LRU/空闲回收。
	// 前端打开大屏操控或开启小屏触控时 pin=true，关闭时 pin=false。
	mux.HandleFunc("POST /api/devices/{id}/pin", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Pinned bool `json:"pinned"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeErr(w, 400, err)
			return
		}
		id := r.PathValue("id")
		if s.FRPPool != nil {
			s.FRPPool.Pin(id, req.Pinned)
		}
		writeJSON(w, 200, map[string]any{"ok": true, "pinned": req.Pinned})
	})
	mux.HandleFunc("POST /api/devices/batch-update", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Items []struct {
				ID     string                       `json:"id"`
				Update protocol.UpdateDeviceRequest `json:"update"`
			} `json:"items"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeErr(w, 400, err)
			return
		}
		errs := map[string]string{}
		for _, it := range req.Items {
			if err := s.Transport.UpdateDevice(it.ID, it.Update); err != nil {
				errs[it.ID] = err.Error()
			}
		}
		writeJSON(w, 200, map[string]any{"errors": errs})
	})
	mux.HandleFunc("POST /api/devices/text-distribute", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Items    []protocol.TextDistributeItem `json:"items"`
			Mode     string                        `json:"mode"` // input | file
			SavePath string                        `json:"savePath"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeErr(w, 400, err)
			return
		}
		errs := s.Transport.DistributeText(r.Context(), req.Items, req.Mode, req.SavePath)
		writeJSON(w, 200, map[string]any{"errors": errs})
	})
	mux.HandleFunc("POST /api/devices/scan", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			StartIP string `json:"startIp"`
			EndIP   string `json:"endIp"`
			Port    int    `json:"port"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeErr(w, 400, err)
			return
		}
		list, err := s.Transport.ScanLAN(r.Context(), req.StartIP, req.EndIP, req.Port)
		if err != nil {
			writeErr(w, 400, err)
			return
		}
		writeJSON(w, 200, list)
	})

	// Apps (list / launch / stop / clear / uninstall)
	mux.HandleFunc("GET /api/devices/{id}/apps", func(w http.ResponseWriter, r *http.Request) {
		incSys := r.URL.Query().Get("system") == "1"
		list, err := s.Transport.ListPackages(r.Context(), r.PathValue("id"), incSys)
		if err != nil {
			writeErr(w, 400, err)
			return
		}
		writeJSON(w, 200, list)
	})
	mux.HandleFunc("POST /api/apps/action", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			DeviceIDs   []string `json:"deviceIds"`
			Action      string   `json:"action"` // launch | stop | clear | uninstall
			PackageName string   `json:"packageName"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeErr(w, 400, err)
			return
		}
		results := map[string]string{}
		for _, id := range req.DeviceIDs {
			out, err := s.Transport.AppAction(r.Context(), id, req.Action, req.PackageName)
			if err != nil {
				results[id] = "失败: " + err.Error()
			} else if out == "" {
				results[id] = "成功"
			} else {
				results[id] = out
			}
		}
		writeJSON(w, 200, map[string]any{"results": results})
	})

	// Saved ADB/Shell Commands & Console Execution
	mux.HandleFunc("GET /api/commands", func(w http.ResponseWriter, r *http.Request) {
		list, err := s.Store.ListCommands()
		if err != nil {
			writeErr(w, 500, err)
			return
		}
		writeJSON(w, 200, list)
	})
	mux.HandleFunc("POST /api/commands", func(w http.ResponseWriter, r *http.Request) {
		var c protocol.SavedCommand
		if err := json.NewDecoder(r.Body).Decode(&c); err != nil {
			writeErr(w, 400, err)
			return
		}
		if c.ID == "" {
			c.ID = "cmd-" + strconv.FormatInt(time.Now().UnixNano(), 36)
		}
		if err := s.Store.UpsertCommand(c); err != nil {
			writeErr(w, 400, err)
			return
		}
		writeJSON(w, 200, c)
	})
	mux.HandleFunc("DELETE /api/commands/{id}", func(w http.ResponseWriter, r *http.Request) {
		if err := s.Store.DeleteCommand(r.PathValue("id")); err != nil {
			writeErr(w, 400, err)
			return
		}
		writeJSON(w, 200, map[string]bool{"ok": true})
	})
	mux.HandleFunc("POST /api/commands/run", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			DeviceIDs []string `json:"deviceIds"`
			Command   string   `json:"command"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeErr(w, 400, err)
			return
		}
		outputs := map[string]string{}
		for _, id := range req.DeviceIDs {
			out, err := s.Transport.RunShell(r.Context(), id, req.Command)
			if err != nil {
				outputs[id] = "错误: " + err.Error()
			} else if out == "" {
				outputs[id] = "✓ 执行成功"
			} else {
				outputs[id] = out
			}
		}
		writeJSON(w, 200, map[string]any{"outputs": outputs})
	})

	// Real-time Traffic Metrics
	mux.HandleFunc("GET /api/metrics/traffic", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 200, s.Streams.TrafficSnapshot())
	})

	// Global & UI Configs (KV)
	mux.HandleFunc("GET /api/configs", func(w http.ResponseWriter, r *http.Request) {
		kv, err := s.Store.GetAllConfigs()
		if err != nil {
			writeErr(w, 500, err)
			return
		}
		writeJSON(w, 200, kv)
	})
	mux.HandleFunc("PUT /api/configs", func(w http.ResponseWriter, r *http.Request) {
		var kv map[string]string
		if err := json.NewDecoder(r.Body).Decode(&kv); err != nil {
			writeErr(w, 400, err)
			return
		}
		if err := s.Store.SetConfigs(kv); err != nil {
			writeErr(w, 400, err)
			return
		}
		if raw := kv["globalSettings"]; raw != "" {
			s.applyGlobalQuality(raw)
		}
		writeJSON(w, 200, map[string]bool{"ok": true})
	})

	// Screen frame & Sync Input & Quick Actions
	mux.HandleFunc("GET /api/devices/{id}/screen", func(w http.ResponseWriter, r *http.Request) {
		displayID, _ := strconv.Atoi(r.URL.Query().Get("displayId"))
		maxAgeMs, _ := strconv.Atoi(r.URL.Query().Get("maxAgeMs"))
		if maxAgeMs <= 0 {
			maxAgeMs = 350
		}
		data, ct, err := s.Media.GetFrame(r.Context(), r.PathValue("id"), displayID, time.Duration(maxAgeMs)*time.Millisecond)
		if err != nil {
			// 画面失败时主动重建端点（懒加载 FRP 隧道可能已被回收/换端口），
			// 下一次轮询即可恢复画面，而不是一直 502。
			if eerr := s.EnsureDeviceEndpoint(r.PathValue("id")); eerr == nil {
				data, ct, err = s.Media.GetFrame(r.Context(), r.PathValue("id"), displayID, time.Duration(maxAgeMs)*time.Millisecond)
			}
		}
		if err != nil {
			writeErr(w, 502, err)
			return
		}
		w.Header().Set("Content-Type", ct)
		w.Header().Set("Cache-Control", "no-store")
		_, _ = w.Write(data)
	})
	mux.HandleFunc("POST /api/input/sync", func(w http.ResponseWriter, r *http.Request) {
		var req protocol.SyncInputRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeErr(w, 400, err)
			return
		}
		if len(req.DeviceIDs) > 0 {
			s.Scripts.RecordInputIfActive(req.DeviceIDs[0], req.Input)
		}
		errs := s.Media.BroadcastInput(r.Context(), req)
		// 把 HTTP 输入结果同步到设备状态（切换遮罩依赖该状态）：
		// 成功 → ready；失败 → reconnecting。否则底部按键走 HTTP 输入虽然能操作设备，
		// 但前端 inputReady 一直停在 false，大屏触控遮罩永远不消失。
		for _, id := range req.DeviceIDs {
			if msg, bad := errs[id]; bad && msg != "" {
				s.Transport.SetDeviceInputState(id, false, "reconnecting", "")
			} else {
				s.Transport.SetDeviceInputState(id, true, "ready", "")
			}
		}
		writeJSON(w, 200, map[string]any{"errors": errs})
	})
	mux.HandleFunc("POST /api/devices/quick-action", func(w http.ResponseWriter, r *http.Request) {
		var req protocol.QuickActionRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeErr(w, 400, err)
			return
		}
		errs := map[string]string{}
		for _, id := range req.DeviceIDs {
			if err := s.Transport.QuickAction(r.Context(), id, req.Action, req.Params); err != nil {
				errs[id] = err.Error()
			}
		}
		writeJSON(w, 200, map[string]any{"errors": errs})
	})
	mux.HandleFunc("POST /api/devices/provision", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			DeviceIDs []string             `json:"deviceIds"`
			Options   adb.ProvisionOptions `json:"options"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeErr(w, 400, err)
			return
		}
		results := make([]adb.ProvisionResult, 0, len(req.DeviceIDs))
		for _, id := range req.DeviceIDs {
			res := s.Transport.ProvisionDevice(r.Context(), id, req.Options)
			if res.OK && s.Cloud.Config().Token != "" {
				if tok, err := s.Cloud.IssueDeviceToken(r.Context(), id); err == nil {
					if err := s.Transport.BindDeviceToCloud(r.Context(), id, s.Cloud.Config().ServerURL, tok); err == nil {
						res.Steps = append(res.Steps, adb.ProvisionStepResult{Name: "绑定异地云端穿透", OK: true, Detail: s.Cloud.Config().ServerURL})
					} else {
						res.Steps = append(res.Steps, adb.ProvisionStepResult{Name: "绑定异地云端穿透", OK: false, Detail: err.Error()})
					}
				}
			}
			results = append(results, res)
		}
		writeJSON(w, 200, results)
	})

	// Bind an already-connected phone to the current cloud account for standalone remote FRP/IPv6 access
	mux.HandleFunc("POST /api/devices/{id}/bind-cloud", func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		cfg := s.Cloud.Config()
		if cfg.Token == "" || cfg.ServerURL == "" {
			writeErr(w, 400, errors.New("请先登录云端账号"))
			return
		}
		tok, err := s.Cloud.IssueDeviceToken(r.Context(), id)
		if err != nil {
			writeErr(w, 400, err)
			return
		}
		if err := s.Transport.BindDeviceToCloud(r.Context(), id, cfg.ServerURL, tok); err != nil {
			writeErr(w, 400, err)
			return
		}
		writeJSON(w, 200, map[string]any{"ok": true, "deviceId": id, "serverUrl": cfg.ServerURL})
	})

	// Virtual Displays (via Android agov-agent or iOS agov-agent-ios)
	mux.HandleFunc("POST /api/devices/{id}/vdisplay", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Width     int    `json:"width"`
			Height    int    `json:"height"`
			DPI       int    `json:"dpi"`
			AppBundle string `json:"appBundle"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		info, err := s.Transport.CreateVDisplay(r.Context(), r.PathValue("id"), req.Width, req.Height, req.DPI, req.AppBundle)
		if err != nil {
			writeErr(w, 500, err)
			return
		}
		_ = s.Transport.Refresh(r.Context())
		// 待机/FRP 设备不会周期探活，必须单独刷新屏幕列表，否则前端看不到新建的虚屏标签。
		s.Transport.RefreshDeviceDisplays(r.Context(), r.PathValue("id"))
		writeJSON(w, 200, info)
	})
	mux.HandleFunc("DELETE /api/devices/{id}/vdisplay/{displayId}", func(w http.ResponseWriter, r *http.Request) {
		did, _ := strconv.Atoi(r.PathValue("displayId"))
		if err := s.Transport.DestroyVDisplay(r.Context(), r.PathValue("id"), did); err != nil {
			writeErr(w, 500, err)
			return
		}
		_ = s.Transport.Refresh(r.Context())
		// 销毁虚屏后同样刷新屏幕列表。
		s.Transport.RefreshDeviceDisplays(r.Context(), r.PathValue("id"))
		writeJSON(w, 200, map[string]bool{"ok": true})
	})

	// Window geometry
	mux.HandleFunc("GET /api/window-geometry/{id}", func(w http.ResponseWriter, r *http.Request) {
		g, err := s.Store.GetWindowGeometry(r.PathValue("id"))
		if err != nil {
			writeErr(w, 500, err)
			return
		}
		writeJSON(w, 200, g)
	})
	mux.HandleFunc("POST /api/window-geometry", func(w http.ResponseWriter, r *http.Request) {
		var g protocol.WindowGeometry
		if err := json.NewDecoder(r.Body).Decode(&g); err != nil {
			writeErr(w, 400, err)
			return
		}
		if err := s.Store.SaveWindowGeometry(g); err != nil {
			writeErr(w, 400, err)
			return
		}
		writeJSON(w, 200, map[string]bool{"ok": true})
	})

	// Scripts & Tasks
	mux.HandleFunc("GET /api/scripts", func(w http.ResponseWriter, r *http.Request) {
		list, err := s.Scripts.ListScripts()
		if err != nil {
			writeErr(w, 500, err)
			return
		}
		writeJSON(w, 200, list)
	})
	mux.HandleFunc("POST /api/scripts/upload", func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseMultipartForm(256 << 20); err != nil {
			writeErr(w, 400, err)
			return
		}
		file, hdr, err := r.FormFile("file")
		if err != nil {
			writeErr(w, 400, err)
			return
		}
		defer file.Close()
		rec, err := s.Scripts.ImportPackage(hdr.Filename, file)
		if err != nil {
			writeErr(w, 400, err)
			return
		}
		writeJSON(w, 200, rec)
	})
	mux.HandleFunc("DELETE /api/scripts/{id}", func(w http.ResponseWriter, r *http.Request) {
		if err := s.Scripts.DeleteScript(r.PathValue("id")); err != nil {
			writeErr(w, 400, err)
			return
		}
		writeJSON(w, 200, map[string]bool{"ok": true})
	})
	mux.HandleFunc("POST /api/tasks/run", func(w http.ResponseWriter, r *http.Request) {
		var req protocol.BatchTaskRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeErr(w, 400, err)
			return
		}
		runs, err := s.Scripts.RunBatch(req)
		if err != nil {
			writeErr(w, 400, err)
			return
		}
		writeJSON(w, 200, runs)
	})
	mux.HandleFunc("POST /api/tasks/stop", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			DeviceIDs []string `json:"deviceIds"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeErr(w, 400, err)
			return
		}
		s.Scripts.StopDevices(r.Context(), req.DeviceIDs)
		writeJSON(w, 200, map[string]bool{"ok": true})
	})
	mux.HandleFunc("GET /api/tasks", func(w http.ResponseWriter, r *http.Request) {
		list, err := s.Store.ListTaskRuns(100)
		if err != nil {
			writeErr(w, 500, err)
			return
		}
		writeJSON(w, 200, list)
	})

	// Recorder (小白操作录制)
	mux.HandleFunc("GET /api/recorder", func(w http.ResponseWriter, r *http.Request) {
		list, _ := s.Store.ListRecordedScripts()
		writeJSON(w, 200, map[string]any{
			"status":  s.Scripts.RecorderStatus(),
			"scripts": list,
		})
	})
	mux.HandleFunc("POST /api/recorder/start", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			DeviceID string `json:"deviceId"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		s.Scripts.StartRecording(req.DeviceID)
		writeJSON(w, 200, s.Scripts.RecorderStatus())
	})
	mux.HandleFunc("POST /api/recorder/stop", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Name string `json:"name"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		rec, err := s.Scripts.StopAndSaveRecording(req.Name)
		if err != nil {
			writeErr(w, 500, err)
			return
		}
		writeJSON(w, 200, rec)
	})
	mux.HandleFunc("POST /api/recorder/replay", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			RecordID  string   `json:"recordId"`
			DeviceIDs []string `json:"deviceIds"`
			JitterMs  int      `json:"jitterMs"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeErr(w, 400, err)
			return
		}
		if err := s.Scripts.ReplayRecorded(context.Background(), req.RecordID, req.DeviceIDs, req.JitterMs); err != nil {
			writeErr(w, 400, err)
			return
		}
		writeJSON(w, 200, map[string]bool{"ok": true})
	})
	mux.HandleFunc("DELETE /api/recorder/{id}", func(w http.ResponseWriter, r *http.Request) {
		if err := s.Store.DeleteRecordedScript(r.PathValue("id")); err != nil {
			writeErr(w, 400, err)
			return
		}
		writeJSON(w, 200, map[string]bool{"ok": true})
	})

	// Files
	mux.HandleFunc("GET /api/files/local", func(w http.ResponseWriter, r *http.Request) {
		list, err := s.Files.ListLocal(r.URL.Query().Get("dir"))
		if err != nil {
			writeErr(w, 400, err)
			return
		}
		writeJSON(w, 200, list)
	})
	mux.HandleFunc("GET /api/files/device/{id}", func(w http.ResponseWriter, r *http.Request) {
		list, err := s.Files.ListDevice(r.Context(), r.PathValue("id"), r.URL.Query().Get("dir"))
		if err != nil {
			writeErr(w, 400, err)
			return
		}
		writeJSON(w, 200, list)
	})
	mux.HandleFunc("POST /api/files/push", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Items       []protocol.BatchFileAssignItem `json:"items"`
			Concurrency int                            `json:"concurrency"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeErr(w, 400, err)
			return
		}
		conc := req.Concurrency
		if conc <= 0 {
			conc = 8
		}
		res := s.Files.BatchPushWithOptions(r.Context(), req.Items, conc)
		writeJSON(w, 200, res)
	})
	mux.HandleFunc("POST /api/files/pull", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			DeviceID   string `json:"deviceId"`
			RemotePath string `json:"remotePath"`
			LocalPath  string `json:"localPath"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeErr(w, 400, err)
			return
		}
		if err := s.Files.Pull(r.Context(), req.DeviceID, req.RemotePath, req.LocalPath); err != nil {
			writeErr(w, 400, err)
			return
		}
		writeJSON(w, 200, map[string]bool{"ok": true})
	})

	// Cloud Server & FRP Relay Settings
	mux.HandleFunc("GET /api/cloud/config", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 200, s.Cloud.Config())
	})
	mux.HandleFunc("POST /api/cloud/login", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			ServerURL string `json:"serverUrl"`
			Username  string `json:"username"`
			Password  string `json:"password"`
			TOTPCode  string `json:"totpCode"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeErr(w, 400, err)
			return
		}
		cfg, err := s.Cloud.Login(r.Context(), req.ServerURL, req.Username, req.Password, req.TOTPCode)
		if err != nil {
			writeErr(w, 401, err)
			return
		}
		writeJSON(w, 200, cfg)
	})
	mux.HandleFunc("POST /api/cloud/logout", func(w http.ResponseWriter, r *http.Request) {
		s.FRP.Stop()
		writeJSON(w, 200, s.Cloud.Logout())
	})
	mux.HandleFunc("POST /api/cloud/password", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			OldPassword string `json:"oldPassword"`
			NewPassword string `json:"newPassword"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeErr(w, 400, err)
			return
		}
		if err := s.Cloud.ChangePassword(r.Context(), req.OldPassword, req.NewPassword); err != nil {
			writeErr(w, 400, err)
			return
		}
		writeJSON(w, 200, map[string]bool{"ok": true})
	})
	mux.HandleFunc("GET /api/cloud/frp/status", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 200, s.FRP.Status())
	})
	mux.HandleFunc("GET /api/cloud/frp/pool", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 200, s.FRPPool.Stats())
	})
	// Real-time per-device link diagnostics (actual P2P/STCP/LAN/USB channel + measured RTT).
	// 单设备实时网络链路诊断（返回真实传输通道类型 UDP P2P (XTCP) / STCP relay / LAN / USB 与实测 RTT 延迟）。
	mux.HandleFunc("GET /api/devices/{id}/net-stats", func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		dev, ok := s.Transport.Get(id)
		if !ok {
			writeErr(w, 404, errors.New("device not found"))
			return
		}
		if s.FRPPool != nil && s.FRPPool.HasRegistered(id) {
			_ = s.EnsureDeviceEndpoint(id)
		}
		linkType := "LAN direct"
		isP2P := true
		tunnelAddr := ""
		if s.IPv6 != nil && s.IPv6.IsActive(id) {
			linkType = "IPv6 P2P 直连"
			isP2P = true
			tunnelAddr = "ipv6"
		}
		poolStats := s.FRPPool.Stats()
		for _, t := range poolStats.Tunnels {
			if tunnelAddr == "ipv6" {
				break
			}
			if t.DeviceID == id {
				tunnelAddr = t.LocalAddr
				switch t.Mode {
				case "xtcp_only":
					linkType = "UDP P2P (XTCP)"
					isP2P = true
				case "xtcp+stcp":
					linkType = "UDP P2P / STCP"
					isP2P = true
				default:
					linkType = "STCP relay"
					isP2P = false
				}
				break
			}
		}
		if tunnelAddr == "" {
			switch dev.Transport {
			case protocol.TransportUSB:
				linkType = "USB direct"
			case protocol.TransportIPv6:
				linkType = "IPv6 direct"
			case protocol.TransportIPv4:
				linkType = "IPv4 direct"
			case protocol.TransportFRP:
				if s.FRPPool.HasRegistered(id) {
					linkType = "FRP standby (XTCP)"
				} else {
					linkType = "UDP P2P (XTCP)"
				}
			case protocol.TransportCloud:
				linkType = "STCP relay"
				isP2P = false
			default:
				linkType = "LAN direct"
			}
		}

		baseURL := ""
		if tunnelAddr != "" {
			baseURL = "http://" + tunnelAddr
		} else if dev.Platform == protocol.PlatformIOS {
			baseURL = strings.TrimRight(dev.Endpoint, "/")
		} else {
			baseURL = s.Transport.ADB().AgentBaseURL(dev.Endpoint)
		}

		rttMs := -1.0
		reachable := false
		if baseURL != "" {
			t0 := time.Now()
			req, _ := http.NewRequestWithContext(r.Context(), http.MethodGet, baseURL+"/v1/status", nil)
			resp, err := (&http.Client{Timeout: 2 * time.Second}).Do(req)
			if err == nil {
				_ = resp.Body.Close()
				if resp.StatusCode >= 200 && resp.StatusCode < 300 {
					reachable = true
					rttMs = float64(time.Since(t0).Microseconds()) / 1000.0
				}
			}
		}

		writeJSON(w, 200, map[string]any{
			"deviceId":   id,
			"linkType":   linkType,
			"isP2P":      isP2P,
			"tunnelAddr": tunnelAddr,
			"endpoint":   baseURL,
			"rttMs":      rttMs,
			"reachable":  reachable,
		})
	})
	// Direct FRP bind (pushes frpsAddr + token directly to a USB/WiFi phone without HotGo login).
	// 直连 FRP 绑定（无需登录 HotGo，直接向当前 USB/WiFi 在线手机下发 frpsAddr + token）。
	mux.HandleFunc("POST /api/frp/direct/bind", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			DeviceID    string `json:"deviceId"`
			FRPSAddr    string `json:"frpsAddr"`
			FRPSToken   string `json:"frpsToken"`
			RelaySecret string `json:"relaySecret"`
			UserID      string `json:"userId"`
			AllowRelay  bool   `json:"allowRelay"`
			Name        string `json:"name"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeErr(w, 400, err)
			return
		}
		req.DeviceID = strings.TrimSpace(req.DeviceID)
		req.FRPSAddr = strings.TrimSpace(req.FRPSAddr)
		req.FRPSToken = strings.TrimSpace(req.FRPSToken)
		if req.DeviceID == "" || req.FRPSAddr == "" || req.FRPSToken == "" {
			writeErr(w, 400, errors.New("deviceId, frpsAddr, frpsToken 均为必填"))
			return
		}
		if req.UserID == "" {
			req.UserID = "direct"
		}
		if req.RelaySecret == "" {
			req.RelaySecret = req.FRPSToken
		}
		if req.Name == "" {
			req.Name = req.DeviceID
		}
		dev, ok := s.Transport.Get(req.DeviceID)
		if !ok {
			writeErr(w, 404, errors.New("未找到该在线设备"))
			return
		}
		baseURL := ""
		if dev.Platform == protocol.PlatformIOS {
			baseURL = strings.TrimRight(dev.Endpoint, "/")
		} else {
			baseURL = s.Transport.ADB().AgentBaseURL(dev.Endpoint)
		}
		if baseURL == "" {
			writeErr(w, 400, errors.New("设备 Agent 地址不可达"))
			return
		}
		payload, _ := json.Marshal(map[string]any{
			"frpsAddr":    req.FRPSAddr,
			"frpsToken":   req.FRPSToken,
			"relaySecret": req.RelaySecret,
			"userId":      req.UserID,
			"allowRelay":  req.AllowRelay,
			"deviceId":    req.DeviceID,
			"name":        req.Name,
		})
		hreq, _ := http.NewRequestWithContext(r.Context(), http.MethodPost, baseURL+"/v1/cloud/bind", strings.NewReader(string(payload)))
		hreq.Header.Set("Content-Type", "application/json")
		resp, err := (&http.Client{Timeout: 8 * time.Second}).Do(hreq)
		if err != nil {
			writeErr(w, 502, err)
			return
		}
		defer resp.Body.Close()
		var out any
		_ = json.NewDecoder(resp.Body).Decode(&out)
		if resp.StatusCode >= 300 {
			writeJSON(w, resp.StatusCode, out)
			return
		}
		writeJSON(w, 200, map[string]any{"ok": true, "phone": out})
	})
	// Direct FRP connect (registers remote devices into lazy XTCP pool without HotGo login).
	// 直连 FRP 连接（无需登录 HotGo，直接将异地设备登记到纯 XTCP 懒加载隧道池并上墙）。
	mux.HandleFunc("POST /api/frp/direct/connect", func(w http.ResponseWriter, r *http.Request) {
		var req directFRPConfig
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeErr(w, 400, err)
			return
		}
		req.FRPSAddr = strings.TrimSpace(req.FRPSAddr)
		req.FRPSToken = strings.TrimSpace(req.FRPSToken)
		if req.FRPSAddr == "" || req.FRPSToken == "" || len(req.Devices) == 0 {
			writeErr(w, 400, errors.New("frpsAddr, frpsToken, devices 均为必填"))
			return
		}
		pol, attached := s.applyDirectFRPConfig(req, true)
		writeJSON(w, 200, map[string]any{
			"ok":       true,
			"policy":   pol,
			"attached": attached,
			"pool":     s.FRPPool.Stats(),
		})
	})
	s.registerAPKRoutes(mux)
	s.registerDirectFRPAddRoute(mux)
	mux.HandleFunc("POST /api/cloud/frp/stop", func(w http.ResponseWriter, r *http.Request) {
		s.FRP.Stop()
		writeJSON(w, 200, s.FRP.Status())
	})
	mux.HandleFunc("POST /api/cloud/frp/start", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Mode string `json:"mode"` // host | viewer
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		mode := strings.ToLower(strings.TrimSpace(req.Mode))
		if mode == "" {
			mode = s.Cloud.Config().RelayMode
		}
		if mode != "host" && mode != "viewer" {
			writeErr(w, 400, errors.New("mode 必须为 host 或 viewer"))
			return
		}
		cfg, err := s.Cloud.RequestRelayTicket(r.Context())
		if err != nil {
			writeErr(w, 400, err)
			return
		}
		opts := frp.Options{
			FRPSAddr:    cfg.FRPSAddr,
			FRPSToken:   cfg.FRPSToken,
			Ticket:      cfg.FRPTicket,
			RelaySecret: cfg.RelaySecret,
			UserID:      cfg.UserID,
		}
		if mode == "host" {
			targets, relayDevs := s.collectFRPHostTargets()
			st, err := s.FRP.StartHost(opts, targets)
			if err != nil {
				writeErr(w, 400, err)
				return
			}
			_ = s.Cloud.ReportRelayDevices(r.Context(), relayDevs)
			writeJSON(w, 200, st)
			return
		}
		remotes, err := s.Cloud.ListRelayDevices(r.Context())
		if err != nil {
			writeErr(w, 400, err)
			return
		}
		frpRemotes := make([]frp.RemoteDevice, 0, len(remotes))
		for _, d := range remotes {
			frpRemotes = append(frpRemotes, frp.RemoteDevice{
				DeviceID: d.DeviceID,
				Name:     d.Name,
				Platform: d.Platform,
				Node:     d.Node,
			})
		}
		st, err := s.FRP.StartViewer(opts, frpRemotes)
		if err != nil {
			writeErr(w, 400, err)
			return
		}
		for _, t := range st.Tunnels {
			s.Transport.AttachRemoteDevice(r.Context(), t.DeviceID, t.Name, t.Platform, "http://"+t.LocalAddr, protocol.TransportFRP)
		}
		writeJSON(w, 200, st)
	})
	// Unified 6-mode network switch: usb | lan | ipv4 | ipv6 | frp | cloud
	mux.HandleFunc("POST /api/cloud/network/apply", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Mode     string `json:"mode"`     // usb | lan | ipv4 | ipv6 | frp | cloud
			Address  string `json:"address"`  // optional direct IPv4/IPv6 host:port
			Platform string `json:"platform"` // optional android | ios when adding direct address
			Name     string `json:"name"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeErr(w, 400, err)
			return
		}
		mode := strings.ToLower(strings.TrimSpace(req.Mode))
		attached := 0
		switch mode {
		case "usb", "lan":
			s.FRP.Stop()
			s.FRPPool.Disable()
			writeJSON(w, 200, map[string]any{"ok": true, "mode": mode, "attached": 0, "frp": s.FRP.Status(), "pool": s.FRPPool.Stats()})
			return
		case "ipv4":
			s.FRP.Stop()
			s.FRPPool.Disable()
			if addr := strings.TrimSpace(req.Address); addr != "" {
				plat := req.Platform
				if plat == "" {
					if strings.HasSuffix(addr, ":8820") {
						plat = "ios"
					} else {
						plat = "android"
					}
				}
				devID := "ipv4-" + strings.ReplaceAll(addr, ":", "_")
				if s.Transport.AttachRemoteDevice(r.Context(), devID, req.Name, plat, addr, protocol.TransportIPv4) != nil {
					attached++
				}
			} else if s.Cloud.Config().Token != "" {
				if remotes, err := s.Cloud.ListRelayDevices(r.Context()); err == nil {
					for _, d := range remotes {
						if d.IPv4 == "" {
							continue
						}
						port := d.Port
						if port <= 0 {
							if d.Platform == "ios" {
								port = 8820
							} else {
								port = 18821
							}
						}
						base := "http://" + net.JoinHostPort(d.IPv4, strconv.Itoa(port))
						if s.Transport.AttachRemoteDevice(r.Context(), d.DeviceID, d.Name, d.Platform, base, protocol.TransportIPv4) != nil {
							attached++
						}
					}
				}
			}
			writeJSON(w, 200, map[string]any{"ok": true, "mode": mode, "attached": attached, "frp": s.FRP.Status()})
			return
		case "ipv6":
			s.FRP.Stop()
			s.FRPPool.Disable()
			if addr := strings.TrimSpace(req.Address); addr != "" {
				plat := req.Platform
				if plat == "" {
					plat = "android"
				}
				devID := "ipv6-" + strconv.FormatInt(time.Now().Unix(), 10)
				if s.Transport.AttachRemoteDevice(r.Context(), devID, req.Name, plat, addr, protocol.TransportIPv6) != nil {
					attached++
				}
			} else {
				remotes, err := s.Cloud.ListRelayDevices(r.Context())
				if err != nil {
					writeErr(w, 400, err)
					return
				}
				for _, d := range remotes {
					if d.IPv6 == "" {
						continue
					}
					port := d.Port
					if port <= 0 {
						if d.Platform == "ios" {
							port = 8820
						} else {
							port = 18821
						}
					}
					base := "http://" + net.JoinHostPort(d.IPv6, strconv.Itoa(port))
					if s.Transport.AttachRemoteDevice(r.Context(), d.DeviceID, d.Name, d.Platform, base, protocol.TransportIPv6) != nil {
						attached++
					}
				}
			}
			writeJSON(w, 200, map[string]any{"ok": true, "mode": mode, "attached": attached, "frp": s.FRP.Status()})
			return
		case "frp", "cloud":
			cfg, err := s.Cloud.RequestRelayTicket(r.Context())
			if err != nil {
				writeErr(w, 400, err)
				return
			}
			remotes, err := s.Cloud.ListRelayDevices(r.Context())
			if err != nil {
				writeErr(w, 400, err)
				return
			}
			frpRemotes := make([]frp.RemoteDevice, 0, len(remotes))
			for _, d := range remotes {
				if mode == "frp" && d.IPv6 != "" && s.IPv6 != nil {
					port := d.Port
					if port <= 0 {
						if d.Platform == "ios" {
							port = 8820
						} else {
							port = 18821
						}
					}
					s.IPv6.Register(d.DeviceID, d.IPv6, port)
				}
				frpRemotes = append(frpRemotes, frp.RemoteDevice{
					DeviceID: d.DeviceID,
					Name:     d.Name,
					Platform: d.Platform,
					Node:     d.Node,
				})
			}
			forceSTCP := mode == "cloud"
			s.FRP.Stop()
			// Register all remote devices into the lazy FRP VisitorPool (0 standby tunnels).
			// Tunnels are opened on-demand only when a device enters the wall viewport, control modal, or script run.
			// 将全部异地设备登记到懒加载 FRP 隧道池（待机 0 隧道），仅在进入屏幕墙可视区、单控或执行脚本时按需拉起。
			s.FRPPool.Configure(frp.Options{
				FRPSAddr:    cfg.FRPSAddr,
				FRPSToken:   cfg.FRPSToken,
				Ticket:      cfg.FRPTicket,
				RelaySecret: cfg.RelaySecret,
				UserID:      cfg.UserID,
			}, forceSTCP, frpRemotes)

			trMode := protocol.TransportFRP
			if forceSTCP {
				trMode = protocol.TransportCloud
			}
			standby := make([]transport.StandbyRemote, 0, len(frpRemotes))
			for _, d := range frpRemotes {
				standby = append(standby, transport.StandbyRemote{
					DeviceID: d.DeviceID,
					Name:     d.Name,
					Platform: d.Platform,
				})
			}
			attached = s.Transport.AttachStandbyRemoteDevices(standby, trMode)
			for _, d := range standby {
				s.Streams.RestartDeviceStreams(d.DeviceID)
			}
			writeJSON(w, 200, map[string]any{
				"ok":       true,
				"mode":     mode,
				"attached": attached,
				"pool":     s.FRPPool.Stats(),
				"frp":      s.FRP.Status(),
			})
			return
		default:
			writeErr(w, 400, errors.New("不支持的网络模式: "+mode))
		}
	})
	mux.HandleFunc("GET /api/cloud/relay-devices", func(w http.ResponseWriter, r *http.Request) {
		devs, err := s.Cloud.ListRelayDevices(r.Context())
		if err != nil {
			writeErr(w, 400, err)
			return
		}
		writeJSON(w, 200, devs)
	})
	mux.HandleFunc("POST /api/cloud/redeem", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Code string `json:"code"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		cfg, err := s.Cloud.Redeem(r.Context(), req.Code)
		if err != nil {
			writeErr(w, 400, err)
			return
		}
		writeJSON(w, 200, cfg)
	})
	mux.HandleFunc("POST /api/cloud/relay-ticket", func(w http.ResponseWriter, r *http.Request) {
		cfg, err := s.Cloud.RequestRelayTicket(r.Context())
		if err != nil {
			writeErr(w, 400, err)
			return
		}
		writeJSON(w, 200, cfg)
	})
	mux.HandleFunc("POST /api/cloud/settings", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			ServerURL string `json:"serverUrl"`
			NodeName  string `json:"nodeName"`
			RelayMode string `json:"relayMode"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		writeJSON(w, 200, s.Cloud.UpdateRelaySettings(req.ServerURL, req.NodeName, req.RelayMode))
	})

	// Logs
	mux.HandleFunc("GET /api/logs", func(w http.ResponseWriter, r *http.Request) {
		limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
		writeJSON(w, 200, s.Scripts.RecentLogs(r.URL.Query().Get("deviceId"), limit))
	})
	mux.HandleFunc("DELETE /api/logs", func(w http.ResponseWriter, r *http.Request) {
		s.Scripts.ClearLogs()
		writeJSON(w, 200, map[string]bool{"ok": true})
	})

	// Embedded SPA static files
	if s.staticFS != nil {
		fileServer := http.FileServer(http.FS(s.staticFS))
		mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
			p := strings.TrimPrefix(r.URL.Path, "/")
			if p == "" {
				p = "index.html"
			}
			if _, err := fs.Stat(s.staticFS, p); err != nil {
				r.URL.Path = "/"
			}
			fileServer.ServeHTTP(w, r)
		})
	}

	return withCORS(s.perfMiddleware(mux))
}

func withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, status int, err error) {
	writeJSON(w, status, map[string]string{"error": err.Error()})
}

func errString(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}
