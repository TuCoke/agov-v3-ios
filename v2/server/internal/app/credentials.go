package app

import (
	"autogov1/v2/core/identity/access"
	"encoding/json"
	"net/http"
)

func handleCredentials(w http.ResponseWriter, r *http.Request) {
	actor := identityOf(r.Context())
	if actor.TenantID == "" || !actor.Can(perm.SettingsEdit) {
		http.Error(w, "无权管理凭据", 403)
		return
	}
	w.Header().Set("Cache-Control", "private, no-store")
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	switch r.Method {
	case http.MethodGet:
		items, err := db.ListCredentials(r.Context(), actor.TenantID)
		if err != nil {
			http.Error(w, "凭据列表读取失败", 503)
			return
		}
		_ = json.NewEncoder(w).Encode(items)
	case http.MethodPost:
		r.Body = http.MaxBytesReader(w, r.Body, 128<<10)
		var request struct {
			Ref     string `json:"ref"`
			Version int64  `json:"version"`
			Secret  string `json:"secret"`
			Enabled bool   `json:"enabled"`
		}
		decoder := json.NewDecoder(r.Body)
		decoder.DisallowUnknownFields()
		if decoder.Decode(&request) != nil {
			http.Error(w, "凭据参数无效", 400)
			return
		}
		item, err := db.RotateCredential(r.Context(), actor.TenantID, request.Ref, request.Secret, auditActor(actor), request.Version, request.Enabled)
		if err != nil {
			http.Error(w, "凭据更新失败，请核对版本与加密配置", 409)
			return
		}
		_ = json.NewEncoder(w).Encode(item)
	default:
		http.Error(w, "请求方法不支持", 405)
	}
}
