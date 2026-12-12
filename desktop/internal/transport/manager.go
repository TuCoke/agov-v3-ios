package transport

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"sort"
	"strings"
	"sync"
	"time"

	"autogov.dev/agov-cloud/desktop/internal/storage"
	"autogov.dev/agov-cloud/desktop/internal/transport/adb"
	"autogov.dev/agov-cloud/desktop/internal/transport/ios"
	"autogov.dev/agov-cloud/shared/protocol"
)

type Manager struct {
	store       *storage.Store
	adb         *adb.Service
	ios         *ios.Service
	mu          sync.RWMutex
	drivers     map[protocol.Platform]DeviceDriver
	devices     map[string]*protocol.Device
	missCounts  map[string]int // consecutive misses before marking offline (debounce)
	lastEmitted map[string]deviceDigest
	onChange    func([]protocol.Device)
	onDelta     func(DeviceDelta)
	isStandby   func(deviceID string) bool
	// endpointRefresher 由 app 层注入（重新拉 FRP 隧道并绑定端点），用于通道健康自愈。
	endpointRefresher func(deviceID string)
}

// SetStandbyChecker registers a predicate indicating whether a device is managed by the lazy FRP tunnel pool.
// Standby FRP devices stay online across idle tunnel eviction so the UI can re-acquire tunnels on demand.
// SetStandbyChecker 注册懒加载 FRP 隧道池判定钩子：待机 FRP 设备在隧道空闲回收后保持在线状态，避免被定时探活误标离线死锁。
func (m *Manager) SetStandbyChecker(fn func(deviceID string) bool) {
	m.mu.Lock()
	m.isStandby = fn
	m.mu.Unlock()
}

func NewManager(st *storage.Store, onChange func([]protocol.Device)) *Manager {
	adbSvc := adb.NewService()
	iosSvc := ios.NewService()
	m := &Manager{
		store:      st,
		adb:        adbSvc,
		ios:        iosSvc,
		drivers:    make(map[protocol.Platform]DeviceDriver),
		devices:    make(map[string]*protocol.Device),
		missCounts: make(map[string]int),
		onChange:   onChange,
	}
	m.RegisterDriver(newAndroidDriver(adbSvc))
	m.RegisterDriver(newIOSDriver(iosSvc))
	// Seed from persisted SQLite devices (initially marked offline until probed)
	if st != nil {
		if saved, err := st.ListDevices(); err == nil {
			for _, d := range saved {
				cp := d
				cp.Online = false
				if len(cp.Displays) == 0 {
					w, h := cp.Width, cp.Height
					if w <= 0 {
						w, h = 1080, 2400
					}
					cp.Displays = []protocol.DisplayInfo{{DisplayID: 0, Name: "物理主屏", Width: w, Height: h}}
				}
				m.devices[cp.ID] = &cp
				// Restore persisted LAN IP so unplugged Android devices reconnect automatically on restart
				if cp.Platform == protocol.PlatformAndroid && cp.LanIP != "" {
					m.adb.SetAgentLAN(cp.ID, cp.LanIP)
				}
			}
		}
	}
	return m
}

// RegisterDriver registers (or replaces) a duck-typed platform driver.
func (m *Manager) RegisterDriver(d DeviceDriver) {
	if d == nil {
		return
	}
	m.mu.Lock()
	m.drivers[d.Platform()] = d
	m.mu.Unlock()
}

func (m *Manager) driverFor(deviceID string) (*protocol.Device, DeviceDriver, error) {
	m.mu.RLock()
	d, ok := m.devices[deviceID]
	if !ok {
		m.mu.RUnlock()
		return nil, nil, fmt.Errorf("device not found: %s", deviceID)
	}
	cp := *d
	drv := m.drivers[cp.Platform]
	m.mu.RUnlock()
	if drv == nil {
		return &cp, nil, fmt.Errorf("no driver registered for platform: %s", cp.Platform)
	}
	return &cp, drv, nil
}

func (m *Manager) ADB() *adb.Service { return m.adb }
func (m *Manager) IOS() *ios.Service { return m.ios }

func (m *Manager) StartLoop(ctx context.Context) {
	go func() {
		_ = m.Refresh(ctx)
		ticker := time.NewTicker(4 * time.Second)
		defer ticker.Stop()
		// 独立健康恢复周期：FRP 隧道断开/端口变化后自动重新拉起并探测，
		// 避免设备"online=true 但画面 502、inputReady 一直 false"的死锁状态。
		recoverTicker := time.NewTicker(5 * time.Second)
		defer recoverTicker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				_ = m.Refresh(ctx)
			case <-recoverTicker.C:
				m.recoverInputChannels(ctx)
			}
		}
	}()
}

// SetEndpointRefresher 注册"重新建立设备端点"的回调（通常指向 lazy FRP 池的 EnsureDeviceEndpoint），
// 供健康恢复周期在端点失效时重新拉隧道。
func (m *Manager) SetEndpointRefresher(fn func(deviceID string)) {
	m.mu.Lock()
	m.endpointRefresher = fn
	m.mu.Unlock()
}

// recoverInputChannels 定期检查"在线但输入不可用"的设备：
// 探测成功 → 恢复 ready；探测失败 → 触发端点重建（重新拉 FRP 隧道）。
func (m *Manager) recoverInputChannels(ctx context.Context) {
	type target struct {
		id        string
		endpoint  string
		transport protocol.TransportMode
	}
	var targets []target
	m.mu.RLock()
	for id, d := range m.devices {
		if d == nil || !d.Online || d.InputReady || d.Platform != protocol.PlatformAndroid {
			continue
		}
		if d.Transport != protocol.TransportFRP && d.Transport != protocol.TransportCloud {
			continue
		}
		targets = append(targets, target{id: id, endpoint: d.Endpoint, transport: d.Transport})
	}
	refresher := m.endpointRefresher
	m.mu.RUnlock()
	if len(targets) == 0 {
		return
	}
	for _, t := range targets {
		pctx, cancel := context.WithTimeout(ctx, 2*time.Second)
		_, err := m.adb.AgentStatus(pctx, t.endpoint)
		cancel()
		if err == nil {
			m.SetDeviceInputState(t.id, true, "ready", "")
			continue
		}
		if refresher != nil {
			go refresher(t.id)
		}
	}
}

func (m *Manager) Refresh(ctx context.Context) error {
	foundAndroid, _ := m.adb.Discover(ctx)
	onlineAndroid := make(map[string]protocol.Device, len(foundAndroid))
	for _, d := range foundAndroid {
		// When the same physical phone (same canonical hardware ID) is connected via both USB and wireless ADB,
		// always prefer USB (lowest latency) and keep a single unified device entry.
		// 同一物理手机同时通过 USB 与无线 ADB 连接时，始终优先保留 USB 通路，绝不产生重复卡片。
		if prev, exists := onlineAndroid[d.ID]; exists && prev.Transport == protocol.TransportUSB && d.Transport != protocol.TransportUSB {
			continue
		}
		onlineAndroid[d.ID] = d
	}

	// Collect iOS and non-USB Android (LAN/FRP/IPv6/Cloud) targets before locking for updates
	m.mu.RLock()
	var iosTargets []*protocol.Device
	type androidProbeTarget struct {
		id     string
		lanURL string
	}
	var androidProbeTargets []androidProbeTarget
	for _, d := range m.devices {
		// Passive FRP/Cloud remote devices rely on cloud heartbeat + lazy visitor pool;
		// skip active per-device HTTP polling to avoid waking thousands of standby tunnels.
		// 被动 FRP/云转发异地设备由云端心跳与懒加载隧道池维护，跳过每轮主动 HTTP 探活。
		if isPassiveRemote(d) {
			continue
		}
		if d.Platform == protocol.PlatformIOS {
			cp := *d
			iosTargets = append(iosTargets, &cp)
		} else if d.Platform == protocol.PlatformAndroid {
			if _, usbOnline := onlineAndroid[d.ID]; !usbOnline {
				if lanURL := m.adb.GetAgentLAN(d.ID); lanURL != "" {
					androidProbeTargets = append(androidProbeTargets, androidProbeTarget{id: d.ID, lanURL: lanURL})
				}
			}
		}
	}
	m.mu.RUnlock()

	// Bounded worker semaphore (max 32 concurrent HTTP probes) so 500 devices never cause a goroutine/socket storm
	sem := make(chan struct{}, 32)

	type iosProbeResult struct {
		id  string
		st  *ios.StatusResp
		err error
	}
	iosCh := make(chan iosProbeResult, len(iosTargets))
	for _, d := range iosTargets {
		go func(dev *protocol.Device) {
			sem <- struct{}{}
			defer func() { <-sem }()
			st, err := m.ios.Probe(ctx, dev.Endpoint, dev.Token)
			iosCh <- iosProbeResult{id: dev.ID, st: st, err: err}
		}(d)
	}

	type androidProbeResult struct {
		id  string
		st  *adb.AgentStatus
		err error
	}
	andCh := make(chan androidProbeResult, len(androidProbeTargets))
	for _, t := range androidProbeTargets {
		go func(target androidProbeTarget) {
			sem <- struct{}{}
			defer func() { <-sem }()
			st, err := m.adb.ProbeLANAgent(ctx, target.lanURL)
			andCh <- androidProbeResult{id: target.id, st: st, err: err}
		}(t)
	}

	iosStatus := make(map[string]iosProbeResult, len(iosTargets))
	for range iosTargets {
		r := <-iosCh
		iosStatus[r.id] = r
	}
	androidStatus := make(map[string]androidProbeResult, len(androidProbeTargets))
	for range androidProbeTargets {
		r := <-andCh
		androidStatus[r.id] = r
	}

	m.mu.Lock()
	// Update Android devices (pure in-memory, zero network I/O while holding lock)
	for id, existing := range m.devices {
		if isPassiveRemote(existing) {
			continue
		}
		if existing.Platform == protocol.PlatformAndroid {
			if live, ok := onlineAndroid[id]; ok {
				m.missCounts[id] = 0
				existing.Online = true
				existing.Transport = live.Transport
				if live.Battery >= 0 {
					existing.Battery = live.Battery
				}
				existing.Model = live.Model
				existing.OSVersion = live.OSVersion
				existing.Width = live.Width
				existing.Height = live.Height
				existing.Displays = live.Displays
				existing.LastSeen = live.LastSeen
				existing.LastError = ""
				if lanURL := m.adb.GetAgentLAN(id); lanURL != "" {
					ip := strings.TrimPrefix(strings.TrimPrefix(lanURL, "http://"), "https://")
					if host, _, err := net.SplitHostPort(ip); err == nil {
						existing.LanIP = host
					}
				}
				_ = m.store.UpsertDevice(*existing)
				delete(onlineAndroid, id)
			} else {
				// USB temporarily missing? Use concurrently probed LAN/FRP/IPv6 agent result; otherwise debounce 3 ticks
				if res, probed := androidStatus[id]; probed && res.err == nil && res.st != nil && res.st.OK {
					m.missCounts[id] = 0
					m.adb.ClearUSBForward(id)
					existing.Online = true
					if existing.Transport == "" || existing.Transport == protocol.TransportUSB {
						existing.Transport = protocol.TransportLAN
					}
					if res.st.Battery >= 0 {
						existing.Battery = res.st.Battery
					}
					if len(res.st.Displays) > 0 {
						existing.Displays = res.st.Displays
					}
					existing.LastSeen = time.Now().UTC()
					existing.LastError = ""
					continue
				}
				// Lazy FRP standby devices stay online even when their idle visitor tunnel was evicted (re-acquired on demand).
				// 懒加载 FRP 待机设备在空闲隧道回收后保持在线状态，避免误标离线导致无法双击重新拉起隧道。
				if m.isStandby != nil && m.isStandby(id) {
					m.missCounts[id] = 0
					m.adb.ClearUSBForward(id)
					existing.Online = true
					if existing.Transport == "" || existing.Transport == protocol.TransportUSB || existing.Transport == protocol.TransportLAN {
						existing.Transport = protocol.TransportFRP
					}
					existing.LastError = ""
					continue
				}
				m.missCounts[id]++
				if m.missCounts[id] >= 3 {
					m.adb.ClearUSBForward(id)
					existing.Online = false
				}
			}
		}
	}
	for _, live := range onlineAndroid {
		// Deduplicate wireless ADB entries (e.g. "192.168.10.163:42093") that match an existing Android device by LanIP.
		// 无线 ADB 去重：若发现的新条目与已有 Android 设备共享同一局域网 IP，直接复用原设备，避免同一台手机出现两张卡片。
		if strings.Contains(live.ID, ":") {
			liveHost := strings.Split(live.ID, ":")[0]
			merged := false
			for _, ex := range m.devices {
				if ex.Platform == protocol.PlatformAndroid && !strings.Contains(ex.ID, ":") &&
					(ex.LanIP == liveHost || strings.Contains(ex.LanIP, liveHost)) {
					merged = true
					break
				}
			}
			if merged {
				continue
			}
		}
		cp := live
		cp.GroupID = "default"
		m.devices[cp.ID] = &cp
		_ = m.store.UpsertDevice(cp)
	}

	// Update iOS devices
	for id, r := range iosStatus {
		if existing, ok := m.devices[id]; ok {
			if r.err == nil {
				existing.Online = true
				existing.LastSeen = time.Now().UTC()
				existing.LastError = ""
				if r.st != nil {
					if r.st.Model != "" {
						existing.Model = r.st.Model
					}
					if r.st.OS != "" {
						existing.OSVersion = r.st.OS
					}
					if r.st.Width > 0 && r.st.Height > 0 {
						existing.Width = r.st.Width
						existing.Height = r.st.Height
						existing.Displays = []protocol.DisplayInfo{{DisplayID: 0, Name: "物理主屏", Width: r.st.Width, Height: r.st.Height}}
					}
					if r.st.Battery >= 0 {
						existing.Battery = r.st.Battery
					}
					if len(r.st.Displays) > 0 {
						existing.Displays = r.st.Displays
					}
					if r.st.WifiIP != "" {
						existing.LanIP = r.st.WifiIP
					}
				}
				_ = m.store.UpsertDevice(*existing)
			} else {
				existing.Online = false
				existing.LastError = r.err.Error()
			}
		}
	}
	delta := m.computeDeltaLocked()
	snapshot := m.listLocked()
	m.mu.Unlock()

	m.emitUpdates(snapshot, delta)
	return nil
}

func (m *Manager) AddIOSDevice(ctx context.Context, req protocol.AddIOSDeviceRequest) (*protocol.Device, error) {
	host := ios.NormalizeHost(req.Host)
	if host == "" {
		return nil, errors.New("iOS host address is required (e.g. 192.168.10.165:8820)")
	}
	st, err := m.ios.Probe(ctx, host, req.Token)
	id := "ios-" + strings.NewReplacer("http://", "", "https://", "", ":", "-").Replace(host)
	dev := protocol.Device{
		ID:        id,
		Platform:  protocol.PlatformIOS,
		Transport: protocol.TransportLAN,
		Endpoint:  host,
		Token:     req.Token,
		Model:     "iPhone (AGScript)",
		Alias:     req.Alias,
		GroupID:   "default",
		Online:    err == nil,
		Battery:   -1,
		Width:     1170,
		Height:    2532,
		Displays:  []protocol.DisplayInfo{{DisplayID: 0, Name: "物理主屏", Width: 1170, Height: 2532}},
		LastSeen:  time.Now().UTC(),
	}
	if err != nil {
		dev.LastError = err.Error()
	} else if st != nil {
		if st.Model != "" {
			dev.Model = st.Model
		}
		if st.OS != "" {
			dev.OSVersion = st.OS
		}
	}

	m.mu.Lock()
	m.devices[dev.ID] = &dev
	_ = m.store.UpsertDevice(dev)
	snapshot := m.listLocked()
	m.mu.Unlock()

	if m.onChange != nil {
		m.onChange(snapshot)
	}
	return &dev, err
}

func (m *Manager) UpdateDevice(id string, req protocol.UpdateDeviceRequest) error {
	if err := m.store.UpdateDeviceMeta(id, req); err != nil {
		return err
	}
	m.mu.Lock()
	if d, ok := m.devices[id]; ok {
		if req.Alias != nil {
			d.Alias = *req.Alias
		}
		if req.GroupID != nil && *req.GroupID != "" {
			d.GroupID = *req.GroupID
		}
		if req.DeviceNo != nil {
			d.DeviceNo = *req.DeviceNo
		}
		if req.LanIP != nil {
			d.LanIP = *req.LanIP
			if d.Platform == protocol.PlatformAndroid && *req.LanIP != "" {
				m.adb.SetAgentLAN(d.ID, *req.LanIP)
			}
		}
		if req.BootScript != nil {
			d.BootScript = *req.BootScript
		}
		if req.Tags != nil {
			d.Tags = req.Tags
		}
	}
	snapshot := m.listLocked()
	m.mu.Unlock()
	if m.onChange != nil {
		m.onChange(snapshot)
	}
	return nil
}

func (m *Manager) DeleteDevice(id string) error {
	if err := m.store.DeleteDevice(id); err != nil {
		return err
	}
	m.mu.Lock()
	delete(m.devices, id)
	snapshot := m.listLocked()
	m.mu.Unlock()
	if m.onChange != nil {
		m.onChange(snapshot)
	}
	return nil
}

func (m *Manager) SetRunningTask(deviceID, taskID, scriptName string) {
	m.mu.Lock()
	if d, ok := m.devices[deviceID]; ok {
		d.RunningTaskID = taskID
		d.RunningScript = scriptName
	}
	snapshot := m.listLocked()
	m.mu.Unlock()
	if m.onChange != nil {
		m.onChange(snapshot)
	}
}

func (m *Manager) Get(id string) (*protocol.Device, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	d, ok := m.devices[id]
	if !ok {
		return nil, false
	}
	cp := *d
	return &cp, true
}

func (m *Manager) List() []protocol.Device {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.listLocked()
}

func (m *Manager) listLocked() []protocol.Device {
	out := make([]protocol.Device, 0, len(m.devices))
	for _, d := range m.devices {
		out = append(out, *d)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Online != out[j].Online {
			return out[i].Online
		}
		if out[i].DeviceNo != out[j].DeviceNo {
			if out[i].DeviceNo == 0 {
				return false
			}
			if out[j].DeviceNo == 0 {
				return true
			}
			return out[i].DeviceNo < out[j].DeviceNo
		}
		return out[i].ID < out[j].ID
	})
	return out
}

func (m *Manager) Screenshot(ctx context.Context, deviceID string, displayID int) ([]byte, string, error) {
	d, drv, err := m.driverFor(deviceID)
	if err != nil {
		return nil, "", err
	}
	return drv.Screenshot(ctx, d, displayID)
}

func (m *Manager) SendInput(ctx context.Context, deviceID string, in protocol.NormalizedInput) error {
	d, drv, err := m.driverFor(deviceID)
	if err != nil {
		return err
	}
	return drv.SendInput(ctx, d, in)
}

func (m *Manager) QuickAction(ctx context.Context, deviceID, action string, params map[string]any) error {
	d, drv, err := m.driverFor(deviceID)
	if err != nil {
		return err
	}
	return drv.QuickAction(ctx, d, action, params)
}

func (m *Manager) ListPackages(ctx context.Context, deviceID string, includeSystem bool) ([]protocol.AppPackage, error) {
	d, drv, err := m.driverFor(deviceID)
	if err != nil {
		return nil, err
	}
	ad, ok := drv.(AppDriver)
	if !ok {
		return nil, fmt.Errorf("platform %s does not support app listing", d.Platform)
	}
	return ad.ListPackages(ctx, d, includeSystem)
}

func (m *Manager) AppAction(ctx context.Context, deviceID, action, pkg string) (string, error) {
	d, drv, err := m.driverFor(deviceID)
	if err != nil {
		return "", err
	}
	ad, ok := drv.(AppDriver)
	if !ok {
		return "", fmt.Errorf("platform %s does not support app actions", d.Platform)
	}
	return ad.AppAction(ctx, d, action, pkg)
}

func (m *Manager) RunShell(ctx context.Context, deviceID, command string) (string, error) {
	d, drv, err := m.driverFor(deviceID)
	if err != nil {
		return "", err
	}
	return drv.RunShell(ctx, d, command)
}

func (m *Manager) ListFiles(ctx context.Context, deviceID, dir string) ([]protocol.FileEntry, error) {
	d, drv, err := m.driverFor(deviceID)
	if err != nil {
		return nil, err
	}
	fd, ok := drv.(FileDriver)
	if !ok {
		return nil, fmt.Errorf("platform %s does not support file browsing", d.Platform)
	}
	return fd.ListFiles(ctx, d, dir)
}

func (m *Manager) PushFile(ctx context.Context, deviceID, localPath, remotePath string) error {
	d, drv, err := m.driverFor(deviceID)
	if err != nil {
		return err
	}
	fd, ok := drv.(FileDriver)
	if !ok {
		return fmt.Errorf("platform %s does not support file push", d.Platform)
	}
	return fd.PushFile(ctx, d, localPath, remotePath)
}

func (m *Manager) PullFile(ctx context.Context, deviceID, remotePath, localPath string) error {
	d, drv, err := m.driverFor(deviceID)
	if err != nil {
		return err
	}
	fd, ok := drv.(FileDriver)
	if !ok {
		return fmt.Errorf("platform %s does not support file pull", d.Platform)
	}
	return fd.PullFile(ctx, d, remotePath, localPath)
}

func (m *Manager) RemoteFileSHA256(ctx context.Context, deviceID, remotePath string) (int64, string, bool) {
	d, drv, err := m.driverFor(deviceID)
	if err != nil {
		return 0, "", false
	}
	fd, ok := drv.(FileDriver)
	if !ok {
		return 0, "", false
	}
	return fd.RemoteFileSHA256(ctx, d, remotePath)
}

func (m *Manager) StreamFrames(ctx context.Context, deviceID string, displayID, maxWidth, quality, fps int, onFrame func([]byte)) error {
	d, drv, err := m.driverFor(deviceID)
	if err != nil {
		return err
	}
	sd, ok := drv.(StreamDriver)
	if !ok {
		return fmt.Errorf("platform %s does not support frame streaming", d.Platform)
	}
	return sd.StreamFrames(ctx, d, displayID, maxWidth, quality, fps, onFrame)
}

func (m *Manager) OpenH264Stream(ctx context.Context, deviceID string, displayID, maxSide, bitrate, fps int) (io.ReadCloser, error) {
	d, drv, err := m.driverFor(deviceID)
	if err != nil {
		return nil, err
	}
	sd, ok := drv.(StreamDriver)
	if !ok {
		return nil, fmt.Errorf("platform %s does not support H.264 streaming", d.Platform)
	}
	return sd.OpenH264Stream(ctx, d, displayID, maxSide, bitrate, fps)
}

func (m *Manager) OpenAudioStream(ctx context.Context, deviceID string) (io.ReadCloser, error) {
	d, drv, err := m.driverFor(deviceID)
	if err != nil {
		return nil, err
	}
	sd, ok := drv.(StreamDriver)
	if !ok {
		return nil, fmt.Errorf("platform %s does not support audio streaming", d.Platform)
	}
	return sd.OpenAudioStream(ctx, d)
}

func (m *Manager) DeployAndRun(ctx context.Context, deviceID, pkgPath, scriptID string, params map[string]any, onLog func(level, line string)) (int, error) {
	d, drv, err := m.driverFor(deviceID)
	if err != nil {
		return -1, err
	}
	sd, ok := drv.(ScriptDriver)
	if !ok {
		return -1, fmt.Errorf("platform %s does not support scripts", d.Platform)
	}
	return sd.DeployAndRun(ctx, d, pkgPath, scriptID, params, onLog)
}

func (m *Manager) StopScript(ctx context.Context, deviceID string) error {
	d, drv, err := m.driverFor(deviceID)
	if err != nil {
		return err
	}
	sd, ok := drv.(ScriptDriver)
	if !ok {
		return fmt.Errorf("platform %s does not support stopping scripts", d.Platform)
	}
	return sd.StopScript(ctx, d)
}

func (m *Manager) CreateVDisplay(ctx context.Context, deviceID string, width, height, dpi int, appBundle string) (*protocol.DisplayInfo, error) {
	d, drv, err := m.driverFor(deviceID)
	if err != nil {
		return nil, err
	}
	vd, ok := drv.(VDisplayDriver)
	if !ok {
		return nil, fmt.Errorf("platform %s does not support virtual displays", d.Platform)
	}
	return vd.CreateVDisplay(ctx, d, width, height, dpi, appBundle)
}

func (m *Manager) DestroyVDisplay(ctx context.Context, deviceID string, displayID int) error {
	d, drv, err := m.driverFor(deviceID)
	if err != nil {
		return err
	}
	vd, ok := drv.(VDisplayDriver)
	if !ok {
		return fmt.Errorf("platform %s does not support virtual displays", d.Platform)
	}
	return vd.DestroyVDisplay(ctx, d, displayID)
}

// RefreshDeviceDisplays 主动刷新单台设备的屏幕列表（物理屏 + 虚拟屏）。
// 待机/FRP 设备不会被周期性探活（Refresh 会跳过 isPassiveRemote），因此创建或销毁虚拟屏后
// 必须显式调用本方法，否则 device.Displays 永远只有物理屏，前端看不到新增的"虚屏"标签页。
func (m *Manager) RefreshDeviceDisplays(ctx context.Context, deviceID string) {
	st, err := m.adb.AgentStatus(ctx, deviceID)
	if err != nil || st == nil || !st.OK {
		log.Printf("[vdisplay] %s refresh displays failed: %v", deviceID, err)
		return
	}
	m.mu.Lock()
	dev := m.devices[deviceID]
	if dev == nil || dev.Platform != protocol.PlatformAndroid {
		m.mu.Unlock()
		return
	}
	changed := false
	if len(st.Displays) > 0 && displaysSignature(dev.Displays) != displaysSignature(st.Displays) {
		dev.Displays = st.Displays
		changed = true
	}
	if st.Width > 0 && st.Height > 0 && (dev.Width != st.Width || dev.Height != st.Height) {
		dev.Width, dev.Height = st.Width, st.Height
		changed = true
	}
	if !changed {
		m.mu.Unlock()
		return
	}
	cp := *dev
	if m.store != nil {
		_ = m.store.UpsertDevice(cp)
	}
	delta := m.computeDeltaLocked()
	snapshot := m.listLocked()
	m.mu.Unlock()
	m.emitUpdates(snapshot, delta)
	log.Printf("[vdisplay] %s displays refreshed: %d 个屏幕", deviceID, len(cp.Displays))
}

func (m *Manager) ProvisionDevice(ctx context.Context, deviceID string, opts adb.ProvisionOptions) adb.ProvisionResult {
	d, drv, err := m.driverFor(deviceID)
	if err != nil {
		return adb.ProvisionResult{
			DeviceID: deviceID,
			OK:       false,
			Steps:    []adb.ProvisionStepResult{{Name: "查找设备", OK: false, Detail: err.Error()}},
		}
	}
	pd, ok := drv.(ProvisionDriver)
	if !ok {
		return adb.ProvisionResult{
			DeviceID: deviceID,
			OK:       false,
			Steps:    []adb.ProvisionStepResult{{Name: "驱动能力检查", OK: false, Detail: fmt.Sprintf("平台 %s 不支持烧录", d.Platform)}},
		}
	}
	return pd.Provision(ctx, d, opts)
}

func (m *Manager) DeviceAgentHostPort(deviceID string) (string, int, bool) {
	d, drv, err := m.driverFor(deviceID)
	if err != nil {
		return "", 0, false
	}
	cd, ok := drv.(CloudBindDriver)
	if !ok {
		return "", 0, false
	}
	base, defPort := cd.AgentHostPort(d)
	return base, defPort, base != ""
}

func (m *Manager) DistributeText(ctx context.Context, items []protocol.TextDistributeItem, mode, savePath string) map[string]string {
	errs := map[string]string{}
	var mu sync.Mutex
	var wg sync.WaitGroup
	for _, it := range items {
		wg.Add(1)
		go func(item protocol.TextDistributeItem) {
			defer wg.Done()
			var err error
			if mode == "file" {
				d, drv, derr := m.driverFor(item.DeviceID)
				if derr != nil {
					err = derr
				} else if cd, ok := drv.(CloudBindDriver); ok {
					err = cd.WriteRemoteText(ctx, d, savePath, item.Text)
				} else {
					err = fmt.Errorf("platform %s does not support writing remote text", d.Platform)
				}
			} else {
				err = m.SendInput(ctx, item.DeviceID, protocol.NormalizedInput{Action: "text", Text: item.Text})
			}
			if err != nil {
				mu.Lock()
				errs[item.DeviceID] = err.Error()
				mu.Unlock()
			}
		}(it)
	}
	wg.Wait()
	return errs
}

// ScanLAN scans an IPv4 range concurrently for Android agov-agent (18821), iOS AGScript (8820), or Network ADB (5555).
func (m *Manager) ScanLAN(ctx context.Context, startIP, endIP string, port int) ([]protocol.ScanDeviceResult, error) {
	sIP := net.ParseIP(strings.TrimSpace(startIP)).To4()
	eIP := net.ParseIP(strings.TrimSpace(endIP)).To4()
	if sIP == nil || eIP == nil {
		return nil, errors.New("invalid IPv4 address")
	}
	start := binary.BigEndian.Uint32(sIP)
	end := binary.BigEndian.Uint32(eIP)
	if end < start {
		start, end = end, start
	}
	if end-start > 255 {
		end = start + 255
	}
	if port <= 0 {
		port = 18821
	}

	var results []protocol.ScanDeviceResult
	var mu sync.Mutex
	sem := make(chan struct{}, 32)
	var wg sync.WaitGroup
	cli := &http.Client{Timeout: 650 * time.Millisecond}

	for cur := start; cur <= end; cur++ {
		if ctx.Err() != nil {
			break
		}
		var ipBytes [4]byte
		binary.BigEndian.PutUint32(ipBytes[:], cur)
		ipStr := net.IP(ipBytes[:]).String()

		wg.Add(1)
		sem <- struct{}{}
		go func(ip string) {
			defer wg.Done()
			defer func() { <-sem }()
			addr := fmt.Sprintf("%s:%d", ip, port)
			conn, err := net.DialTimeout("tcp", addr, 450*time.Millisecond)
			if err != nil {
				return
			}
			_ = conn.Close()

			plat := "android"
			model := fmt.Sprintf("LAN %s:%d", ip, port)
			if port == 8820 {
				plat = "ios"
				model = "iPhone (AGScript)"
			} else if port == 5555 {
				plat = "adb"
				model = "Android 网络 ADB"
			} else {
				if resp, err := cli.Get("http://" + addr + "/v1/status"); err == nil {
					resp.Body.Close()
					if resp.StatusCode == 200 {
						model = "Android (AGOV Agent v4)"
					}
				}
			}
			mu.Lock()
			results = append(results, protocol.ScanDeviceResult{
				IP:       ip,
				Port:     port,
				Platform: plat,
				Model:    model,
				Online:   true,
			})
			mu.Unlock()
		}(ipStr)
	}
	wg.Wait()
	sort.Slice(results, func(i, j int) bool { return results[i].IP < results[j].IP })
	return results, nil
}

// AttachRemoteDevice registers or updates a remote Android/iOS device (via FRP, Cloud STCP, IPv6 or IPv4)
// so it immediately appears on the device wall and can be controlled seamlessly.
func (m *Manager) AttachRemoteDevice(ctx context.Context, devID, name, platform, baseURL string, mode protocol.TransportMode) *protocol.Device {
	devID = strings.TrimSpace(devID)
	baseURL = strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if devID == "" || baseURL == "" {
		return nil
	}
	if !strings.HasPrefix(baseURL, "http://") && !strings.HasPrefix(baseURL, "https://") {
		baseURL = "http://" + baseURL
	}
	plat := protocol.PlatformAndroid
	if strings.EqualFold(platform, "ios") {
		plat = protocol.PlatformIOS
	}
	if name == "" {
		name = devID
	}

	m.mu.Lock()
	existing := m.devices[devID]
	var dev protocol.Device
	// 记录切换前的端点，用于判断是否需要递增 EndpointEpoch 并让输入层重建连接。
	// 端点变化期间先标记 inputReady=false，等 /v1/status 探测成功后恢复。
	prevBase := ""
	if existing != nil {
		prevBase = existing.LanIP
		if plat == protocol.PlatformIOS {
			prevBase = existing.Endpoint
		}
	}
	if existing != nil {
		dev = *existing
	} else {
		dev = protocol.Device{
			ID:       devID,
			Platform: plat,
			GroupID:  "default",
			Model:    name,
			Alias:    name,
			Width:    1080,
			Height:   2400,
			Displays: []protocol.DisplayInfo{{DisplayID: 0, Name: "物理主屏", Width: 1080, Height: 2400}},
		}
		if plat == protocol.PlatformIOS {
			dev.Width = 1170
			dev.Height = 2532
			dev.Displays = []protocol.DisplayInfo{{DisplayID: 0, Name: "物理主屏", Width: 1170, Height: 2532}}
		}
	}
	dev.Transport = mode
	dev.Online = true
	dev.LastSeen = time.Now().UTC()
	dev.LastError = ""
	if plat == protocol.PlatformIOS {
		dev.Endpoint = baseURL
	} else {
		if dev.Endpoint == "" {
			dev.Endpoint = devID
		}
		dev.LanIP = baseURL
		m.adb.SetAgentEndpoint(dev.Endpoint, baseURL)
	}
	// 端点从 A 切到 B（如 FRP 隧道重建、IPv6 地址变化）时递增 epoch 并让输入层重建连接。
	// 首次登记（prevBase 为空）不递增，避免把正常上线当成切换。
	if prevBase != "" && prevBase != baseURL {
		dev.EndpointEpoch++
		// 新端点尚未验证前先禁止输入，由下面的异步探测恢复。
		dev.InputReady = false
		dev.TransportState = "switching"
	}
	cp := dev
	m.devices[devID] = &cp
	_ = m.store.UpsertDevice(cp)
	delta := m.computeDeltaLocked()
	snapshot := m.listLocked()
	m.mu.Unlock()

	m.emitUpdates(snapshot, delta)
	// Trigger an async probe to populate real battery / resolution / displays immediately.
	go func() {
		pctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		_ = m.Refresh(pctx)
		cancel()
		if plat != protocol.PlatformAndroid {
			return
		}
		// 端点切换后轮询探测 /v1/status（最多 12 秒）：
		// FRP 隧道建立、XTCP 回落 STCP 都需要时间，单次探测太早会误判为不可用，
		// 导致 inputReady 永久停留在 false。探测成功后再放行输入。
		probeCtx, probeCancel := context.WithTimeout(context.Background(), 12*time.Second)
		defer probeCancel()
		for attempt := 0; attempt < 24; attempt++ {
			if st, err := m.adb.AgentStatus(probeCtx, dev.Endpoint); err == nil && st.OK {
				m.SetDeviceInputState(devID, true, "ready", "")
				return
			}
			select {
			case <-probeCtx.Done():
				m.SetDeviceInputState(devID, false, "reconnecting", "")
				return
			case <-time.After(500 * time.Millisecond):
			}
		}
		m.SetDeviceInputState(devID, false, "reconnecting", "")
	}()
	return &cp
}

// SetDeviceTransportMode 更新设备当前 FRP 穿透模式（xtcp / stcp / xtcp+stcp / ipv6），
// 仅用于界面展示"直连/中继"状态；不涉及输入可用性（输入可用性用 SetDeviceInputState）。
func (m *Manager) SetDeviceTransportMode(deviceID, mode string) {
	if mode == "" {
		return
	}
	m.mu.Lock()
	dev := m.devices[deviceID]
	if dev == nil || dev.TransportMode == mode {
		m.mu.Unlock()
		return
	}
	dev.TransportMode = mode
	cp := *dev
	if m.store != nil {
		_ = m.store.UpsertDevice(cp)
	}
	delta := m.computeDeltaLocked()
	snapshot := m.listLocked()
	m.mu.Unlock()
	m.emitUpdates(snapshot, delta)
}

// SetDeviceInputState 更新设备输入通道状态并广播给前端。
// FRP 切换/重连/降级时调用：ready=true 表示触控可用；ready=false 时前端应显示
// 「通道切换中」遮罩并暂停向该设备发送输入事件。
func (m *Manager) SetDeviceInputState(deviceID string, ready bool, state, mode string) {
	m.mu.Lock()
	dev := m.devices[deviceID]
	if dev == nil {
		m.mu.Unlock()
		return
	}
	changed := dev.InputReady != ready ||
		(state != "" && dev.TransportState != state) ||
		(mode != "" && dev.TransportMode != mode)
	if !changed {
		m.mu.Unlock()
		return
	}
	dev.InputReady = ready
	if state != "" {
		dev.TransportState = state
	}
	if mode != "" {
		dev.TransportMode = mode
	}
	cp := *dev
	if m.store != nil {
		_ = m.store.UpsertDevice(cp)
	}
	delta := m.computeDeltaLocked()
	snapshot := m.listLocked()
	m.mu.Unlock()
	m.emitUpdates(snapshot, delta)
	// 观测日志：输入通道状态变化（ready/reconnecting）与原因，便于对照断线时间线。
	log.Printf("[input-state] %s ready=%t state=%s mode=%s", deviceID, ready, state, mode)

	// 自愈：进入不可用状态后后台重试探测一段时间（最多 10 次 × 3 秒），
	// 避免一次瞬时探测失败导致 inputReady 永久卡在 false（遮罩常驻但通道其实已恢复）。
	if !ready {
		go func() {
			for attempt := 0; attempt < 10; attempt++ {
				time.Sleep(3 * time.Second)
				m.mu.RLock()
				d := m.devices[deviceID]
				stillBad := d != nil && d.Online && !d.InputReady && d.Platform == protocol.PlatformAndroid
				serial := ""
				if d != nil {
					serial = d.Endpoint
				}
				m.mu.RUnlock()
				if !stillBad || serial == "" {
					return
				}
				ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
				_, err := m.adb.AgentStatus(ctx, serial)
				cancel()
				if err == nil {
					m.SetDeviceInputState(deviceID, true, "ready", "")
					return
				}
			}
		}()
	}
}

// BindDeviceToCloud pushes cloud server URL + deviceToken to a connected phone so it can reconnect remotely.
func (m *Manager) BindDeviceToCloud(ctx context.Context, deviceID, serverURL, deviceToken string) error {
	dev, drv, err := m.driverFor(deviceID)
	if err != nil {
		return err
	}
	cd, ok := drv.(CloudBindDriver)
	if !ok {
		return fmt.Errorf("platform %s does not support cloud binding", dev.Platform)
	}
	name := dev.Alias
	if name == "" {
		name = dev.Model
	}
	return cd.BindCloud(ctx, dev, serverURL, deviceToken, name)
}

// RequestH264Keyframe forwards a PLI keyframe request to devices implementing H264ControlDriver.
// RequestH264Keyframe 通过鸭子类型 H264ControlDriver 向设备请求立即补发 IDR 关键帧。
func (m *Manager) RequestH264Keyframe(ctx context.Context, deviceID string, displayID int) error {
	dev, drv, err := m.driverFor(deviceID)
	if err != nil {
		return err
	}
	ctrl, ok := drv.(H264ControlDriver)
	if !ok {
		return nil
	}
	return ctrl.RequestH264Keyframe(ctx, dev, displayID)
}

// AdjustH264Bitrate forwards an adaptive bitrate (ABR) adjustment to devices implementing H264ControlDriver.
// AdjustH264Bitrate 通过鸭子类型 H264ControlDriver 向设备下发动态码率（ABR）调节。
func (m *Manager) AdjustH264Bitrate(ctx context.Context, deviceID string, displayID, size, bitrate, fps int) error {
	dev, drv, err := m.driverFor(deviceID)
	if err != nil {
		return err
	}
	ctrl, ok := drv.(H264ControlDriver)
	if !ok {
		return nil
	}
	return ctrl.AdjustH264Bitrate(ctx, dev, displayID, size, bitrate, fps)
}

// SendBinaryTouch delivers a 16-byte binary touch frame via RealtimeTouchDriver, falling back to SendInput for other platforms.
// SendBinaryTouch 优先通过鸭子类型 RealtimeTouchDriver 发送 16 字节二进制触控帧；未实现该接口的平台（如 iOS）自动回落 SendInput。
func (m *Manager) SendBinaryTouch(ctx context.Context, deviceID string, pkt []byte) error {
	dev, drv, err := m.driverFor(deviceID)
	if err != nil {
		return err
	}
	if rt, ok := drv.(RealtimeTouchDriver); ok {
		return rt.SendBinaryTouch(ctx, dev, pkt)
	}
	if len(pkt) < adb.TouchPacketSize {
		return nil
	}
	// Generic fallback for platforms without binary touch WS (e.g. iOS WDA).
	if pkt[0] == adb.TouchActionTap {
		displayID := int(uint16(pkt[2])<<8 | uint16(pkt[3]))
		xNorm := float64(uint16(pkt[4])<<8|uint16(pkt[5])) / 65535.0
		yNorm := float64(uint16(pkt[6])<<8|uint16(pkt[7])) / 65535.0
		return drv.SendInput(ctx, dev, protocol.NormalizedInput{
			Action: "tap", DisplayID: displayID, X: xNorm, Y: yNorm,
		})
	}
	return nil
}
