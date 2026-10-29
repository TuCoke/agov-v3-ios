package app

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"autogov1/v2/adapters/persistence/sqlstore"
	"autogov1/v2/core/devices"
)

// handleDeviceClaim 查询不改归属；跨租户写入只能由平台管理员通过 POST 显式发起。
func handleDeviceClaim(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodPost {
		http.Error(w, "请求方法不支持", 405)
		return
	}
	actor := identityOf(r.Context())
	status, err := db.ClaimDevice(r.Context(), actor, strings.TrimSpace(r.URL.Query().Get("id")), r.Method == http.MethodPost, r.URL.Query().Get("force") == "1")
	if err != nil {
		switch {
		case errors.Is(err, store.ErrNotFound):
			http.Error(w, "设备不存在或无权安装", 404)
		case errors.Is(err, store.ErrForbidden):
			http.Error(w, "无权变更设备归属", 403)
		case errors.Is(err, store.ErrQuotaFull):
			http.Error(w, "目标租户设备名额不足", 409)
		case errors.Is(err, devices.ErrDeviceHeld):
			http.Error(w, "设备仍有任务、控制会话或未核对结果，请先停止并核对", 409)
		default:
			http.Error(w, "设备归属确认暂不可用", 503)
		}
		return
	}
	if status.Changed {
		h.RevokeDeviceAccess(strings.TrimSpace(r.URL.Query().Get("id")))
	}
	w.Header().Set("Cache-Control", "private, no-store")
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(status)
}
