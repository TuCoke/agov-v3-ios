package app

import (
	"autogov1/v2/core/execution"
	"autogov1/v2/core/identity/access"
	"autogov1/v2/core/operation"
	"autogov1/v2/protocol/compat"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// verifyKernelRuntime 是只读核对：新连接、实际映像摘要、版本及命令响应都必须一致。
func verifyKernelRuntime(ctx context.Context, record execution.KernelUpdate) (string, error) {
	session, identity, connected, ok := h.KernelConnection(record.TenantID, record.DeviceID)
	if !ok || session == record.OldSession || identity.Version != record.Version || identity.SHA256 != record.SHA256 || time.Since(connected) < 5*time.Second {
		return "", fmt.Errorf("目标内核尚未稳定重连")
	}
	reply, err := h.QueryContext(ctx, record.DeviceID, &proto.Cmd{Cmd: "kernel_info"}, 5*time.Second)
	if err != nil || !reply.OK {
		return "", fmt.Errorf("新版内核尚未通过响应检查")
	}
	var actual struct {
		Version string `json:"version"`
		SHA256  string `json:"sha256"`
	}
	if json.Unmarshal(reply.Data, &actual) != nil || actual.Version != record.Version || actual.SHA256 != record.SHA256 {
		return "", fmt.Errorf("实际内核身份与目标制品不一致")
	}
	current, _, _, ok := h.KernelConnection(record.TenantID, record.DeviceID)
	if !ok || current != session {
		return "", fmt.Errorf("核对期间设备连接已改变")
	}
	return session, nil
}

func waitKernelRuntime(ctx context.Context, record execution.KernelUpdate) (string, error) {
	waitCtx, cancel := context.WithTimeout(ctx, 150*time.Second)
	defer cancel()
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()
	for {
		if session, err := verifyKernelRuntime(waitCtx, record); err == nil {
			return session, nil
		}
		select {
		case <-waitCtx.Done():
			return "", waitCtx.Err()
		case <-ticker.C:
		}
	}
}

// handleKernelUpdates 核对入口不会重新下发升级命令，也不会自动解除设备未知隔离。
func handleKernelUpdates(w http.ResponseWriter, r *http.Request) {
	requestCtx, cancelRequest := context.WithTimeout(r.Context(), 8*time.Second)
	defer cancelRequest()
	r = r.WithContext(requestCtx)
	actor := identityOf(r.Context())
	if !actor.Can(perm.DeviceAdmin) || actor.TenantID == "" {
		http.Error(w, "无权管理内核升级", 403)
		return
	}
	visible := func(record execution.KernelUpdate) bool {
		profile, err := db.GetDevice(r.Context(), actor.TenantID, record.DeviceID)
		return err == nil && actor.CanTouchDevice(actor.TenantID, profile.Group)
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "private, no-store")
	if r.Method == http.MethodGet {
		if runID := r.URL.Query().Get("runId"); runID != "" {
			record, err := db.GetKernelUpdate(r.Context(), actor.TenantID, runID)
			if err != nil || !visible(record) {
				http.Error(w, "升级记录不存在或无权访问", 404)
				return
			}
			_ = json.NewEncoder(w).Encode(record)
			return
		}
		records, err := db.KernelUpdates(r.Context(), actor.TenantID, 200)
		if err != nil {
			http.Error(w, "升级记录读取失败", 503)
			return
		}
		out := []execution.KernelUpdate{}
		for _, record := range records {
			if visible(record) {
				out = append(out, record)
			}
		}
		_ = json.NewEncoder(w).Encode(out)
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "请求方法不支持", 405)
		return
	}
	record, err := db.GetKernelUpdate(r.Context(), actor.TenantID, r.URL.Query().Get("runId"))
	if err != nil || !visible(record) {
		http.Error(w, "升级记录不存在或无权访问", 404)
		return
	}
	if record.State == "verified" {
		_ = json.NewEncoder(w).Encode(record)
		return
	}
	checkCtx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
	defer cancel()
	session, err := verifyKernelRuntime(checkCtx, record)
	if err != nil {
		http.Error(w, "尚不能确认目标版本，请检查设备连接和运行版本", 409)
		return
	}
	if err := db.FinishKernelUpdate(operation.WithPrincipal(checkCtx, actor.OperationPrincipal()), actor.TenantID, record.RunID, "verified", session); err != nil {
		http.Error(w, "升级核对保存失败", 503)
		return
	}
	record, err = db.GetKernelUpdate(r.Context(), actor.TenantID, record.RunID)
	if err != nil {
		http.Error(w, "升级记录读取失败", 503)
		return
	}
	_ = json.NewEncoder(w).Encode(record)
}
