package app

import (
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"net/http"
	"strconv"
	"strings"
	"time"

	"autogov.dev/agov-cloud/desktop/internal/auth"
	"autogov.dev/agov-cloud/desktop/internal/files"
	"autogov.dev/agov-cloud/desktop/internal/media"
	"autogov.dev/agov-cloud/desktop/internal/script"
	"autogov.dev/agov-cloud/desktop/internal/storage"
	"autogov.dev/agov-cloud/desktop/internal/transport"
	"autogov.dev/agov-cloud/desktop/internal/transport/adb"
	"autogov.dev/agov-cloud/desktop/internal/ws"
	"autogov.dev/agov-cloud/shared/protocol"
)

type Server struct {
	Store     *storage.Store
	Hub       *ws.Hub
	Transport *transport.Manager
	Media     *media.Service
	Streams   *media.StreamHub
	Scripts   *script.Service
	Files     *files.Service
	Cloud     *auth.Client
	staticFS  fs.FS
}

func NewServer(dataDir string, staticFS fs.FS) (*Server, error) {
	st, err := storage.Open(dataDir + "/agov-cloud.db")
	if err != nil {
		return nil, err
	}
	hub := ws.NewHub()
	mgr := transport.NewManager(st, func(devs []protocol.Device) {
		hub.Broadcast(protocol.EventEnvelope{Type: "devices.updated", Payload: devs})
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
		staticFS:  staticFS,
	}
	if cfgs, err := st.GetAllConfigs(); err == nil {
		if raw := cfgs["globalSettings"]; raw != "" {
			srv.applyGlobalQuality(raw)
		}
	}
	return srv, nil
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
	return s.Store.Close()
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()

	// WebSocket event stream, binary H.264 video stream & AAC audio stream
	mux.Handle("/ws", s.Hub)
	mux.HandleFunc("GET /ws/video/{id}", func(w http.ResponseWriter, r *http.Request) {
		displayID, _ := strconv.Atoi(r.URL.Query().Get("displayId"))
		profile := r.URL.Query().Get("profile")
		s.Streams.ServeVideoWS(w, r, r.PathValue("id"), displayID, profile)
	})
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
			dev, ok := s.Transport.Get(id)
			if !ok {
				results = append(results, adb.ProvisionResult{
					DeviceID: id,
					OK:       false,
					Steps:    []adb.ProvisionStepResult{{Name: "查找设备", OK: false, Detail: "设备不存在或已离线"}},
				})
				continue
			}
			if dev.Platform == protocol.PlatformAndroid {
				results = append(results, s.Transport.ADB().Provision(r.Context(), dev.Endpoint, req.Options))
			} else {
				st, err := s.Transport.IOS().Probe(r.Context(), dev.Endpoint, dev.Token)
				step := adb.ProvisionStepResult{Name: "校验 iOS AGScript:8820 宿主", OK: err == nil, Detail: dev.Endpoint}
				if err != nil {
					step.Detail = err.Error()
				} else if st != nil && st.Version != "" {
					step.Detail = "已连接 · 版本 " + st.Version
				}
				results = append(results, adb.ProvisionResult{DeviceID: id, ABI: "arm64", OK: err == nil, Steps: []adb.ProvisionStepResult{step}})
			}
		}
		writeJSON(w, 200, results)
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
		dev, ok := s.Transport.Get(r.PathValue("id"))
		if !ok {
			writeErr(w, 404, errors.New("device not found"))
			return
		}
		var info *protocol.DisplayInfo
		var err error
		if dev.Platform == protocol.PlatformIOS {
			info, err = s.Transport.IOS().CreateVDisplay(r.Context(), dev.Endpoint, dev.Token, req.Width, req.Height, req.DPI, req.AppBundle)
		} else {
			info, err = s.Transport.ADB().AgentCreateVDisplay(r.Context(), dev.Endpoint, req.Width, req.Height, req.DPI, req.AppBundle)
		}
		if err != nil {
			writeErr(w, 500, err)
			return
		}
		_ = s.Transport.Refresh(r.Context())
		writeJSON(w, 200, info)
	})
	mux.HandleFunc("DELETE /api/devices/{id}/vdisplay/{displayId}", func(w http.ResponseWriter, r *http.Request) {
		dev, ok := s.Transport.Get(r.PathValue("id"))
		if !ok {
			writeErr(w, 404, errors.New("device not found"))
			return
		}
		did, _ := strconv.Atoi(r.PathValue("displayId"))
		var err error
		if dev.Platform == protocol.PlatformIOS {
			err = s.Transport.IOS().DestroyVDisplay(r.Context(), dev.Endpoint, dev.Token, did)
		} else {
			err = s.Transport.ADB().AgentDestroyVDisplay(r.Context(), dev.Endpoint, did)
		}
		if err != nil {
			writeErr(w, 500, err)
			return
		}
		_ = s.Transport.Refresh(r.Context())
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
			Items []protocol.BatchFileAssignItem `json:"items"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeErr(w, 400, err)
			return
		}
		errs := s.Files.BatchPush(r.Context(), req.Items)
		writeJSON(w, 200, map[string]any{"errors": errs})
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
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeErr(w, 400, err)
			return
		}
		cfg, err := s.Cloud.Login(r.Context(), req.ServerURL, req.Username, req.Password)
		if err != nil {
			writeErr(w, 401, err)
			return
		}
		writeJSON(w, 200, cfg)
	})
	mux.HandleFunc("POST /api/cloud/logout", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 200, s.Cloud.Logout())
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

	return withCORS(mux)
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
