package app

import (
	"encoding/json"
	"net/http"
	"strconv"
)

// handleAdminStats 返回运营看板数据。
//
// 【权限】这条路由在 main.go 里用 perm.PlatformAdmin 注册 ——
// 只有 is_platform_admin=1 的账号能进来；租户管理员即使知道 URL 也是 403。
// 看板是平台方自己统计数据用的，不对租户开放。
//
// 【参数】days 只接受 7/14/30，其它值由存储层兜底成 14。
//
// 【为什么不做分页/筛选】这里的数据量是"平台级汇总"，
// 租户/设备/用户都在几十到几千量级，一次全返回更简单，
// 也避免前端为了拼图表发十几个请求。
func handleAdminStats(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", "GET")
		http.Error(w, "只支持 GET", http.StatusMethodNotAllowed)
		return
	}

	days := 14
	if v := r.URL.Query().Get("days"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			days = n
		}
	}

	stats, err := db.OpsStats(r.Context(), days)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_ = json.NewEncoder(w).Encode(stats)
}
