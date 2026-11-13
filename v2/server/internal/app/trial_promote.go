package app

import (
	"encoding/json"
	"net/http"
)

// handleTrialPromote 把试用租户转成正式账号（平台管理员）。
//
// 和 /api/customers（新建客户）的区别：
//   - 新建客户 = 新租户 + 新账号，原来的设备/卡都不跟过来
//   - 转正     = 原租户不变，补一个登录账号，设备和卡全部保留
//
// 所以这个接口只收「租户 + 账号 + 配额 + 是否把卡改永久」，不接受设备列表。
func handleTrialPromote(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", "POST")
		http.Error(w, "只支持 POST", http.StatusMethodNotAllowed)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")

	var in struct {
		TenantID   string `json:"tenantId"`
		Username   string `json:"username"`
		Password   string `json:"password"`
		MaxDevices int    `json:"maxDevices"`
		// Permanent=true 时把该租户现有有效卡改成永久（不填默认 true：
		// 转正式通常就意味着不再有试用到期日）
		Permanent *bool `json:"permanent"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		http.Error(w, "请求格式不对", http.StatusBadRequest)
		return
	}

	permanent := true
	if in.Permanent != nil {
		permanent = *in.Permanent
	}

	if err := db.PromoteTrial(r.Context(), in.TenantID, in.Username, in.Password, in.MaxDevices, permanent); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	id := identityOf(r.Context())
	db.Audit(r.Context(), id, "trial:promote", in.TenantID, "转正账号 "+in.Username, clientIP(r))

	_ = json.NewEncoder(w).Encode(map[string]any{
		"ok": true, "tenant": in.TenantID, "username": in.Username,
		"maxDevices": in.MaxDevices, "permanent": permanent,
	})
}
