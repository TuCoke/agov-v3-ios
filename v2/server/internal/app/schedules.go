package app

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"time"

	"autogov1/v2/adapters/agentws"
	"autogov1/v2/adapters/integration"
	"autogov1/v2/core/identity/access"
	"autogov1/v2/core/operation"
	"autogov1/v2/core/scheduling"
	"autogov1/v2/server/internal/scheduler"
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

// canManageSchedule 区分创建身份与管理权限，同租户管理员可以管理 Token 或其他成员创建的计划。
// audit:view 只允许查看，不代表管理权限；管理员仍受设备分组范围约束。
func canManageSchedule(actor perm.Identity, schedule scheduling.Definition) bool {
	if actor.TenantID == "" || actor.TenantID != schedule.TenantID {
		return false
	}
	if ownsSchedule(actor, schedule) {
		return true
	}
	return (actor.Role == perm.RoleOwner || actor.PlatformAdmin) && actor.Can(perm.ToolInvoke) && scheduleDevicesAllowed(actor, schedule.Request)
}

func visibleSchedule(actor perm.Identity, schedule scheduling.Definition) bool {
	if actor.TenantID == "" || actor.TenantID != schedule.TenantID || (!ownsSchedule(actor, schedule) && !actor.Can(perm.AuditView)) {
		return false
	}
	return scheduleDevicesAllowed(actor, schedule.Request)
}

// scheduleDeviceIDs 统一解析已登记能力的设备位置，不把 function 目标当成设备 ID。
func scheduleDeviceIDs(request operation.Request, tenant string) []string {
	if request.Target.Kind == "device" {
		return []string{request.Target.ID}
	}
	if operations == nil {
		return nil
	}
	definition, ok := operations.Registry.GetFor(tenant, request.Capability)
	if !ok || definition.DeviceInput == "" {
		return nil
	}
	var input map[string]json.RawMessage
	if json.Unmarshal(request.Input, &input) != nil {
		return nil
	}
	if definition.DeviceInputArray {
		var ids []string
		if json.Unmarshal(input[definition.DeviceInput], &ids) != nil {
			return nil
		}
		return ids
	}
	var id string
	if json.Unmarshal(input[definition.DeviceInput], &id) == nil && id != "" {
		return []string{id}
	}
	return nil
}

func scheduleDevicesAllowed(actor perm.Identity, request operation.Request) bool {
	ids := scheduleDeviceIDs(request, actor.TenantID)
	definitionHasDevice := request.Target.Kind == "device"
	if operations != nil {
		if d, ok := operations.Registry.GetFor(actor.TenantID, request.Capability); ok {
			definitionHasDevice = definitionHasDevice || d.DeviceInput != ""
		}
	}
	if definitionHasDevice && len(ids) == 0 {
		return false
	}
	for _, device := range ids {
		if device == "" || hub.DeviceScopeResolver == nil {
			return false
		}
		tenant, group := hub.DeviceScopeResolver(device)
		if tenant != actor.TenantID || !actor.CanTouchDevice(tenant, group) {
			return false
		}
	}
	return true
}

// authorizeScheduleExecutor 校验保存后仍使用的原执行身份，管理员编辑不能替原身份扩大权限。
func authorizeScheduleExecutor(ctx context.Context, principal operation.Principal, request operation.Request) error {
	actor, err := currentPrincipal(ctx, principal)
	if err != nil || !actor.Can(perm.ToolInvoke) || !scheduleDevicesAllowed(actor, request) {
		return operation.ErrDenied
	}
	definition, ok := operations.Registry.GetFor(actor.TenantID, request.Capability)
	if !ok || !actor.Can(perm.Point(definition.Permission)) {
		return operation.ErrDenied
	}
	if err := operations.ValidateInput(actor.OperationPrincipal(), request.Capability, request.Input); err != nil {
		return err
	}
	if request.Capability == "automation.dispatch" {
		var batch automationDispatchInput
		if json.Unmarshal(request.Input, &batch) != nil {
			return operation.ErrInvalid
		}
		for _, device := range batch.DeviceIDs {
			if _, err := automationChildRequest(ctx, actor, batch, device); err != nil {
				return err
			}
		}
	}
	return nil
}

type scheduleView struct {
	scheduling.Definition
	CanManage  bool     `json:"canManage"`
	Capability string   `json:"capability"`
	DeviceIDs  []string `json:"deviceIds"`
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
				if !canManageSchedule(actor, schedule) {
					http.Error(w, "仅创建者或本租户有设备权限的管理员可读取调度输入", 403)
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
				visible = append(visible, scheduleView{Definition: item, CanManage: canManageSchedule(actor, item), Capability: item.Request.Capability, DeviceIDs: scheduleDeviceIDs(item.Request, actor.TenantID)})
			}
		}
		_ = json.NewEncoder(w).Encode(visible)
	case http.MethodPost:
		var request struct {
			Cron         string              `json:"cron"`
			TimeZone     string              `json:"timeZone"`
			Calendar     scheduling.Calendar `json:"calendar"`
			Action       string              `json:"action"`
			ID           string              `json:"id"`
			Version      int64               `json:"version"`
			Name         string              `json:"name"`
			Enabled      bool                `json:"enabled"`
			EverySeconds int64               `json:"everySeconds"`
			NextAt       int64               `json:"nextAt"`
			TriggerNow   bool                `json:"triggerNow"`
			Request      operation.Request   `json:"request"`
		}
		r.Body = http.MaxBytesReader(w, r.Body, 2<<20)
		decoder := json.NewDecoder(r.Body)
		decoder.DisallowUnknownFields()
		if decoder.Decode(&request) != nil {
			http.Error(w, "调度定义无效", 400)
			return
		}
		// 删除：列表里那些建错的测试任务（"1"、"2"、"313"…）必须有办法清掉。
		if request.Action == "delete" {
			old, err := db.GetSchedule(r.Context(), actor.TenantID, request.ID)
			if err != nil || !canManageSchedule(actor, old) || request.Version != old.Version {
				http.Error(w, "调度不存在或版本已变化", 409)
				return
			}
			if err := db.DeleteScheduleAs(r.Context(), actor.TenantID, old.ID, request.Version, auditActor(actor)); err != nil {
				status := http.StatusInternalServerError
				if errors.Is(err, scheduling.ErrConflict) {
					status = http.StatusConflict
				}
				http.Error(w, "删除失败或版本已变化，请刷新任务后重新核对", status)
				return
			}
			if scheduleWorker != nil {
				scheduleWorker.Cancel(old.TenantID, old.ID)
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"ok": true})
			return
		}
		// 重新启用：停用之后想再跑，不必重新建一条（重建就丢了原来的触发记录）。
		if request.Action == "enable" {
			if !actor.Can(perm.ToolInvoke) {
				http.Error(w, "无权启用调度", 403)
				return
			}
			old, err := db.GetSchedule(r.Context(), actor.TenantID, request.ID)
			if err != nil || !canManageSchedule(actor, old) || request.Version != old.Version {
				http.Error(w, "调度不存在或版本已变化", 409)
				return
			}
			old.Enabled = true
			if !scheduleDevicesAllowed(actor, old.Request) {
				http.Error(w, "设备范围已变化，请编辑任务重新选择", 403)
				return
			}
			capability, ok := operations.Registry.GetFor(actor.TenantID, old.Request.Capability)
			if !ok || !actor.Can(perm.Point(capability.Permission)) || capability.Version != old.CapabilityVersion {
				http.Error(w, "能力权限或版本已变化，请编辑任务重新核对", 403)
				return
			}
			if err := authorizeScheduleExecutor(r.Context(), old.Principal, old.Request); err != nil {
				http.Error(w, "原执行身份或设备权限已失效，不能启用；请重新核对或新建计划", 403)
				return
			}
			// 下次时间必须按现在的时钟重算：停用期间 cron 早就过点了，
			// 沿用旧 nextAt 会让它一启用就立刻补跑一次。
			//
			// 单次任务保留原定时刻；已过期时要求用户编辑时间，不能把启用变成立刻执行。
			switch {
			case old.EverySeconds > 0:
				old.NextAt = time.Now().Add(time.Duration(old.EverySeconds) * time.Second).UnixMilli()
			case old.Cron != "":
				next, err := old.Next(time.Now().Add(time.Second))
				if err != nil {
					http.Error(w, "重新计算下次执行时间失败: "+err.Error(), 400)
					return
				}
				old.NextAt = next
			default:
				if old.NextAt <= time.Now().UnixMilli() {
					http.Error(w, "单次执行时间已过，请编辑并指定新的执行时间", 400)
					return
				}
			}
			saved, err := db.SaveScheduleAs(r.Context(), old, request.Version, auditActor(actor))
			if err != nil {
				http.Error(w, "启用调度失败或版本已变化", 409)
				return
			}
			_ = json.NewEncoder(w).Encode(saved)
			return
		}
		if request.Action == "disable" {
			old, err := db.GetSchedule(r.Context(), actor.TenantID, request.ID)
			if err != nil || !canManageSchedule(actor, old) || request.Version != old.Version {
				http.Error(w, "调度不存在或版本已变化", 409)
				return
			}
			old.Enabled = false
			saved, err := db.SaveScheduleAs(r.Context(), old, request.Version, auditActor(actor))
			if err != nil {
				http.Error(w, "停用调度失败或版本已变化", 409)
				return
			}
			// 停用只阻止后续触发，不取消已通过准入检查的执行。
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
		executionPrincipal := operationPrincipal(actor)
		if request.ID != "" {
			old, err := db.GetSchedule(r.Context(), actor.TenantID, request.ID)
			if err != nil || !canManageSchedule(actor, old) || !visibleSchedule(actor, old) || request.Version != old.Version {
				http.Error(w, "调度不存在或版本已变化", 409)
				return
			}
			// 编辑不接管执行身份，避免管理员保存时把原操作员计划提升为管理员任务。
			executionPrincipal = old.Principal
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
		if err != nil {
			// 定义本身坏了（启动时就该拦下），照实说，别再当成"用户填错"。
			http.Error(w, "能力定义异常: "+err.Error(), 500)
			return
		}
		if inputErr := validate(request.Request.Input); inputErr != nil {
			// 必须带上具体哪一项不合法。
			// 原来只回"能力输入无效"，前端只能猜 —— 真机上就出现过：ai.task 改成
			// function 目标后要求 input.device，而前端还在传 target.id，于是每次
			// 创建都被这一句挡回去，看不出缺的是哪个字段。
			http.Error(w, "能力输入无效: "+inputErr.Error(), 400)
			return
		}
		if err := operations.ValidateInput(operationPrincipal(actor), request.Request.Capability, request.Request.Input); err != nil {
			http.Error(w, "能力输入无效: "+err.Error(), 400)
			return
		}
		if !scheduleDevicesAllowed(actor, request.Request) {
			http.Error(w, "指定设备不存在或超出当前租户与分组权限", 403)
			return
		}
		if request.Request.Capability == "automation.dispatch" {
			var batch automationDispatchInput
			if json.Unmarshal(request.Request.Input, &batch) != nil {
				http.Error(w, "批次参数无效", 400)
				return
			}
			for _, device := range batch.DeviceIDs {
				if _, err := automationChildRequest(r.Context(), actor, batch, device); err != nil {
					http.Error(w, err.Error(), 400)
					return
				}
			}
		}
		if err := authorizeScheduleExecutor(r.Context(), executionPrincipal, request.Request); err != nil {
			http.Error(w, "原执行身份已失效或无权操作新配置的设备，请由有权限的身份新建计划", 403)
			return
		}
		rule := scheduling.Definition{Cron: request.Cron, TimeZone: request.TimeZone, Calendar: request.Calendar, EverySeconds: request.EverySeconds}
		if err := rule.ValidateRule(); err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		if request.TriggerNow {
			if !request.Enabled || request.Cron != "" || request.EverySeconds != 0 {
				http.Error(w, "立即执行需启用任务，且不能同时设置循环规则", 400)
				return
			}
			// 保留持久调度和触发幂等链路，只用服务端时钟安排一次最近触发。
			request.NextAt = time.Now().Add(time.Second).UnixMilli()
		} else if request.Cron != "" {
			next, err := rule.Next(time.Now())
			if err != nil {
				http.Error(w, err.Error(), 400)
				return
			}
			request.NextAt = next
		} else if request.NextAt == 0 {
			request.NextAt = time.Now().Add(time.Minute).UnixMilli()
		}
		if request.Enabled && request.NextAt <= time.Now().UnixMilli() {
			http.Error(w, "下次执行时间必须在未来", 400)
			return
		}
		schedule := scheduling.Definition{ID: request.ID, TenantID: actor.TenantID, Name: request.Name, Principal: executionPrincipal, Request: request.Request, CapabilityVersion: definition.Version, Enabled: request.Enabled, EverySeconds: request.EverySeconds, NextAt: request.NextAt}
		schedule.Cron = request.Cron
		schedule.TimeZone = request.TimeZone
		schedule.Calendar = request.Calendar
		schedule.CreationKey = creationKey
		schedule.CreationFingerprint = creationFingerprint
		saved, err := db.SaveScheduleAs(r.Context(), schedule, request.Version, auditActor(actor))
		if err != nil {
			status := 503
			if errors.Is(err, scheduling.ErrConflict) {
				status = 409
			}
			http.Error(w, "保存定时任务失败或版本已变化", status)
			return
		}
		// 修改保留当前执行的配置快照，只影响后续触发。
		_ = json.NewEncoder(w).Encode(saved)
	default:
		http.Error(w, "请求方法不支持", 405)
	}
}

type scheduleExecutionKey struct{}
type scheduleStartedKey struct{}

// authorizeScheduleExecution 拒绝失效预约；已开始的执行保留原配置，身份权限仍由各入口实时复核。
func authorizeScheduleExecution(ctx context.Context) error {
	definition, ok := ctx.Value(scheduleExecutionKey{}).(scheduling.Definition)
	if !ok {
		return nil
	}
	current, err := db.GetSchedule(ctx, definition.TenantID, definition.ID)
	started, _ := ctx.Value(scheduleStartedKey{}).(bool)
	if err != nil || (!started && current.Version != definition.Version) {
		return operation.ErrDenied
	}
	return nil
}

var scheduleWorker *scheduler.Worker

func startScheduleWorker() {
	var lastReadFailure time.Time
	scheduleWorker = scheduler.Start(func(ctx context.Context, capacity int) ([]scheduler.Job, error) {
		readCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
		due, err := db.DueSchedules(readCtx, time.Now().UnixMilli(), capacity)
		cancel()
		if err != nil {
			if time.Since(lastReadFailure) > time.Minute {
				log.Print("定时调度读取失败，暂停领取")
				lastReadFailure = time.Now()
			}
			return nil, err
		}
		jobs := []scheduler.Job{}
		for _, definition := range due {
			claimCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
			claimed, occurrence, err := db.ClaimSchedule(claimCtx, definition, time.Now().UnixMilli())
			cancel()
			if err != nil {
				continue
			}
			jobs = append(jobs, scheduler.Job{TenantID: claimed.TenantID, ID: claimed.ID, Token: occurrence.ID, Execute: func(runCtx context.Context) { runScheduleOccurrence(runCtx, claimed, occurrence) }})
		}
		return jobs, nil
	}, 4)
}

func runScheduleOccurrence(ctx context.Context, definition scheduling.Definition, occurrence scheduling.Occurrence) {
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
	// 此次版本检查是执行准入点。其后的配置编辑与停用不打断已开始的任务。
	ctx = context.WithValue(ctx, scheduleStartedKey{}, true)
	actor, err := currentPrincipal(ctx, definition.Principal)
	if err != nil || !actor.Can(perm.ToolInvoke) || !scheduleDevicesAllowed(actor, definition.Request) {
		return
	}
	capability, ok := operations.Registry.GetFor(definition.TenantID, definition.Request.Capability)
	if !ok || capability.Version != definition.CapabilityVersion {
		return
	}
	request := definition.Request
	request.IdempotencyKey = "schedule:" + occurrence.ID
	// 定时任务都在"人不在"时触发：先点亮并解锁，再执行。
	//
	// 不做这一步的后果是真机实测过的：屏幕黑着时脚本空点（还判成功），
	// 模型则直接判"敏感屏幕"拒绝执行。前置动作是确定性的，不该交给任务去猜。
	if device := scheduleTargetDevice(request); device != "" && !capability.TaskSubmission {
		if controlled, release, err := h.Controls.AcquireWithin(ctx, device, definition.TenantID,
			"schedule:preflight", "tool", 5*time.Second); err == nil {
			schedulePreflight(controlled, device)
			release()
		} else {
			log.Printf("[定时] %s 前置：拿不到控制权（%v），任务照常执行", device, err)
		}
	}
	result, err := operations.Execute(ctx, operationPrincipal(actor), request)
	operationID = result.Operation.ID
	if capability.TaskSubmission && result.Operation.State == operation.Succeeded {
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
