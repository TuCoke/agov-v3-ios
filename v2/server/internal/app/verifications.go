package app

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"time"

	"autogov1/v2/business/verifiers"
	"autogov1/v2/core/artifact"
	"autogov1/v2/core/execution"
	"autogov1/v2/core/identity/access"
)

// handleRunVerifications 的结论独立于执行终态，人工确认不会解除未知动作隔离。
func handleRunVerifications(w http.ResponseWriter, r *http.Request) {
	actor := identityOf(r.Context())
	if !actor.Can(perm.AuditView) {
		http.Error(w, "无权查看业务核对", 403)
		return
	}
	run, err := db.GetRun(r.Context(), actor.TenantID, r.URL.Query().Get("runId"))
	if err != nil || !visibleRun(actor, run) {
		http.Error(w, "运行不存在或无权访问", 404)
		return
	}
	w.Header().Set("Cache-Control", "private, no-store")
	w.Header().Set("Content-Type", "application/json")
	switch r.Method {
	case http.MethodGet:
		items, err := db.RunVerifications(r.Context(), actor.TenantID, run.ID)
		if err != nil {
			http.Error(w, "核对记录读取失败", 503)
			return
		}
		_ = json.NewEncoder(w).Encode(items)
	case http.MethodPost:
		// 人工核对必须有实际用户身份，应用令牌和匿名入口不能代替核对人签署。
		if actor.UserID == "" || !actor.Can(perm.DeviceControl) || !actor.Can(perm.FlowRun) {
			http.Error(w, "需要用户登录及流程执行、设备控制权限", 403)
			return
		}
		var input struct {
			Version  int64    `json:"version"`
			Verdict  string   `json:"verdict"`
			Note     string   `json:"note"`
			Evidence []string `json:"evidence"`
		}
		r.Body = http.MaxBytesReader(w, r.Body, 16<<10)
		decoder := json.NewDecoder(r.Body)
		decoder.DisallowUnknownFields()
		if decoder.Decode(&input) != nil || decoder.Decode(new(any)) != io.EOF || len(input.Evidence) < 1 || len(input.Evidence) > 20 {
			http.Error(w, "核对参数无效", 400)
			return
		}
		evidence := make([]artifact.Metadata, 0, len(input.Evidence))
		for _, id := range input.Evidence {
			item, err := db.GetArtifact(r.Context(), actor.TenantID, id)
			if err != nil || item.RunID != run.ID {
				http.Error(w, "证据不存在或已到期", 400)
				return
			}
			evidence = append(evidence, item)
		}
		value, err := verifiers.Manual(run, actor.UserID, input.Verdict, input.Note, evidence, time.Now())
		if err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		value, err = db.SaveVerification(r.Context(), value, input.Version)
		if err != nil {
			if errors.Is(err, execution.ErrConflict) {
				http.Error(w, "核对版本或证据已变化，请刷新", 409)
			} else {
				http.Error(w, "核对保存失败", 503)
			}
			return
		}
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(value)
	default:
		http.Error(w, "请求方法不支持", 405)
	}
}
