// Package app implements automatic discovery of new remote phones registered on frps
// (via frps Admin API /api/proxy/xtcp + local known-device sync + incremental manual add),
// so brand-new phones not yet in SQLite appear on the wall automatically with zero manual API calls.
// 本文件实现直连 FRP 模式下的异地新手机全自动发现：
// 1) 定时通过 frps Admin API (/api/proxy/xtcp) 自动发现新扫码上线的手机并上墙；
// 2) 自动将本地已知设备纳入 FRP 懒加载池，拔线无缝切换；
// 3) 提供 POST /api/frp/direct/add 增量添加入口供 UI 兜底。
package app

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net"
	"net/http"
	"strings"
	"time"

	"autogov.dev/agov-cloud/desktop/internal/transport/frp"
)

// StartFRPAutoDiscovery runs a background loop that keeps direct-FRP devices synchronized
// with both locally known devices and online XTCP proxies reported by frps.
// StartFRPAutoDiscovery 启动后台自动发现协程，持续同步本地已知设备与 frps 上的新上线 XTCP 设备。
func (s *Server) StartFRPAutoDiscovery(ctx context.Context) {
	go func() {
		// Run an immediate sync right after startup, then every 15 seconds.
		// 启动后立即同步一次，随后每 15 秒增量发现新上线手机。
		s.syncDirectFRPFromPreset(ctx)
		tk := time.NewTicker(15 * time.Second)
		defer tk.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-tk.C:
				s.syncDirectFRPFromPreset(ctx)
			}
		}
	}()
}

// syncDirectFRPFromPreset merges persisted direct-FRP devices, locally known devices,
// and any newly discovered online XTCP proxies from frps Admin API.
// syncDirectFRPFromPreset 合并已保存的直连设备、本地已知设备以及 frps 管理接口发现的全新在线设备。
func (s *Server) syncDirectFRPFromPreset(ctx context.Context) {
	preset := s.loadAPKPreset()
	if preset.FRPSAddr == "" || preset.FRPSToken == "" {
		return
	}
	userID := preset.UserID
	if userID == "" {
		userID = "direct"
	}
	relaySecret := preset.RelaySecret
	if relaySecret == "" {
		relaySecret = preset.FRPSToken
	}
	pol := string(frp.PolicyXTCPOnly)
	if preset.AllowRelay {
		pol = string(frp.PolicyXTCPFallbackSTCP)
	}

	// Load existing persisted direct config if present.
	cfg := directFRPConfig{
		FRPSAddr:    preset.FRPSAddr,
		FRPSToken:   preset.FRPSToken,
		RelaySecret: relaySecret,
		UserID:      userID,
		Policy:      pol,
	}
	if s.Store != nil {
		if cfgs, err := s.Store.GetAllConfigs(); err == nil {
			if raw := cfgs["frpDirectConfig"]; raw != "" {
				var saved directFRPConfig
				if json.Unmarshal([]byte(raw), &saved) == nil && len(saved.Devices) > 0 {
					cfg.Devices = saved.Devices
				}
			}
		}
	}

	seen := make(map[string]struct{}, len(cfg.Devices))
	for _, d := range cfg.Devices {
		if id := strings.TrimSpace(d.DeviceID); id != "" {
			seen[id] = struct{}{}
		}
	}
	addedNew := false

	// 1. Include locally known devices so previously USB/LAN-attached phones seamlessly work over FRP when unplugged.
	// 1. 自动纳入本地已知设备，曾经插线或局域网扫过的手机换网/拔线后无需重新配置即可走 FRP。
	for _, dev := range s.Transport.List() {
		if dev.ID == "" || strings.Contains(dev.ID, ":") {
			continue
		}
		if _, ok := seen[dev.ID]; ok {
			continue
		}
		seen[dev.ID] = struct{}{}
		name := dev.Alias
		if name == "" {
			name = dev.Model
		}
		if name == "" {
			name = dev.ID
		}
		cfg.Devices = append(cfg.Devices, directFRPDeviceSpec{
			DeviceID: dev.ID,
			Name:     name,
			Platform: string(dev.Platform),
		})
		addedNew = true
	}

	// 2. Discover brand-new remote phones directly from frps Admin API (default port 7500) if reachable.
	// 2. 尝试通过 frps 管理接口（默认 7500 端口）自动发现全新扫码上线的异地手机。
	for _, devID := range discoverOnlineFRPSDevices(ctx, preset.FRPSAddr, userID, preset.FRPSToken) {
		if _, ok := seen[devID]; ok {
			continue
		}
		seen[devID] = struct{}{}
		cfg.Devices = append(cfg.Devices, directFRPDeviceSpec{
			DeviceID: devID,
			Name:     devID,
			Platform: "android",
		})
		addedNew = true
		log.Printf("[frp-discovery] auto-discovered new online phone from frps: %s", devID)
	}

	if len(cfg.Devices) == 0 {
		return
	}
	// Apply if new devices were discovered or if FRPPool isn't populated yet.
	// 若发现新设备或隧道池尚未初始化，则立即生效并持久化。
	needApply := addedNew || (s.FRPPool != nil && s.FRPPool.Stats().Registered < len(cfg.Devices))
	if needApply {
		s.applyDirectFRPConfig(cfg, true)
	}
}

// discoverOnlineFRPSDevices queries frps Admin API (/api/proxy/xtcp) with Proxy disabled
// and returns online device IDs matching "<userID>.<deviceID>-xtcp".
// discoverOnlineFRPSDevices 禁用系统代理直连探测 frps Admin API，解析所有在线的 "<userID>.<deviceID>-xtcp" 设备 ID。
func discoverOnlineFRPSDevices(ctx context.Context, frpsAddr, userID, token string) []string {
	host, _, err := net.SplitHostPort(strings.TrimSpace(frpsAddr))
	if err != nil {
		host = strings.TrimSpace(frpsAddr)
	}
	if host == "" {
		return nil
	}
	pctx, cancel := context.WithTimeout(ctx, 1200*time.Millisecond)
	defer cancel()

	req, err := http.NewRequestWithContext(pctx, http.MethodGet, "http://"+net.JoinHostPort(host, "7500")+"/api/proxy/xtcp", nil)
	if err != nil {
		return nil
	}
	if token != "" {
		req.SetBasicAuth("admin", token)
	}
	cli := &http.Client{
		Transport: &http.Transport{Proxy: nil},
		Timeout:   1500 * time.Millisecond,
	}
	resp, err := cli.Do(req)
	if err != nil {
		return nil
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil
	}
	var payload struct {
		Proxies []struct {
			Name   string `json:"name"`
			Status string `json:"status"`
		} `json:"proxies"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return nil
	}
	prefix := userID + "."
	const suffix = "-xtcp"
	var ids []string
	for _, p := range payload.Proxies {
		if !strings.EqualFold(p.Status, "online") {
			continue
		}
		if strings.HasPrefix(p.Name, prefix) && strings.HasSuffix(p.Name, suffix) {
			id := strings.TrimSuffix(strings.TrimPrefix(p.Name, prefix), suffix)
			if id != "" {
				ids = append(ids, id)
			}
		}
	}
	return ids
}

// registerDirectFRPAddRoute registers POST /api/frp/direct/add for incrementally adding a remote device ID from the UI.
// registerDirectFRPAddRoute 注册 POST /api/frp/direct/add，支持用户在桌面端界面增量添加任意异地手机 ID 并自动持久保存。
func (s *Server) registerDirectFRPAddRoute(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/frp/direct/add", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			DeviceID string `json:"deviceId"`
			Name     string `json:"name"`
			Platform string `json:"platform"`
			IPv6     string `json:"ipv6,omitempty"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeErr(w, 400, err)
			return
		}
		devID := strings.TrimSpace(req.DeviceID)
		if devID == "" {
			writeErr(w, 400, errors.New("请填写手机 App 页面显示的设备 ID"))
			return
		}
		preset := s.loadAPKPreset()
		if preset.FRPSAddr == "" || preset.FRPSToken == "" {
			writeErr(w, 400, errors.New("请先在上方保存 FRPS 公网地址与 Token 预置配置"))
			return
		}
		userID := preset.UserID
		if userID == "" {
			userID = "direct"
		}
		pol := string(frp.PolicyXTCPOnly)
		if preset.AllowRelay {
			pol = string(frp.PolicyXTCPFallbackSTCP)
		}
		cfg := directFRPConfig{
			FRPSAddr:    preset.FRPSAddr,
			FRPSToken:   preset.FRPSToken,
			RelaySecret: preset.RelaySecret,
			UserID:      userID,
			Policy:      pol,
		}
		if s.Store != nil {
			if cfgs, err := s.Store.GetAllConfigs(); err == nil {
				if raw := cfgs["frpDirectConfig"]; raw != "" {
					var saved directFRPConfig
					if json.Unmarshal([]byte(raw), &saved) == nil {
						cfg.Devices = saved.Devices
					}
				}
			}
		}
		plat := strings.TrimSpace(req.Platform)
		if plat == "" {
			plat = "android"
		}
		name := strings.TrimSpace(req.Name)
		if name == "" {
			name = devID
		}
		updated := false
		for i := range cfg.Devices {
			if cfg.Devices[i].DeviceID == devID {
				cfg.Devices[i].Name = name
				cfg.Devices[i].Platform = plat
				if req.IPv6 != "" {
					cfg.Devices[i].IPv6 = req.IPv6
				}
				updated = true
				break
			}
		}
		if !updated {
			cfg.Devices = append(cfg.Devices, directFRPDeviceSpec{
				DeviceID: devID,
				Name:     name,
				Platform: plat,
				IPv6:     strings.TrimSpace(req.IPv6),
			})
		}
		resPol, attached := s.applyDirectFRPConfig(cfg, true)
		writeJSON(w, 200, map[string]any{
			"ok":       true,
			"deviceId": devID,
			"policy":   resPol,
			"attached": attached,
			"pool":     s.FRPPool.Stats(),
		})
	})
}
