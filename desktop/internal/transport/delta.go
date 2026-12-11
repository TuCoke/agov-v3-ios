// Package transport implements incremental device delta notifications,
// passive standby registration for multi-thousand remote fleets, and dynamic endpoint binding.
// 本文件实现设备状态 Delta 增量推送、数千台异地设备待机批量上墙（0 隧道）与按需端点动态绑定。
package transport

import (
	"fmt"
	"strings"
	"time"

	"autogov.dev/agov-cloud/shared/protocol"
)

// DeviceDelta carries only added, changed, or removed devices since the last broadcast.
// DeviceDelta 仅携带自上次推送以来新增、变更或移除的设备增量，避免千台设备全量 JSON 广播卡死前端。
type DeviceDelta struct {
	Added   []protocol.Device `json:"added,omitempty"`
	Updated []protocol.Device `json:"updated,omitempty"`
	Removed []string          `json:"removed,omitempty"`
}

// Empty reports whether this delta contains no changes.
// Empty 判断本次增量是否为空。
func (d DeviceDelta) Empty() bool {
	return len(d.Added) == 0 && len(d.Updated) == 0 && len(d.Removed) == 0
}

// StandbyRemote describes a remote device synced from the cloud registry before its FRP tunnel is lazily opened.
// StandbyRemote 描述从云端同步的待机异地设备（尚未按需建立 FRP 隧道）。
type StandbyRemote struct {
	DeviceID string
	Name     string
	Platform string
}

// deviceDigest captures UI-relevant fields to suppress redundant broadcasts when nothing changed.
// deviceDigest 记录影响界面的核心字段摘要，状态无变化时直接抑制冗余推送。
type deviceDigest struct {
	online     bool
	transport  protocol.TransportMode
	battery    int
	model      string
	alias      string
	groupID    string
	width      int
	height     int
	lanIP      string
	endpoint   string
	lastError  string
	displayCnt int
}

func digestOf(d protocol.Device) deviceDigest {
	return deviceDigest{
		online:     d.Online,
		transport:  d.Transport,
		battery:    d.Battery,
		model:      d.Model,
		alias:      d.Alias,
		groupID:    d.GroupID,
		width:      d.Width,
		height:     d.Height,
		lanIP:      d.LanIP,
		endpoint:   d.Endpoint,
		lastError:  d.LastError,
		displayCnt: len(d.Displays),
	}
}

// SetDeltaCallback registers a handler that receives incremental device updates instead of full-list snapshots.
// SetDeltaCallback 注册增量设备事件回调，替代全量列表广播。
func (m *Manager) SetDeltaCallback(fn func(DeviceDelta)) {
	m.mu.Lock()
	m.onDelta = fn
	m.mu.Unlock()
}

// computeDeltaLocked diffs m.devices against m.lastEmitted and updates m.lastEmitted.
// Must be called with m.mu held.
// computeDeltaLocked 计算当前设备表与上次广播摘要之间的增量并更新缓存（需在持有 m.mu 锁时调用）。
func (m *Manager) computeDeltaLocked() DeviceDelta {
	if m.lastEmitted == nil {
		m.lastEmitted = make(map[string]deviceDigest, len(m.devices))
	}
	var delta DeviceDelta
	for id, d := range m.devices {
		dig := digestOf(*d)
		prev, existed := m.lastEmitted[id]
		if !existed {
			delta.Added = append(delta.Added, *d)
			m.lastEmitted[id] = dig
		} else if prev != dig {
			delta.Updated = append(delta.Updated, *d)
			m.lastEmitted[id] = dig
		}
	}
	for id := range m.lastEmitted {
		if _, still := m.devices[id]; !still {
			delta.Removed = append(delta.Removed, id)
			delete(m.lastEmitted, id)
		}
	}
	return delta
}

func (m *Manager) emitUpdates(snapshot []protocol.Device, delta DeviceDelta) {
	if m.onDelta != nil {
		if !delta.Empty() {
			m.onDelta(delta)
		}
		return
	}
	if m.onChange != nil && !delta.Empty() {
		m.onChange(snapshot)
	}
}

// AttachStandbyRemoteDevices registers remote FRP/Cloud devices in batch with 0 open tunnels
// so thousands of remote phones appear immediately on the wall and open tunnels lazily on demand.
// AttachStandbyRemoteDevices 批量登记待机异地设备（0 隧道、无探活风暴），使数千台异地手机瞬间上墙并按需懒加载隧道。
func (m *Manager) AttachStandbyRemoteDevices(remotes []StandbyRemote, mode protocol.TransportMode) int {
	now := time.Now().UTC()
	m.mu.Lock()
	count := 0
	for _, r := range remotes {
		devID := strings.TrimSpace(r.DeviceID)
		if devID == "" {
			continue
		}
		plat := protocol.PlatformAndroid
		if strings.EqualFold(r.Platform, "ios") {
			plat = protocol.PlatformIOS
		}
		name := strings.TrimSpace(r.Name)
		if name == "" {
			name = devID
		}
		existing := m.devices[devID]
		var dev protocol.Device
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
		dev.LastSeen = now
		dev.LastError = ""
		if plat == protocol.PlatformAndroid && dev.Endpoint == "" {
			dev.Endpoint = devID
		}
		cp := dev
		m.devices[devID] = &cp
		count++
	}
	delta := m.computeDeltaLocked()
	snapshot := m.listLocked()
	m.mu.Unlock()

	m.emitUpdates(snapshot, delta)
	return count
}

// SetDeviceEndpoint updates the active HTTP endpoint for a device after its lazy FRP tunnel is acquired.
// SetDeviceEndpoint 在懒加载 FRP 隧道建立后动态绑定设备的本地代理端点。
func (m *Manager) SetDeviceEndpoint(deviceID, baseURL string) error {
	baseURL = strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if baseURL == "" {
		return fmt.Errorf("empty endpoint for %s", deviceID)
	}
	if !strings.HasPrefix(baseURL, "http://") && !strings.HasPrefix(baseURL, "https://") {
		baseURL = "http://" + baseURL
	}
	m.mu.Lock()
	dev, ok := m.devices[deviceID]
	if !ok {
		m.mu.Unlock()
		return fmt.Errorf("device not found: %s", deviceID)
	}
	if dev.Platform == protocol.PlatformIOS {
		dev.Endpoint = baseURL
	} else {
		if dev.Endpoint == "" {
			dev.Endpoint = dev.ID
		}
		dev.LanIP = baseURL
		m.adb.SetAgentEndpoint(dev.Endpoint, baseURL)
	}
	m.mu.Unlock()
	return nil
}

// isPassiveRemote reports whether a device is maintained by passive cloud heartbeat / lazy FRP pool
// and should not be actively HTTP-polled every refresh tick.
// isPassiveRemote 判断设备是否由云端被动心跳与懒加载 FRP 池管理（跳过每轮主动 HTTP 轮询）。
func isPassiveRemote(d *protocol.Device) bool {
	return d != nil && (d.Transport == protocol.TransportFRP || d.Transport == protocol.TransportCloud)
}
