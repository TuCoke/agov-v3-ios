package transport

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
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
	store      *storage.Store
	adb        *adb.Service
	ios        *ios.Service
	mu         sync.RWMutex
	devices    map[string]*protocol.Device
	missCounts map[string]int // consecutive misses before marking offline (debounce)
	onChange   func([]protocol.Device)
}

func NewManager(st *storage.Store, onChange func([]protocol.Device)) *Manager {
	m := &Manager{
		store:      st,
		adb:        adb.NewService(),
		ios:        ios.NewService(),
		devices:    make(map[string]*protocol.Device),
		missCounts: make(map[string]int),
		onChange:   onChange,
	}
	// Seed from persisted SQLite devices (initially marked offline until probed)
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
	return m
}

func (m *Manager) ADB() *adb.Service { return m.adb }
func (m *Manager) IOS() *ios.Service { return m.ios }

func (m *Manager) StartLoop(ctx context.Context) {
	go func() {
		_ = m.Refresh(ctx)
		ticker := time.NewTicker(4 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				_ = m.Refresh(ctx)
			}
		}
	}()
}

func (m *Manager) Refresh(ctx context.Context) error {
	foundAndroid, _ := m.adb.Discover(ctx)
	onlineAndroid := make(map[string]protocol.Device, len(foundAndroid))
	for _, d := range foundAndroid {
		onlineAndroid[d.ID] = d
	}

	// Probe known iOS devices concurrently
	m.mu.RLock()
	var iosTargets []*protocol.Device
	for _, d := range m.devices {
		if d.Platform == protocol.PlatformIOS {
			cp := *d
			iosTargets = append(iosTargets, &cp)
		}
	}
	m.mu.RUnlock()

	type iosProbeResult struct {
		id  string
		st  *ios.StatusResp
		err error
	}
	resCh := make(chan iosProbeResult, len(iosTargets))
	for _, d := range iosTargets {
		go func(dev *protocol.Device) {
			st, err := m.ios.Probe(ctx, dev.Endpoint, dev.Token)
			resCh <- iosProbeResult{id: dev.ID, st: st, err: err}
		}(d)
	}
	iosStatus := map[string]iosProbeResult{}
	for range iosTargets {
		r := <-resCh
		iosStatus[r.id] = r
	}

	m.mu.Lock()
	// Update Android devices
	for id, existing := range m.devices {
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
				// USB temporarily missing? First check LAN agov-agent; otherwise debounce 3 ticks before offline!
				if lanURL := m.adb.GetAgentLAN(id); lanURL != "" {
					if st, err := m.adb.ProbeLANAgent(ctx, lanURL); err == nil && st.OK {
						m.missCounts[id] = 0
						m.adb.ClearUSBForward(id)
						existing.Online = true
						existing.Transport = protocol.TransportLAN
						if st.Battery >= 0 {
							existing.Battery = st.Battery
						}
						if len(st.Displays) > 0 {
							existing.Displays = st.Displays
						}
						existing.LastSeen = time.Now().UTC()
						existing.LastError = ""
						continue
					}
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
	snapshot := m.listLocked()
	m.mu.Unlock()

	if m.onChange != nil {
		m.onChange(snapshot)
	}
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
	d, ok := m.Get(deviceID)
	if !ok {
		return nil, "", fmt.Errorf("device not found: %s", deviceID)
	}
	if d.Platform == protocol.PlatformAndroid {
		return m.adb.Screenshot(ctx, d.Endpoint, displayID)
	}
	return m.ios.Screenshot(ctx, d.Endpoint, d.Token, displayID)
}

func (m *Manager) SendInput(ctx context.Context, deviceID string, in protocol.NormalizedInput) error {
	d, ok := m.Get(deviceID)
	if !ok {
		return fmt.Errorf("device not found: %s", deviceID)
	}
	if d.Platform == protocol.PlatformAndroid {
		return m.adb.SendInput(ctx, d.Endpoint, d.Width, d.Height, in)
	}
	return m.ios.SendInput(ctx, d.Endpoint, d.Token, in)
}

func (m *Manager) QuickAction(ctx context.Context, deviceID, action string, params map[string]any) error {
	d, ok := m.Get(deviceID)
	if !ok {
		return fmt.Errorf("device not found: %s", deviceID)
	}
	if d.Platform == protocol.PlatformAndroid {
		return m.adb.QuickAction(ctx, d.Endpoint, action, params)
	}
	return fmt.Errorf("quick action %q is currently supported on Android devices", action)
}

func (m *Manager) ListPackages(ctx context.Context, deviceID string, includeSystem bool) ([]protocol.AppPackage, error) {
	d, ok := m.Get(deviceID)
	if !ok {
		return nil, fmt.Errorf("device not found: %s", deviceID)
	}
	if d.Platform == protocol.PlatformIOS {
		return m.ios.ListPackages(ctx, d.Endpoint, d.Token, includeSystem)
	}
	return m.adb.ListPackages(ctx, d.Endpoint, includeSystem)
}

func (m *Manager) AppAction(ctx context.Context, deviceID, action, pkg string) (string, error) {
	d, ok := m.Get(deviceID)
	if !ok {
		return "", fmt.Errorf("device not found: %s", deviceID)
	}
	if d.Platform == protocol.PlatformIOS {
		return m.ios.AppAction(ctx, d.Endpoint, d.Token, action, pkg, 0)
	}
	return m.adb.AppAction(ctx, d.Endpoint, action, pkg)
}

func (m *Manager) RunShell(ctx context.Context, deviceID, command string) (string, error) {
	d, ok := m.Get(deviceID)
	if !ok {
		return "", fmt.Errorf("device not found: %s", deviceID)
	}
	if d.Platform == protocol.PlatformIOS {
		return m.ios.RunShell(ctx, d.Endpoint, d.Token, command)
	}
	return m.adb.RunShell(ctx, d.Endpoint, command)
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
				d, ok := m.Get(item.DeviceID)
				if !ok {
					err = errors.New("device not found")
				} else if d.Platform == protocol.PlatformIOS {
					err = m.ios.WriteRemoteTextFile(ctx, d.Endpoint, d.Token, savePath, item.Text)
				} else {
					err = m.adb.WriteRemoteTextFile(ctx, d.Endpoint, savePath, item.Text)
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
