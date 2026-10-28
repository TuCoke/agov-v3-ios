package main

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"sync"
	"time"

	"autogov1/core/operation"
	"autogov1/core/scheduling"
	"autogov1/server/hub"
	"autogov1/server/integration"
	"autogov1/server/perm"
)

func ownsSchedule(actor perm.Identity, schedule scheduling.Definition) bool {
	p := schedule.Principal
	if actor.TenantID == "" || actor.TenantID != schedule.TenantID {
		return false
	}
	if p.ActorID != "" {
		return actor.UserID == p.ActorID
	}
	if p.CredentialID != "" {
		return actor.CredentialID == p.CredentialID
	}
	return actor.Anonymous && p.Anonymous
}

func visibleSchedule(actor perm.Identity, schedule scheduling.Definition) bool {
	if actor.TenantID == "" || actor.TenantID != schedule.TenantID || (!ownsSchedule(actor, schedule) && !actor.Can(perm.AuditView)) {
		return false
	}
	if schedule.Request.Target.Kind == "device" {
		if hub.DeviceScopeResolver == nil {
			return false
		}
		tenant, group := hub.DeviceScopeResolver(schedule.Request.Target.ID)
		if tenant != actor.TenantID || !actor.CanTouchDevice(tenant, group) {
			return false
		}
	}
	if schedule.Request.Capability == "workflow.dispatch" {
		var input struct {
			Devices []string `json:"deviceIds"`
		}
		if json.Unmarshal(schedule.Request.Input, &input) != nil || len(input.Devices) == 0 || hub.DeviceScopeResolver == nil {
			return false
		}
		for _, device := range input.Devices {
			tenant, group := hub.DeviceScopeResolver(device)
			if tenant != actor.TenantID || !actor.CanTouchDevice(tenant, group) {
				return false
			}
		}
	}
	return true
}

type scheduleView struct {
	scheduling.Definition
	CanManage bool `json:"canManage"`
}

func handleSchedules(w http.ResponseWriter, r *http.Request) {
	actor := identityOf(r.Context())
	if actor.TenantID == "" || !actor.Can(perm.ToolView) {
		http.Error(w, "无权访问定时调度", 403)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "private, no-store")
	switch r.Method {
	case http.MethodGet:
		if id := r.URL.Query().Get("id"); id != "" {
			schedule, err := db.GetSchedule(r.Context(), actor.TenantID, id)
			if err != nil || !visibleSchedule(actor, schedule) {
				http.Error(w, "定时任务不存在或无权访问", 404)
				return
			}
			if r.URL.Query().Get("occurrences") == "1" {
				items, err := db.ScheduleOccurrences(r.Context(), actor.TenantID, id)
				if err != nil {
					http.Error(w, "读取触发记录失败", 503)
					return
				}
				visible := []scheduling.Occurrence{}
				for _, item := range items {
					if item.OperationID != "" {
						record, err := db.GetOperation(r.Context(), actor.TenantID, item.OperationID)
						if err != nil || !visibleOperation(actor, record) {
							continue
						}
					}
					visible = append(visible, item)
				}
				_ = json.NewEncoder(w).Encode(visible)
				return
			}
			if r.URL.Query().Get("definition") == "1" {
				if !ownsSchedule(actor, schedule) {
					http.Error(w, "仅创建者可读取调度输入", 403)
					return
				}
				_ = json.NewEncoder(w).Encode(struct {
					scheduling.Definition
					Request operation.Request `json:"request"`
				}{schedule, schedule.Request})
				return
			}
			_ = json.NewEncoder(w).Encode(schedule)
			return
		}
		items, err := db.ListSchedules(r.Context(), actor.TenantID)
		if err != nil {
			http.Error(w, "读取定时任务失败", 503)
			return
		}
		visible := []scheduleView{}
		for _, item := range items {
			if visibleSchedule(actor, item) {
				visible = append(visible, scheduleView{item, ownsSchedule(actor, item)})
			}
		}
		_ = json.NewEncoder(w).Encode(visible)
	case http.MethodPost:
		var request struct {
			Action       string            `json:"action"`
			ID           string            `json:"id"`
			Version      int64             `json:"version"`
			Name         string            `json:"name"`
			Enabled      bool              `json:"enabled"`
			EverySeconds int64             `json:"everySeconds"`
			NextAt       int64             `json:"nextAt"`
			Request      operation.Request `json:"request"`
		}
		r.Body = http.MaxBytesReader(w, r.Body, 2<<20)
		decoder := json.NewDecoder(r.Body)
		decoder.DisallowUnknownFields()
		if decoder.Decode(&request) != nil {
			http.Error(w, "调度定义无效", 400)
			return
		}
		if request.Action == "disable" {
			old, err := db.GetSchedule(r.Context(), actor.TenantID, request.ID)
			if err != nil || !ownsSchedule(actor, old) || request.Version != old.Version {
				http.Error(w, "调度不存在或版本已变化", 409)
				return
			}
			old.Enabled = false
			saved, err := db.SaveSchedule(r.Context(), old, request.Version)
			if err != nil {
				http.Error(w, "停用调度失败或版本已变化", 409)
				return
			}
			if scheduleWorker != nil {
				scheduleWorker.cancelRun(saved.TenantID, saved.ID)
			}
			_ = json.NewEncoder(w).Encode(saved)
			return
		}
		if !actor.Can(perm.ToolInvoke) {
			http.Error(w, "无权创建或修改调度", 403)
			return
		}
		if request.Action != "" || request.Name == "" || request.Request.IdempotencyKey != "" {
			http.Error(w, "调度定义无效，幂等键由触发记录生成", 400)
			return
		}
		creationKey, creationFingerprint := "", ""
		if request.ID == "" {
			creationKey = r.Header.Get("Idempotency-Key")
			if len(creationKey) > 96 {
				http.Error(w, "幂等键超过限制", 400)
				return
			}
			body, err := json.Marshal(struct {
				Request           any
				Actor, Credential string
			}{request, actor.UserID, actor.CredentialID})
			if err != nil {
				http.Error(w, "调度定义无效", 400)
				return
			}
			digest := sha256.Sum256(body)
			creationFingerprint = hex.EncodeToString(digest[:])
		}
		if request.ID != "" {
			old, err := db.GetSchedule(r.Context(), actor.TenantID, request.ID)
			if err != nil || !ownsSchedule(actor, old) || !visibleSchedule(actor, old) || request.Version != old.Version {
				http.Error(w, "调度不存在或版本已变化", 409)
				return
			}
		} else {
			if request.Version != 0 {
				http.Error(w, "新调度版本必须为0", 400)
				return
			}
			request.ID = "sch" + rand.Text()
		}
		definition, ok := operations.Registry.GetFor(actor.TenantID, request.Request.Capability)
		if !ok || !actor.Can(perm.Point(definition.Permission)) || request.Request.Target.Kind != definition.TargetKind || (!definition.DynamicTarget && request.Request.Target.ID != definition.TargetID) || request.Request.Target.ID == "" {
			http.Error(w, "能力或目标不可访问", 403)
			return
		}
		if authorizeDeviceTarget(r.Context(), operationPrincipal(actor), definition, request.Request.Target) != nil {
			http.Error(w, "设备范围不可访问", 403)
			return
		}
		if len(request.Request.Input) == 0 {
			request.Request.Input = json.RawMessage(`{}`)
		}
		validate, err := integration.Validator(definition.InputSchema)
		if err != nil || validate(request.Request.Input) != nil {
			http.Error(w, "能力输入无效", 400)
			return
		}
		if request.NextAt == 0 {
			request.NextAt = time.Now().Add(time.Minute).UnixMilli()
		}
		if request.Enabled && request.NextAt <= time.Now().UnixMilli() {
			http.Error(w, "下次执行时间必须在未来", 400)
			return
		}
		schedule := scheduling.Definition{ID: request.ID, TenantID: actor.TenantID, Name: request.Name, Principal: operationPrincipal(actor), Request: request.Request, CapabilityVersion: definition.Version, Enabled: request.Enabled, EverySeconds: request.EverySeconds, NextAt: request.NextAt}
		schedule.CreationKey = creationKey
		schedule.CreationFingerprint = creationFingerprint
		saved, err := db.SaveSchedule(r.Context(), schedule, request.Version)
		if err != nil {
			status := 503
			if errors.Is(err, scheduling.ErrConflict) {
				status = 409
			}
			http.Error(w, "保存定时任务失败或版本已变化", status)
			return
		}
		if request.Version > 0 && scheduleWorker != nil {
			scheduleWorker.cancelRun(saved.TenantID, saved.ID)
		}
		_ = json.NewEncoder(w).Encode(saved)
	default:
		http.Error(w, "请求方法不支持", 405)
	}
}

type persistentScheduler struct {
	ctx    context.Context
	cancel context.CancelFunc
	done   chan struct{}
	active sync.WaitGroup
	slots  chan struct{}
	mu     sync.Mutex
	runs   map[string]scheduledRun
}

type scheduledRun struct {
	token  string
	cancel context.CancelFunc
}
type scheduleExecutionKey struct{}

// authorizeScheduleExecution 在实际副作用前复核调度版本，跨实例修改也会使旧预约失效。
func authorizeScheduleExecution(ctx context.Context) error {
	definition, ok := ctx.Value(scheduleExecutionKey{}).(scheduling.Definition)
	if !ok {
		return nil
	}
	current, err := db.GetSchedule(ctx, definition.TenantID, definition.ID)
	if err != nil || current.Version != definition.Version {
		return operation.ErrDenied
	}
	return nil
}

var scheduleWorker *persistentScheduler

func startScheduleWorker() {
	ctx, cancel := context.WithCancel(context.Background())
	worker := &persistentScheduler{ctx: ctx, cancel: cancel, done: make(chan struct{}), slots: make(chan struct{}, 4), runs: map[string]scheduledRun{}}
	scheduleWorker = worker
	go worker.loop()
}

func (s *persistentScheduler) cancelRun(tenant, id string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if run, ok := s.runs[tenant+"\x00"+id]; ok {
		run.cancel()
	}
}

func (s *persistentScheduler) loop() {
	defer close(s.done)
	ticker := time.NewTicker(time.Second)
	var lastReadFailure time.Time
	defer ticker.Stop()
	for {
		select {
		case <-s.ctx.Done():
			s.active.Wait()
			return
		case <-ticker.C:
		}
		capacity := cap(s.slots) - len(s.slots)
		if capacity == 0 {
			continue
		}
		readCtx, cancel := context.WithTimeout(s.ctx, 3*time.Second)
		due, err := db.DueSchedules(readCtx, time.Now().UnixMilli(), capacity)
		cancel()
		if err != nil {
			if time.Since(lastReadFailure) > time.Minute {
				log.Print("定时调度读取失败，暂停本轮领取，请检查存储及密钥配置")
				lastReadFailure = time.Now()
			}
			continue
		}
		for _, definition := range due {
			if s.ctx.Err() != nil {
				break
			}
			claimCtx, cancel := context.WithTimeout(s.ctx, 3*time.Second)
			claimed, occurrence, err := db.ClaimSchedule(claimCtx, definition, time.Now().UnixMilli())
			cancel()
			if err != nil {
				continue
			}
			s.slots <- struct{}{}
			s.active.Add(1)
			go func() { defer func() { <-s.slots; s.active.Done() }(); s.run(claimed, occurrence) }()
		}
	}
}

func (s *persistentScheduler) run(definition scheduling.Definition, occurrence scheduling.Occurrence) {
	ctx, cancel := context.WithCancel(s.ctx)
	defer cancel()
	key := definition.TenantID + "\x00" + definition.ID
	s.mu.Lock()
	s.runs[key] = scheduledRun{occurrence.ID, cancel}
	s.mu.Unlock()
	defer func() {
		s.mu.Lock()
		if run := s.runs[key]; run.token == occurrence.ID {
			delete(s.runs, key)
		}
		s.mu.Unlock()
	}()
	ctx = context.WithValue(ctx, scheduleExecutionKey{}, definition)
	state, operationID := "failed", ""
	// panic、取消和保存故障都不能触发自动重播；遗留 claimed 会阻止后续重叠。
	defer func() {
		if recover() != nil {
			state = "unknown"
		}
		finishCtx, finishCancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer finishCancel()
		if err := db.FinishScheduleOccurrence(finishCtx, occurrence, state, operationID); err != nil {
			log.Print("定时触发结果未能持久化，保留待核对预约，禁止自动重播")
		}
	}()
	current, err := db.GetSchedule(ctx, definition.TenantID, definition.ID)
	if err != nil || current.Version != definition.Version {
		return
	}
	actor, err := currentPrincipal(ctx, definition.Principal)
	if err != nil || !actor.Can(perm.ToolInvoke) {
		return
	}
	capability, ok := operations.Registry.GetFor(definition.TenantID, definition.Request.Capability)
	if !ok || capability.Version != definition.CapabilityVersion {
		return
	}
	request := definition.Request
	request.IdempotencyKey = "schedule:" + occurrence.ID
	result, err := operations.Execute(ctx, operationPrincipal(actor), request)
	operationID = result.Operation.ID
	if definition.Request.Capability == "workflow.dispatch" && result.Operation.State == operation.Succeeded {
		var accepted struct {
			BatchID string `json:"batchId"`
		}
		if json.Unmarshal(result.Output, &accepted) == nil {
			occurrence.BatchID = accepted.BatchID
		}
	}
	if err != nil {
		if result.Operation.ID != "" && result.Operation.State != operation.Failed {
			state = "unknown"
		}
		return
	}
	switch result.Operation.State {
	case operation.Succeeded:
		state = "succeeded"
	case operation.Unknown:
		state = "unknown"
	default:
		state = "failed"
	}
}

func (s *persistentScheduler) Shutdown(ctx context.Context) error {
	s.cancel()
	select {
	case <-s.done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
