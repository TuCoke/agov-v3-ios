package app

import (
	"encoding/json"
	"net/http"
)

// handleTokenExtend 给一张卡续期（临时用户试用到期后"再给 7 天"这种）。
//
// 【权限】走 perm.TokenIssue：租户管理员能给自己租户的卡续期；
// 平台管理员通过 tenantId 给指定租户续期（和发卡同一条边界）。
//
// 【为什么单独一条路由而不是 PUT /api/tokens】
// 发卡是"新增 + 配额校验"，续期是"改一条已有卡的到期时间"，
// 两者的失败原因和审计语义都不一样，混在一个 handler 里会把配额检查也带进来。
func handleTokenExtend(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", "POST")
		http.Error(w, "只支持 POST", http.StatusMethodNotAllowed)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")

	var req struct {
		ID       string `json:"id"`       // 卡指纹（列表里那一列）
		Days     int    `json:"days"`     // 加多少天
		TenantID string `json:"tenantId"` // 仅平台管理员有效
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "请求格式不对", http.StatusBadRequest)
		return
	}
	if req.Days <= 0 {
		http.Error(w, "续期天数必须大于 0", http.StatusBadRequest)
		return
	}

	id := identityOf(r.Context())
	target := id.TenantID
	if req.TenantID != "" && req.TenantID != id.TenantID {
		if !id.PlatformAdmin {
			http.Error(w, "只有平台管理员能给其他租户续期", http.StatusForbidden)
			return
		}
		target = req.TenantID
	}

	exp, err := db.ExtendToken(r.Context(), target, req.ID, req.Days)
	if err != nil {
		http.Error(w, "这张卡不存在或不属于该账号", http.StatusNotFound)
		return
	}

	db.Audit(r.Context(), id, "token:extend", req.ID, "+"+itoa(req.Days)+" 天", clientIP(r))
	_ = json.NewEncoder(w).Encode(map[string]any{"ok": true, "expiresAt": exp})
}

// itoa 小工具：避免为一个审计字符串引 strconv（handler 里只有这一处用）。
func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var b [20]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		b[i] = '-'
	}
	return string(b[i:])
}
