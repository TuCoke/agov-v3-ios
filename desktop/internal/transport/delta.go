// Package transport implements incremental device delta notifications,
// passive standby registration for multi-thousand remote fleets, and dynamic endpoint binding.
// 本文件实现设备状态 Delta 增量推送、数千台异地设备待机批量上墙（0 隧道）与按需端点动态绑定。
package transport

import (
	"context"
	"fmt"
	"hash/fnv"
	"log"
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
// 注意：inputReady / transportState / transportMode / endpointEpoch 必须纳入摘要，
// 否则输入通道状态变化（切换/重连/恢复）不会触发增量推送，前端会一直停在旧的
// "通道切换中" 遮罩上（表现为画面正常、底部按键可用，但大屏点击被遮罩挡住）。
// displaysSig 也必须纳入：虚拟屏创建/销毁时屏数可能不变（如销毁一个又新建一个），
// 仅靠 displayCnt 无法触发推送，前端会看不到新的"虚屏"标签。
type deviceDigest struct {
	online         bool
	transport      protocol.TransportMode
	battery        int
	model          string
	alias          string
	groupID        string
	width          int
	height         int
	lanIP          string
	endpoint       string
	lastError      string
	displayCnt     int
	displaysSig    uint32
	inputReady     bool
	transportState string
	transportMode  string
	endpointEpoch  int64
}

// displaysSignature 生成屏幕列表的稳定签名，用于检测虚拟屏增删与属性变化。
func displaysSignature(displays []protocol.DisplayInfo) uint32 {
	h := fnv.New32a()
	for _, d := range displays {
		_, _ = h.Write([]byte(fmt.Sprintf("%d|%s|%d|%d|%t|%s;", d.DisplayID, d.Name, d.Width, d.Height, d.Virtual, d.AppBundle)))
	}
	return h.Sum32()
}

func digestOf(d protocol.Device) deviceDigest {
	return deviceDigest{
		online:         d.Online,
		transport:      d.Transport,
		battery:        d.Battery,
		model:          d.Model,
		alias:          d.Alias,
		groupID:        d.GroupID,
		width:          d.Width,
		height:         d.Height,
		lanIP:          d.LanIP,
		endpoint:       d.Endpoint,
		lastError:      d.LastError,
		displayCnt:     len(d.Displays),
		displaysSig:    displaysSignature(d.Displays),
		inputReady:     d.InputReady,
		transportState: d.TransportState,
		transportMode:  d.TransportMode,
		endpointEpoch:  d.EndpointEpoch,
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
		// FRP/云端待机设备在按需隧道拉起前触控不可用；由 SetDeviceEndpoint 探测成功后放行输入。
		// 前端看到 inputReady=false 会显示"通道切换中"遮罩，避免点击石沉大海。
		if plat == protocol.PlatformAndroid && (mode == protocol.TransportFRP || mode == protocol.TransportCloud) {
			dev.InputReady = false
			if dev.TransportState == "" {
				dev.TransportState = "switching"
			}
		}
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
	prev := dev.LanIP
	if dev.Platform == protocol.PlatformIOS {
		prev = dev.Endpoint
		dev.Endpoint = baseURL
	} else {
		if dev.Endpoint == "" {
			dev.Endpoint = dev.ID
		}
		dev.LanIP = baseURL
		m.adb.SetAgentEndpoint(dev.Endpoint, baseURL)
	}
	// FRP 隧道端点变化（XTCP 重建、回落 STCP、本地端口重新分配）：
	// 递增 epoch 并先禁止输入，等异步探测 /v1/status 成功后再放行，
	// 避免前端把点击发进尚未就绪的隧道。
	endpointChanged := prev != "" && prev != baseURL
	if endpointChanged {
		dev.EndpointEpoch++
		dev.InputReady = false
		dev.TransportState = "switching"
	}
	// 需要探测的条件：端点变化，或当前 inputReady=false（例如上次探测失败/重启后待机恢复）。
	// 关键修复：以前只有 endpointChanged 才探测，导致"首次绑定端点前 LanIP 为空"的设备
	// 永远停在 inputReady=false（遮罩常驻），即使 FRP 通道实际已经可用。
	needProbe := dev.Platform == protocol.PlatformAndroid && (endpointChanged || !dev.InputReady)
	cp := *dev
	delta := m.computeDeltaLocked()
	snapshot := m.listLocked()
	m.mu.Unlock()
	m.emitUpdates(snapshot, delta)

	if needProbe {
		go func() {
			// iOS 设备走独立驱动，不需要探测 Android agent。
			if cp.Platform != protocol.PlatformAndroid {
				m.SetDeviceInputState(deviceID, true, "ready", "")
				return
			}
			ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
			defer cancel()
			var lastErr error
			for attempt := 0; attempt < 24; attempt++ {
				st, err := m.adb.AgentStatus(ctx, cp.Endpoint)
				if err != nil {
					lastErr = err
				}
				if err == nil && st.OK {
					m.SetDeviceInputState(deviceID, true, "ready", "")
					return
				}
				select {
				case <-ctx.Done():
					m.SetDeviceInputState(deviceID, false, "reconnecting", "")
					log.Printf("[input-probe] %s endpoint=%s status probe failed: %v", deviceID, cp.Endpoint, lastErr)
					return
				case <-time.After(500 * time.Millisecond):
				}
			}
			m.SetDeviceInputState(deviceID, false, "reconnecting", "")
			log.Printf("[input-probe] %s endpoint=%s status probe failed: %v", deviceID, cp.Endpoint, lastErr)
		}()
	}
	return nil
}

// isPassiveRemote reports whether a device is maintained by passive cloud heartbeat / lazy FRP pool
// and should not be actively HTTP-polled every refresh tick.
// isPassiveRemote 判断设备是否由云端被动心跳与懒加载 FRP 池管理（跳过每轮主动 HTTP 轮询）。
func isPassiveRemote(d *protocol.Device) bool {
	return d != nil && (d.Transport == protocol.TransportFRP || d.Transport == protocol.TransportCloud)
}
