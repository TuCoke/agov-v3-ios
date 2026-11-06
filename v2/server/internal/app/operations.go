package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"time"

	"autogov1/v2/adapters/agentws"
	"autogov1/v2/adapters/credentials"
	"autogov1/v2/adapters/integration"
	"autogov1/v2/adapters/legacyvision"
	mcpgateway "autogov1/v2/adapters/mcp"
	"autogov1/v2/capability"
	"autogov1/v2/core/identity/access"
	"autogov1/v2/core/operation"
	"autogov1/v2/core/workflow"
	"autogov1/v2/core/workflow/engine"
)

var operations *operation.Service

func operationPrincipal(actor perm.Identity) operation.Principal {
	return actor.OperationPrincipal()
}

func currentPrincipal(ctx context.Context, p operation.Principal) (perm.Identity, error) {
	// 【系统身份必须在这里认出来】自动升级由服务端自己发起,principal 是
	// system:kernel-policy —— 它不是 users 表里的用户,走到下面的 IdentityByID 必然失败。
	// 之前只在个别调用点替换,结果 flows.AuthorizeRun 内部又按 ActorID 还原一次,
	// 自动升级"已入队"却立刻"能力不存在或无权访问"(线上实测两次)。
	// 认在这里,所有按 principal 还原身份的路径都一致:内核任务、派发授权、下载凭证。
	// 该 ActorID 是保留常量(真实用户 id 由系统生成,不会撞),租户仍取自 principal。
	if p.TenantID != "" && p.ActorID == kernelSystemActor {
		return systemIdentityFor(p.TenantID), nil
	}
	if p.ActorID != "" {
		id, err := db.IdentityByID(ctx, p.ActorID)
		if err != nil || id.TenantID != p.TenantID {
			return perm.Identity{}, operation.ErrDenied
		}
		return id, nil
	}
	if p.CredentialID != "" && db.CredentialActive(ctx, p.TenantID, p.CredentialID) {
		return perm.Identity{TenantID: p.TenantID, Role: perm.RoleOwner, Scope: perm.ScopeAll, CredentialID: p.CredentialID}, nil
	}
	if p.Anonymous && allowAnonymous && db.TenantActive(ctx, p.TenantID) {
		return perm.Identity{TenantID: p.TenantID, Anonymous: true, Scope: perm.ScopeAll}, nil
	}
	return perm.Identity{}, operation.ErrDenied
}

func initOperations() error {
	flows.Waits = &workflow.WaitService{Repository: db}
	flows.ResolveApplication = func(ctx context.Context, device, input string) (string, bool) {
		return automation.ResolveOnDeviceContext(ctx, h, device, input)
	}
	integration.ResolveCredential = credentials.Resolver(db)
	if err := db.InitOperations(context.Background()); err != nil {
		return err
	}
	if os.Getenv("AUTOGO_V2_RUN_RECOVERY") == "exclusive" {
		if err := db.InterruptOperations(context.Background()); err != nil {
			return err
		}
	}
	operations = operation.New(db, 16)
	if err := registerResultTools(); err != nil {
		return err
	}
	if err := registerDeviceOperations(); err != nil {
		return err
	}
	// 控制端按能力契约的执行类别分流。这是"能力类别"唯一的对外出口:
	// 入口不再自己判断某条命令算只读、信令、输入帧还是业务动作。
	rtr.ClassOf = func(command string) capability.Class {
		if d, ok := operations.Registry.Get("device." + command); ok {
			return d.Class
		}
		return ""
	}
	if err := registerKernelWork(); err != nil {
		return err
	}
	if err := registerWorkflowDispatch(); err != nil {
		return err
	}
	// 「一句话 + 模型」型任务：把 brain 包成普通能力，让定时任务能调度 AI 执行。
	if err := registerAITaskOperation(); err != nil {
		return err
	}
	if err := registerAutomationDispatch(); err != nil {
		return err
	}
	// 上次进程是被"重启"打断的：把租约丢失型隔离自动收掉，否则设备会一直挡着。
	go releaseLeaseLostHolds(context.Background())
	operations.Authorize = func(ctx context.Context, p operation.Principal, d capability.Definition) error {
		if err := authorizeScheduleExecution(ctx); err != nil {
			return err
		}
		id, err := currentPrincipal(ctx, p)
		if err != nil || !id.Can(perm.Point(d.Permission)) {
			return operation.ErrDenied
		}
		return nil
	}
	flows.AuthorizeRun = func(ctx context.Context, device string) error {
		p, ok := operation.PrincipalFromContext(ctx)
		if !ok {
			return operation.ErrDenied
		}
		actor, err := currentPrincipal(ctx, p)
		if err != nil || !actor.Can(perm.DeviceControl) || hub.DeviceScopeResolver == nil {
			return operation.ErrDenied
		}
		tenant, group := hub.DeviceScopeResolver(device)
		if tenant != actor.TenantID || !actor.CanTouchDevice(tenant, group) {
			return operation.ErrDenied
		}
		return nil
	}
	dispatchQ.AuthorizeDispatch = func(ctx context.Context, p operation.Principal, device string) error {
		// 【系统身份放行】自动升级的发起人是 system:kernel-policy,它不是真实用户:
		// flows.AuthorizeRun 里还原身份必然失败,任务在真正执行前就被判 ErrDenied
		// (线上实测:自动升级"已入队"随即"能力不存在或无权访问",一次都没跑成)。
		// 这里换成租户内最高权限身份继续走,设备范围校验照旧。
		if p.ActorID == kernelSystemActor {
			p = systemIdentityFor(p.TenantID).OperationPrincipal()
		}
		return flows.AuthorizeRun(operation.WithPrincipal(ctx, p), device)
	}
	if err := integration.RegisterFunction(operations, capability.Definition{Name: "system.time", Version: "1", Description: "返回服务端UTC时间", TargetKind: "function", TargetID: "system.time", Permission: string(perm.ToolInvoke), ReadOnly: true, TimeoutMS: 1000, InputSchema: json.RawMessage(`{"type":"object","additionalProperties":false}`)}, func(ctx context.Context, _ operation.Principal, input json.RawMessage) (json.RawMessage, error) {
		return json.Marshal(map[string]string{"utc": time.Now().UTC().Format(time.RFC3339Nano)})
	}); err != nil {
		return err
	}
	if path := os.Getenv("AUTOGO_V2_INTEGRATIONS_FILE"); path != "" {
		if err := integration.Load(path, operations); err != nil {
			return err
		}
	}
	if err := initScriptTemplates(); err != nil {
		return err
	}
	if err := initVerificationRules(); err != nil {
		return err
	}
	flows.InvokeTool = func(ctx context.Context, req operation.Request) (operation.Result, error) {
		p, ok := operation.PrincipalFromContext(ctx)
		if !ok {
			return operation.Result{}, operation.ErrDenied
		}
		return operations.Execute(ctx, p, req)
	}
	mcpgateway.IntegrationCall = func(ctx context.Context, req operation.Request) (operation.Result, error) {
		return operations.Execute(ctx, operationPrincipal(identityOf(ctx)), req)
	}
	mcpgateway.IntegrationList = func(ctx context.Context) (any, error) {
		return operations.Definitions(operationPrincipal(identityOf(ctx))), nil
	}
	mcpgateway.IntegrationGet = func(ctx context.Context, id string) (any, error) {
		actor := identityOf(ctx)
		record, err := db.GetOperation(ctx, actor.TenantID, id)
		if err != nil || !visibleOperation(actor, record) {
			return nil, operation.ErrNotFound
		}
		return record, nil
	}
	return nil
}

func handleCapabilities(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "请求方法不支持", 405)
		return
	}
	if operations == nil {
		http.Error(w, "工具服务未就绪", 503)
		return
	}
	actor := identityOf(r.Context())
	if !actor.Can(perm.ToolView) {
		http.Error(w, "无权访问", 403)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(operations.Definitions(operationPrincipal(actor)))
}

// handleOperationReconcile 仅接受管理员对已核对外部结果的显式确认，不把模型推测当成证据。
func handleOperationReconcile(w http.ResponseWriter, r *http.Request) {
	actor := identityOf(r.Context())
	if !actor.Can(perm.ToolReconcile) || actor.TenantID == "" {
		http.Error(w, "无权核对操作", 403)
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "请求方法不支持", 405)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 4096)
	var req struct {
		ID      string          `json:"id"`
		Version int64           `json:"version"`
		State   operation.State `json:"state"`
		Note    string          `json:"note"`
	}
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&req); err != nil {
		http.Error(w, "核对请求无效", 400)
		return
	}
	actorID := actor.UserID
	current, readErr := db.GetOperation(r.Context(), actor.TenantID, req.ID)
	if readErr != nil || !visibleOperation(actor, current) {
		http.Error(w, "操作不存在或无权访问", 404)
		return
	}
	if actorID == "" {
		actorID = "tenant:" + actor.TenantID
	}
	record, err := db.ResolveOperation(r.Context(), actor.TenantID, req.ID, req.Version, req.State, actorID, req.Note)
	if err != nil {
		status := 503
		switch {
		case errors.Is(err, operation.ErrNotFound):
			status = 404
		case errors.Is(err, operation.ErrInvalid):
			status = 400
		case errors.Is(err, operation.ErrConflict):
			status = 409
		}
		http.Error(w, http.StatusText(status), status)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(record)
}

// visibleOperation 读取记录也受当前能力授权限制；审计管理员可读取本租户历史。
func visibleOperation(actor perm.Identity, record operation.Record) bool {
	if actor.TenantID == "" || actor.TenantID != record.TenantID {
		return false
	}
	if record.Target.Kind == "device" {
		if hub.DeviceScopeResolver == nil {
			return false
		}
		tenant, group := hub.DeviceScopeResolver(record.Target.ID)
		if tenant != actor.TenantID || !actor.CanTouchDevice(tenant, group) {
			return false
		}
	}
	if actor.Can(perm.AuditView) {
		return true
	}
	if record.ActorID != actor.UserID || operations == nil {
		return false
	}
	d, ok := operations.Registry.GetFor(actor.TenantID, record.Capability)
	return ok && actor.Can(perm.Point(d.Permission))
}

func handleOperations(w http.ResponseWriter, r *http.Request) {
	if operations == nil {
		http.Error(w, "工具服务未就绪", 503)
		return
	}
	actor := identityOf(r.Context())
	if !actor.Can(perm.ToolView) {
		http.Error(w, "无权访问", 403)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	switch r.Method {
	case http.MethodPost:
		if !actor.Can(perm.ToolInvoke) {
			http.Error(w, "无权调用工具", 403)
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
		var req operation.Request
		decoder := json.NewDecoder(r.Body)
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&req); err != nil {
			http.Error(w, "操作请求无效", 400)
			return
		}
		if key := r.Header.Get("Idempotency-Key"); key != "" {
			if req.IdempotencyKey != "" && key != req.IdempotencyKey {
				http.Error(w, "幂等键不一致", 400)
				return
			}
			req.IdempotencyKey = key
		}
		result, err := operations.Execute(r.Context(), operationPrincipal(actor), req)
		if err != nil {
			status := http.StatusServiceUnavailable
			switch {
			case errors.Is(err, operation.ErrDenied):
				status = 403
			case errors.Is(err, operation.ErrInvalid):
				status = 400
			case errors.Is(err, operation.ErrConflict):
				status = 409
			case errors.Is(err, operation.ErrCapacity):
				status = 429
				w.Header().Set("Retry-After", "3")
			}
			if result.Operation.ID != "" {
				w.WriteHeader(status)
				_ = json.NewEncoder(w).Encode(result)
			} else {
				http.Error(w, http.StatusText(status), status)
			}
			return
		}
		_ = json.NewEncoder(w).Encode(result)
	case http.MethodGet:
		if id := r.URL.Query().Get("id"); id != "" {
			record, err := db.GetOperation(r.Context(), actor.TenantID, id)
			if err != nil || !visibleOperation(actor, record) {
				http.Error(w, "操作不存在或无权访问", 404)
				return
			}
			if r.URL.Query().Get("events") == "1" {
				events, err := db.OperationEvents(r.Context(), actor.TenantID, id)
				if err != nil {
					http.Error(w, "读取事件失败", 503)
					return
				}
				_ = json.NewEncoder(w).Encode(events)
				return
			}
			_ = json.NewEncoder(w).Encode(record)
			return
		}
		records, err := db.ListOperations(r.Context(), actor.TenantID, 100)
		if err != nil {
			http.Error(w, "读取操作失败", 503)
			return
		}
		out := []operation.Record{}
		for _, record := range records {
			if visibleOperation(actor, record) {
				out = append(out, record)
			}
		}
		_ = json.NewEncoder(w).Encode(out)
	default:
		http.Error(w, fmt.Sprintf("请求方法不支持: %s", r.Method), 405)
	}
}
