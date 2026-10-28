package main

import (
	"autogov1/core/execution"
	"autogov1/server/hub"
	"autogov1/server/perm"
	"encoding/json"
	"net/http"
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
	actor := identityOf(r.Context())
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
			events, err := db.RunEvents(r.Context(), actor.TenantID, id)
			if err != nil {
				http.Error(w, "运行事件读取失败", http.StatusInternalServerError)
				return
			}
			_ = json.NewEncoder(w).Encode(events)
			return
		}
		_ = json.NewEncoder(w).Encode(run)
		return
	}
	runs, err := db.ListRuns(r.Context(), actor.TenantID, 100)
	if err != nil {
		http.Error(w, "运行列表读取失败", http.StatusInternalServerError)
		return
	}
	visible := []execution.Run{}
	for _, run := range runs {
		if visibleRun(actor, run) {
			visible = append(visible, run)
		}
	}
	_ = json.NewEncoder(w).Encode(visible)
}
