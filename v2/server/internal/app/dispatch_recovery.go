package app

import (
	"errors"
	"net/http"

	"autogov1/v2/adapters/agentws"

	"autogov1/v2/core/execution"
	"autogov1/v2/core/identity/access"
)

// handleRunCancel 按持久运行取消，任务由其他实例领取时也能收到取消请求。
func handleRunCancel(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "请求方法不支持", 405)
		return
	}
	actor := identityOf(r.Context())
	if (!actor.Can(perm.FlowRun) && !actor.Can(perm.ToolInvoke)) || !actor.Can(perm.DeviceControl) {
		http.Error(w, "无权取消运行", 403)
		return
	}
	run, err := db.GetRun(r.Context(), actor.TenantID, r.URL.Query().Get("runId"))
	if err != nil || !visibleRun(actor, run) {
		http.Error(w, "运行不存在或无权访问", 404)
		return
	}
	if err := dispatchQ.CancelRunFor(r.Context(), actor, hub.DeviceScopeResolver, run.ID); err != nil {
		if errors.Is(err, execution.ErrNotFound) {
			http.Error(w, "此运行不属于持久派发队列，请使用对应任务入口取消", 409)
		} else {
			http.Error(w, "取消记录保存失败", 503)
		}
		return
	}
	w.Header().Set("Cache-Control", "private, no-store")
	w.WriteHeader(http.StatusAccepted)
}
