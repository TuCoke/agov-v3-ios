package script

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"
	"time"

	"autogov.dev/agov-cloud/desktop/internal/media"
	"autogov.dev/agov-cloud/desktop/internal/storage"
	"autogov.dev/agov-cloud/desktop/internal/transport"
	"autogov.dev/agov-cloud/shared/agpkg"
	"autogov.dev/agov-cloud/shared/protocol"
)

type Service struct {
	store    *storage.Store
	mgr      *transport.Manager
	mediaSvc *media.Service
	pkgDir   string
	emit     func(protocol.EventEnvelope)

	logMu sync.RWMutex
	logs  []protocol.LogEntry

	recMu       sync.Mutex
	recording   bool
	recDeviceID string
	recLastAt   time.Time
	recSteps    []protocol.RecordStep

	cancelMu sync.Mutex
	cancels  map[string]context.CancelFunc // deviceID -> cancel active run
}

func NewService(st *storage.Store, mgr *transport.Manager, mediaSvc *media.Service, dataDir string, emit func(protocol.EventEnvelope)) *Service {
	pkgDir := filepath.Join(dataDir, "scripts")
	_ = os.MkdirAll(pkgDir, 0o755)
	return &Service{
		store:    st,
		mgr:      mgr,
		mediaSvc: mediaSvc,
		pkgDir:   pkgDir,
		emit:     emit,
		logs:     make([]protocol.LogEntry, 0, 512),
		cancels:  make(map[string]context.CancelFunc),
	}
}

func (s *Service) ImportPackage(filename string, r io.Reader) (*protocol.ScriptRecord, error) {
	tmp, err := os.CreateTemp(s.pkgDir, "upload-*.agpkg")
	if err != nil {
		return nil, err
	}
	tmpPath := tmp.Name()
	if _, err := io.Copy(tmp, r); err != nil {
		tmp.Close()
		_ = os.Remove(tmpPath)
		return nil, err
	}
	tmp.Close()

	pkg, err := agpkg.Inspect(tmpPath)
	if err != nil {
		_ = os.Remove(tmpPath)
		return nil, err
	}

	finalPath := filepath.Join(s.pkgDir, fmt.Sprintf("%s-%s.agpkg", pkg.Manifest.ID, pkg.Manifest.Version))
	_ = os.Remove(finalPath)
	if err := os.Rename(tmpPath, finalPath); err != nil {
		_ = os.Remove(tmpPath)
		return nil, err
	}

	rec := protocol.ScriptRecord{
		ID:           pkg.Manifest.ID,
		Name:         pkg.Manifest.Name,
		Version:      pkg.Manifest.Version,
		Description:  pkg.Manifest.Description,
		Platforms:    pkg.Manifest.Platforms,
		SHA256:       pkg.Manifest.SHA256,
		FilePath:     finalPath,
		SizeBytes:    pkg.SizeBytes,
		ParamsSchema: pkg.ParamsSchema,
		UpdatedAt:    time.Now().UTC(),
	}
	if err := s.store.UpsertScript(rec); err != nil {
		return nil, err
	}
	return &rec, nil
}

func (s *Service) ListScripts() ([]protocol.ScriptRecord, error) {
	return s.store.ListScripts()
}

func (s *Service) DeleteScript(id string) error {
	rec, err := s.store.GetScript(id)
	if err != nil {
		return err
	}
	if rec != nil && rec.FilePath != "" {
		_ = os.Remove(rec.FilePath)
	}
	return s.store.DeleteScript(id)
}

func (s *Service) appendLog(entry protocol.LogEntry) {
	if entry.Timestamp.IsZero() {
		entry.Timestamp = time.Now().UTC()
	}
	s.logMu.Lock()
	if len(s.logs) >= 2000 {
		s.logs = append(s.logs[:0], s.logs[200:]...)
	}
	s.logs = append(s.logs, entry)
	s.logMu.Unlock()
	if s.emit != nil {
		s.emit(protocol.EventEnvelope{Type: "log.append", Payload: entry})
	}
}

func (s *Service) RecentLogs(deviceID string, limit int) []protocol.LogEntry {
	if limit <= 0 {
		limit = 300
	}
	s.logMu.RLock()
	defer s.logMu.RUnlock()
	out := make([]protocol.LogEntry, 0, min(limit, len(s.logs)))
	for i := len(s.logs) - 1; i >= 0 && len(out) < limit; i-- {
		if deviceID != "" && s.logs[i].DeviceID != deviceID {
			continue
		}
		out = append(out, s.logs[i])
	}
	// reverse to chronological order
	for l, r := 0, len(out)-1; l < r; l, r = l+1, r-1 {
		out[l], out[r] = out[r], out[l]
	}
	return out
}

func (s *Service) ClearLogs() {
	s.logMu.Lock()
	s.logs = s.logs[:0]
	s.logMu.Unlock()
}

func (s *Service) RunBatch(req protocol.BatchTaskRequest) ([]protocol.TaskRun, error) {
	rec, err := s.store.GetScript(req.ScriptID)
	if err != nil {
		return nil, err
	}
	if rec == nil {
		return nil, fmt.Errorf("script not found: %s", req.ScriptID)
	}

	runs := make([]protocol.TaskRun, 0, len(req.DeviceIDs))
	for _, devID := range req.DeviceIDs {
		dev, ok := s.mgr.Get(devID)
		if !ok {
			continue
		}
		merged := map[string]any{}
		for k, v := range req.GlobalParams {
			merged[k] = v
		}
		if override, ok := req.DeviceParams[devID]; ok {
			for k, v := range override {
				merged[k] = v
			}
		}

		run := protocol.TaskRun{
			ID:         fmt.Sprintf("run-%d-%s", time.Now().UnixNano(), devID),
			ScriptID:   rec.ID,
			ScriptName: rec.Name,
			Version:    rec.Version,
			DeviceID:   devID,
			DisplayID:  req.DisplayID,
			Status:     "deploying",
			Params:     merged,
			StartedAt:  time.Now().UTC(),
		}
		_ = s.store.SaveTaskRun(run)
		runs = append(runs, run)

		go s.executeOne(dev, rec, run)
	}
	return runs, nil
}

func (s *Service) executeOne(dev *protocol.Device, rec *protocol.ScriptRecord, run protocol.TaskRun) {
	ctx, cancel := context.WithCancel(context.Background())
	s.cancelMu.Lock()
	if prev, ok := s.cancels[dev.ID]; ok {
		prev()
	}
	s.cancels[dev.ID] = cancel
	s.cancelMu.Unlock()
	defer func() {
		cancel()
		s.cancelMu.Lock()
		delete(s.cancels, dev.ID)
		s.cancelMu.Unlock()
		s.mgr.SetRunningTask(dev.ID, "", "")
	}()

	s.mgr.SetRunningTask(dev.ID, run.ID, rec.Name)
	run.Status = "running"
	_ = s.store.SaveTaskRun(run)
	if s.emit != nil {
		s.emit(protocol.EventEnvelope{Type: "task.updated", Payload: run})
	}

	onLog := func(level, line string) {
		s.appendLog(protocol.LogEntry{
			DeviceID:  dev.ID,
			TaskRunID: run.ID,
			Level:     level,
			Message:   line,
		})
	}

	var exitCode int
	var err error
	if dev.Platform == protocol.PlatformAndroid {
		exitCode, err = s.mgr.ADB().DeployAndRun(ctx, dev.Endpoint, rec.FilePath, rec.ID, run.Params, onLog)
	} else {
		exitCode, err = s.mgr.IOS().DeployAndRun(ctx, dev.Endpoint, dev.Token, rec.FilePath, run.Params, onLog)
	}

	now := time.Now().UTC()
	run.EndedAt = &now
	run.ExitCode = exitCode
	if ctx.Err() != nil {
		run.Status = "stopped"
		onLog("warn", "脚本已手动停止")
	} else if err != nil {
		run.Status = "failed"
		run.Error = err.Error()
		onLog("error", "脚本执行失败: "+err.Error())
	} else {
		run.Status = "completed"
		onLog("info", "脚本执行完成 (exit=0)")
	}
	_ = s.store.SaveTaskRun(run)
	if s.emit != nil {
		s.emit(protocol.EventEnvelope{Type: "task.updated", Payload: run})
	}
}

func (s *Service) StopDevices(ctx context.Context, deviceIDs []string) {
	for _, id := range deviceIDs {
		s.cancelMu.Lock()
		if cancel, ok := s.cancels[id]; ok {
			cancel()
			delete(s.cancels, id)
		}
		s.cancelMu.Unlock()
		if dev, ok := s.mgr.Get(id); ok {
			if dev.Platform == protocol.PlatformAndroid {
				_ = s.mgr.ADB().StopScript(ctx, dev.Endpoint)
			} else {
				_ = s.mgr.IOS().StopScript(ctx, dev.Endpoint, dev.Token)
			}
			s.mgr.SetRunningTask(id, "", "")
		}
	}
}

// --- Operation Recorder (小白零代码操作录制) ---

func (s *Service) StartRecording(deviceID string) {
	s.recMu.Lock()
	s.recording = true
	s.recDeviceID = deviceID
	s.recLastAt = time.Now()
	s.recSteps = nil
	s.recMu.Unlock()
	s.emitRecorderState()
}

func (s *Service) RecordInputIfActive(deviceID string, in protocol.NormalizedInput) {
	s.recMu.Lock()
	if !s.recording || (s.recDeviceID != "" && s.recDeviceID != deviceID) {
		s.recMu.Unlock()
		return
	}
	now := time.Now()
	delay := int(now.Sub(s.recLastAt).Milliseconds())
	if len(s.recSteps) == 0 {
		delay = 0
	}
	s.recLastAt = now
	s.recSteps = append(s.recSteps, protocol.RecordStep{DelayMs: delay, Input: in})
	s.recMu.Unlock()
	s.emitRecorderState()
}

func (s *Service) StopAndSaveRecording(name string) (*protocol.RecordedScript, error) {
	s.recMu.Lock()
	steps := append([]protocol.RecordStep(nil), s.recSteps...)
	s.recording = false
	s.recDeviceID = ""
	s.recSteps = nil
	s.recMu.Unlock()
	s.emitRecorderState()

	if name == "" {
		name = "录制脚本 " + time.Now().Format("15:04:05")
	}
	rec := protocol.RecordedScript{
		ID:        fmt.Sprintf("rec-%d", time.Now().UnixNano()),
		Name:      name,
		Steps:     steps,
		CreatedAt: time.Now().UTC(),
	}
	if err := s.store.SaveRecordedScript(rec); err != nil {
		return nil, err
	}
	return &rec, nil
}

func (s *Service) RecorderStatus() map[string]any {
	s.recMu.Lock()
	defer s.recMu.Unlock()
	return map[string]any{
		"recording": s.recording,
		"deviceId":  s.recDeviceID,
		"stepCount": len(s.recSteps),
	}
}

func (s *Service) emitRecorderState() {
	if s.emit != nil {
		s.emit(protocol.EventEnvelope{Type: "recorder.updated", Payload: s.RecorderStatus()})
	}
}

func (s *Service) ReplayRecorded(ctx context.Context, recordID string, deviceIDs []string, jitterMs int) error {
	list, err := s.store.ListRecordedScripts()
	if err != nil {
		return err
	}
	var target *protocol.RecordedScript
	for i := range list {
		if list[i].ID == recordID {
			target = &list[i]
			break
		}
	}
	if target == nil {
		return fmt.Errorf("recorded script not found: %s", recordID)
	}
	go func() {
		for idx, step := range target.Steps {
			if step.DelayMs > 0 {
				select {
				case <-ctx.Done():
					return
				case <-time.After(time.Duration(step.DelayMs) * time.Millisecond):
				}
			}
			in := step.Input
			in.JitterMs = jitterMs
			s.mediaSvc.BroadcastInput(ctx, protocol.SyncInputRequest{
				DeviceIDs: deviceIDs,
				Input:     in,
			})
			s.appendLog(protocol.LogEntry{
				DeviceID: "sync",
				Level:    "info",
				Message:  fmt.Sprintf("回放 [%s] 步骤 %d/%d (%s)", target.Name, idx+1, len(target.Steps), in.Action),
			})
		}
	}()
	return nil
}
