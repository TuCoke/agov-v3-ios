package app

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"autogov1/v2/adapters/agentws"
	mcpgateway "autogov1/v2/adapters/mcp"
	"autogov1/v2/core/audit"
	"autogov1/v2/core/execution"
	"autogov1/v2/core/identity/access"
	"autogov1/v2/core/operation"
	"autogov1/v2/core/workflow/engine"
	"autogov1/v2/protocol/compat"
)

func auditActor(id perm.Identity) string {
	if id.UserID != "" {
		return id.UserID
	}
	if id.CredentialID != "" {
		return "card:" + id.CredentialID
	}
	return "anonymous"
}

func auditIdentity(ctx context.Context) perm.Identity {
	id := identityOf(ctx)
	if p, ok := operation.PrincipalFromContext(ctx); ok {
		return perm.Identity{TenantID: p.TenantID, UserID: p.ActorID, CredentialID: p.CredentialID, Anonymous: p.Anonymous}
	}
	return id
}

// appendInteraction 在取消后仍限时保存已发生步骤的结果，不把敏感执行参数写入审计。
func appendInteraction(ctx context.Context, event audit.Event) error {
	id := auditIdentity(ctx)
	event.TenantID = id.TenantID
	event.ActorID = auditActor(id)
	if run, ok := execution.RunFromContext(ctx); ok && run.TenantID == event.TenantID {
		event.RunID = run.RunID
	}
	writeCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 3*time.Second)
	defer cancel()
	return db.AppendAuditEvents(writeCtx, []audit.Event{event})
}

func recordDeviceInteraction(ctx context.Context, device, action, phase string) error {
	return appendInteraction(ctx, audit.Event{Source: "admin", Action: action, TargetKind: "device", TargetID: device, Phase: phase})
}

func installInteractionAudit() {
	rtr.RecordRequest = func(ctx context.Context, c *hub.Client, m *proto.ClientMsg) error {
		// 连续移动属于同一次手势，不逐帧同步写库；按下与抬起仍记录。
		// 此处只减少日志写入，路由的身份、设备范围与控制会话检查仍逐帧执行。
		if m.Cmd != nil && m.Cmd.Cmd == "touch" && m.Cmd.ID == "" && m.Cmd.Action == 2 {
			return nil
		}
		need, ok := perm.WSCommand[m.Type]
		if !ok || need == perm.DeviceView {
			return nil
		}
		action := m.Type
		if m.Cmd != nil {
			action += "." + m.Cmd.Cmd
			if m.Cmd.Cmd == "touch" && m.Cmd.ID == "" {
				if m.Cmd.Action == 0 {
					action += ".down"
				}
				if m.Cmd.Action == 1 {
					action += ".up"
				}
			}
		}
		ids := append([]string{m.DeviceID}, m.DeviceIDs...)
		seen := map[string]bool{}
		events := []audit.Event{}
		for _, device := range ids {
			if device == "" || seen[device] {
				continue
			}
			seen[device] = true
			events = append(events, audit.Event{TenantID: c.Tenant(), ActorID: auditActor(c.Identity()), Source: "console", Action: action, TargetKind: "device", TargetID: device, Phase: "requested"})
		}
		if len(events) == 0 {
			events = append(events, audit.Event{TenantID: c.Tenant(), ActorID: auditActor(c.Identity()), Source: "console", Action: action, TargetKind: "tenant", TargetID: c.Tenant(), RunID: m.JobID, Phase: "requested"})
		}
		return db.AppendAuditEvents(ctx, events)
	}
	flows.RecordStep = func(ctx context.Context, device, flow string, index int, action, phase string) error {
		return appendInteraction(ctx, audit.Event{Source: "workflow", Action: fmt.Sprintf("%d:%s", index+1, action), TargetKind: "device", TargetID: device, Phase: phase})
	}
	mcpgateway.RecordDeviceTool = func(ctx context.Context, tool, device, phase string) error {
		return appendInteraction(ctx, audit.Event{Source: "mcp", Action: tool, TargetKind: "device", TargetID: device, Phase: phase})
	}
}

func handleInteractionAudit(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "请求方法不支持", 405)
		return
	}
	actor := identityOf(r.Context())
	if !actor.Can(perm.AuditView) {
		http.Error(w, "无权查看操作审计", 403)
		return
	}
	device := r.URL.Query().Get("deviceId")
	if device != "" {
		if hub.DeviceScopeResolver == nil {
			http.Error(w, "设备不存在或无权访问", 404)
			return
		}
		tenant, group := hub.DeviceScopeResolver(device)
		if tenant != actor.TenantID || !actor.CanTouchDevice(tenant, group) {
			http.Error(w, "设备不存在或无权访问", 404)
			return
		}
	}
	before, _ := strconv.ParseInt(r.URL.Query().Get("beforeAt"), 10, 64)
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	page, err := db.AuditEvents(r.Context(), actor.TenantID, device, before, r.URL.Query().Get("beforeId"), limit)
	if err != nil {
		http.Error(w, "操作审计读取失败", 503)
		return
	}
	visible := page.Items[:0]
	for _, event := range page.Items {
		if event.TargetKind == "device" {
			if hub.DeviceScopeResolver == nil {
				continue
			}
			tenant, group := hub.DeviceScopeResolver(event.TargetID)
			if tenant != actor.TenantID || !actor.CanTouchDevice(tenant, group) {
				continue
			}
		}
		visible = append(visible, event)
	}
	page.Items = visible
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "private, no-store")
	_ = json.NewEncoder(w).Encode(page)
}
