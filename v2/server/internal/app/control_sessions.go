package app

import (
	"encoding/json"
	"net/http"

	"autogov1/v2/adapters/agentws"
	"autogov1/v2/core/devices"
	"autogov1/v2/core/identity/access"
)

func handleControlSessions(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "请求方法不支持", 405)
		return
	}
	actor := identityOf(r.Context())
	if !actor.Can(perm.DeviceView) || actor.TenantID == "" {
		http.Error(w, "无权访问", 403)
		return
	}
	out := []devices.ControlSession{}
	if h.Controls != nil && hub.DeviceScopeResolver != nil {
		for _, session := range h.Controls.Sessions() {
			tenant, group := hub.DeviceScopeResolver(session.DeviceID)
			if session.TenantID == actor.TenantID && tenant == actor.TenantID && actor.CanTouchDevice(tenant, group) {
				out = append(out, session)
			}
		}
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(out)
}
