package app

// 强制释放设备控制权。
//
// 【为什么需要】
// 控制会话（ControlSession）没有 TTL：谁拿到就一直拿着，直到 release() 被调用。
// 正常路径都 defer release()，但有两类异常会漏：
//   ① 执行到一半提前 return / panic 绕过了 defer；
//   ② AI 执行进入"人工接管"后没有走回正常收尾。
// 泄漏的后果很重：之后所有写命令（点击、输入、定时任务）都返回
// "设备正在被其他控制会话使用"，界面上还看不出是谁占着，只能重启服务。
// 这里给运维一个定点释放的入口，同时把当前占用的会话打出来，便于定位是谁漏了。

import (
	"encoding/json"
	"net/http"

	"autogov1/v2/adapters/agentws"
	"autogov1/v2/core/identity/access"
)

func handleDeviceReleaseControl(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	actor := identityOf(r.Context())
	if !actor.Can(perm.DeviceAdmin) || actor.TenantID == "" {
		http.Error(w, "无权释放设备控制权", http.StatusForbidden)
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "请求方法不支持", http.StatusMethodNotAllowed)
		return
	}
	var request struct {
		DeviceID string `json:"deviceId"`
	}
	request.DeviceID = r.URL.Query().Get("id")
	if request.DeviceID == "" {
		r.Body = http.MaxBytesReader(w, r.Body, 4096)
		decoder := json.NewDecoder(r.Body)
		decoder.DisallowUnknownFields()
		_ = decoder.Decode(&request)
	}
	if request.DeviceID == "" {
		http.Error(w, "缺设备 id", http.StatusBadRequest)
		return
	}
	if hub.DeviceScopeResolver == nil {
		http.Error(w, "设备不存在或无权访问", http.StatusNotFound)
		return
	}
	tenant, group := hub.DeviceScopeResolver(request.DeviceID)
	if tenant != actor.TenantID || !actor.CanTouchDevice(tenant, group) {
		http.Error(w, "设备不存在或无权访问", http.StatusNotFound)
		return
	}

	// 先把占用者记录下来：只释放不记录，下次还是查不出是谁漏的。
	var held []map[string]any
	for _, s := range h.Controls.Sessions() {
		if s.DeviceID == request.DeviceID {
			held = append(held, map[string]any{
				"id": s.ID, "owner": s.Owner, "mode": s.Mode, "since": s.CreatedAt,
			})
		}
	}
	h.Controls.ResetDevice(request.DeviceID)
	_ = recordDeviceInteraction(r.Context(), request.DeviceID, "release-control", "requested")

	out := map[string]any{"ok": true, "released": len(held), "held": held}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(out)
}
