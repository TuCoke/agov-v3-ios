package app

import (
	"encoding/json"
	"net/http"
	"time"

	"autogov1/v2/core/identity/access"
	"autogov1/v2/protocol/compat"
)

// handleDeviceReceipt 只查询本租户已有 Operation，不允许用任意请求标识读取设备历史。
func handleDeviceReceipt(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "请求方法不支持", 405)
		return
	}
	actor := identityOf(r.Context())
	record, err := db.GetOperation(r.Context(), actor.TenantID, r.URL.Query().Get("operationId"))
	if err != nil || !actor.Can(perm.DeviceAdmin) || !actor.Can(perm.AuditView) || record.Target.Kind != "device" || !visibleOperation(actor, record) {
		http.Error(w, "操作不存在或无权查询", 404)
		return
	}
	if err := recordDeviceInteraction(r.Context(), record.Target.ID, "command_result", "requested"); err != nil {
		http.Error(w, "审计暂不可写入", 503)
		return
	}
	reply, err := h.QueryContext(r.Context(), record.Target.ID, &proto.Cmd{Cmd: "command_result", RequestID: record.ID}, 10*time.Second)
	if err != nil {
		http.Error(w, "设备回执暂不可查询", 503)
		return
	}
	if !reply.OK {
		http.Error(w, "设备没有可读取的执行记录", 404)
		return
	}
	if err := recordDeviceInteraction(r.Context(), record.Target.ID, "command_result", "returned"); err != nil {
		http.Error(w, "结果审计保存失败", 503)
		return
	}
	// 设备结果供管理员核对，不自动改变 Operation、业务状态或解除隔离。
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "private, no-store")
	_ = json.NewEncoder(w).Encode(reply.Data)
}
