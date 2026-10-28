package app

import (
	"autogov1/v2/adapters/agentws"
	"autogov1/v2/core/execution"
	"autogov1/v2/core/identity/access"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
)

// visibleRun 同时核对历史归属及当前设备范围，设备转租不转移历史访问权。
func visibleRun(actor perm.Identity, run execution.Run) bool {
	if !actor.Can(perm.DeviceView) || actor.TenantID == "" || run.TenantID != actor.TenantID || hub.DeviceScopeResolver == nil {
		return false
	}
	tenant, group := hub.DeviceScopeResolver(run.DeviceID)
	return tenant == actor.TenantID && actor.CanTouchDevice(tenant, group)
}

// handleRuns 提供持久运行查询；events=1 查询同一运行的有序事件。
func handleRuns(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "private, no-store")
	actor := identityOf(r.Context())
	limit := 100
	if value := r.URL.Query().Get("limit"); value != "" {
		parsed, err := strconv.Atoi(value)
		if err != nil || parsed < 1 || parsed > 500 {
			http.Error(w, "分页大小无效", 400)
			return
		}
		limit = parsed
	}
	if id := r.URL.Query().Get("id"); id != "" {
		run, err := db.GetRun(r.Context(), actor.TenantID, id)
		if err != nil || !visibleRun(actor, run) {
			http.Error(w, "运行不存在或无权访问", http.StatusNotFound)
			return
		}
		if r.URL.Query().Get("snapshot") == "1" {
			if !actor.Can(perm.AuditView) {
				http.Error(w, "无权查看运行输入快照", 403)
				return
			}
			snapshot, err := db.GetRunSnapshot(r.Context(), actor.TenantID, id)
			if err != nil {
				http.Error(w, "运行快照不存在或不可读取", 404)
				return
			}
			w.Header().Set("Cache-Control", "private, no-store")
			_ = json.NewEncoder(w).Encode(snapshot)
			return
		}
		if r.URL.Query().Get("events") == "1" {
			after, err := parseRunCursor(r, "afterSequence")
			if err != nil {
				http.Error(w, "事件游标无效", 400)
				return
			}
			through, err := parseRunCursor(r, "throughSequence")
			if err != nil {
				http.Error(w, "事件上界无效", 400)
				return
			}
			events, err := db.RunEventsPage(r.Context(), actor.TenantID, id, after, through, limit)
			if err != nil {
				if errors.Is(err, execution.ErrConflict) {
					http.Error(w, "事件游标超出运行范围", 400)
					return
				}
				http.Error(w, "运行事件读取失败", http.StatusInternalServerError)
				return
			}
			if r.URL.Query().Get("page") == "1" {
				_ = json.NewEncoder(w).Encode(events)
			} else {
				_ = json.NewEncoder(w).Encode(events.Items)
			}
			return
		}
		_ = json.NewEncoder(w).Encode(run)
		return
	}
	before, err := parseRunCursor(r, "beforeAt")
	if err != nil {
		http.Error(w, "运行游标无效", 400)
		return
	}
	page, err := db.ListRunsPage(r.Context(), actor.TenantID, before, r.URL.Query().Get("beforeId"), limit)
	if err != nil {
		http.Error(w, "运行列表读取失败", http.StatusInternalServerError)
		return
	}
	visible := []execution.Run{}
	for _, run := range page.Items {
		if visibleRun(actor, run) {
			visible = append(visible, run)
		}
	}
	page.Items = visible
	if r.URL.Query().Get("page") == "1" {
		_ = json.NewEncoder(w).Encode(page)
	} else {
		_ = json.NewEncoder(w).Encode(visible)
	}
}

func parseRunCursor(r *http.Request, key string) (int64, error) {
	value := r.URL.Query().Get(key)
	if value == "" {
		return 0, nil
	}
	parsed, err := strconv.ParseInt(value, 10, 64)
	if parsed < 0 {
		return 0, execution.ErrConflict
	}
	return parsed, err
}
