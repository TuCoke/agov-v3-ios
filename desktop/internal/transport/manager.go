package transport

import (
	"context"
	"errors"
	"fmt"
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
