package app

import (
	"autogov1/v2/core/identity/access"
	"encoding/json"
	"io"
	"net/http"
	"strings"
)

func handleWorkflowWaits(w http.ResponseWriter, r *http.Request) {
	actor := identityOf(r.Context())
	run, err := db.GetRun(r.Context(), actor.TenantID, r.URL.Query().Get("runId"))
	if err != nil || !visibleRun(actor, run) {
		http.Error(w, "运行不存在或无权访问", 404)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "private, no-store")
	if r.Method == http.MethodGet {
		items, err := db.RunWaits(r.Context(), actor.TenantID, run.ID)
		if err != nil {
			http.Error(w, "等待节点读取失败", 503)
			return
		}
		_ = json.NewEncoder(w).Encode(items)
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "请求方法不支持", 405)
		return
	}
	if !actor.Can(perm.FlowRun) || !actor.Can(perm.DeviceControl) {
		http.Error(w, "无权确认人工节点", 403)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 128<<10)
	var request struct {
		ID      string          `json:"id"`
		Version int64           `json:"version"`
		Output  json.RawMessage `json:"output"`
	}
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if decoder.Decode(&request) != nil || decoder.Decode(new(any)) != io.EOF {
		http.Error(w, "确认参数无效", 400)
		return
	}
	node, err := db.GetWait(r.Context(), actor.TenantID, request.ID)
	if err != nil || node.RunID != run.ID || node.Kind != "human" {
		http.Error(w, "人工节点不存在", 404)
		return
	}
	node, err = db.ResolveWait(r.Context(), actor.TenantID, node.ID, request.Version, request.Output, auditActor(actor))
	if err != nil {
		http.Error(w, "节点已结束、过期或版本变化", 409)
		return
	}
	_ = json.NewEncoder(w).Encode(node)
}
func handleWorkflowCallback(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "请求方法不支持", 405)
		return
	}
	token := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
	r.Body = http.MaxBytesReader(w, r.Body, 64<<10)
	var output json.RawMessage
	decoder := json.NewDecoder(r.Body)
	if decoder.Decode(&output) != nil || decoder.Decode(new(any)) != io.EOF {
		http.Error(w, "回调内容无效", 400)
		return
	}
	if _, err := db.CallbackWait(r.Context(), token, output); err != nil {
		http.Error(w, "回调无效或节点已结束", 409)
		return
	}
	w.WriteHeader(204)
}
