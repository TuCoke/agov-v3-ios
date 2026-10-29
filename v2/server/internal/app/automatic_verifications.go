package app

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"regexp"
	"time"

	"autogov1/v2/business/verifiers"
	"autogov1/v2/core/execution"
	"autogov1/v2/core/identity/access"
	"autogov1/v2/core/operation"
)

// 只在启动期装配；规则内容和查询参数不通过公开接口返回。
var verificationRules []verifiers.Rule
var verificationCheckID = regexp.MustCompile(`^[A-Za-z0-9_-]{16,64}$`)

func initVerificationRules() error {
	path := os.Getenv("AUTOGO_V2_VERIFIERS_FILE")
	if path == "" {
		return nil
	}
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()
	body, err := io.ReadAll(io.LimitReader(file, (1<<20)+1))
	if err != nil || len(body) > 1<<20 {
		return fmt.Errorf("自动核对配置不可读取或超过限制")
	}
	var rules []verifiers.Rule
	dec := json.NewDecoder(bytes.NewReader(body))
	dec.DisallowUnknownFields()
	if dec.Decode(&rules) != nil || dec.Decode(new(any)) != io.EOF || len(rules) > 256 {
		return fmt.Errorf("自动核对配置无效")
	}
	seen := map[string]bool{}
	automatic := map[string]bool{}
	for _, rule := range rules {
		if err := rule.Validate(); err != nil {
			return err
		}
		if rule.Polling != nil {
			if _, err := rule.Plan(); err != nil {
				return err
			}
		}
		key := rule.TenantID + "\x00" + rule.ID
		if seen[key] {
			return fmt.Errorf("同一租户不能重复注册核对规则")
		}
		seen[key] = true
		if rule.Polling != nil && rule.Polling.OnCompleted {
			flowKey := rule.TenantID + "\x00" + rule.Flow + "\x00" + rule.FlowRevision
			if automatic[flowKey] {
				return fmt.Errorf("同一租户及流程版本只能配置一条完成后自动核对规则")
			}
			automatic[flowKey] = true
		}
		def, ok := operations.Registry.GetFor(rule.TenantID, rule.Capability)
		if !ok || !def.ReadOnly || def.DynamicTarget || def.Version != rule.CapabilityVersion || def.TargetKind != rule.Target.Kind || def.TargetID != rule.Target.ID || rule.Target.Kind == "device" {
			return fmt.Errorf("核对规则需要固定版本、只读且非设备目标的已注册工具")
		}
	}
	verificationRules = rules
	dispatchQ.PlanVerification = planDispatchVerification
	return nil
}

func planDispatchVerification(p operation.Principal, run execution.Run) ([]execution.VerificationPlan, error) {
	plans := []execution.VerificationPlan{}
	run.State = execution.Completed
	for _, rule := range verificationRules {
		if rule.Polling == nil || !rule.Polling.OnCompleted || !rule.Matches(run, run.Snapshot) {
			continue
		}
		def, ok := operations.Registry.GetFor(p.TenantID, rule.Capability)
		if !ok || p.ActorID == "" || p.Anonymous || !p.Can(string(perm.AuditView)) || !p.Can(string(perm.DeviceView)) || !p.Can(string(perm.FlowRun)) || !p.Can(string(perm.DeviceControl)) || !p.Can(string(perm.ToolInvoke)) || !p.Can(def.Permission) {
			return nil, fmt.Errorf("流程已配置完成后自动核对，需要实名用户及相应工具和审计权限")
		}
		plan, err := rule.Plan()
		if err != nil {
			return nil, err
		}
		plans = append(plans, plan)
	}
	return plans, nil
}

// handleAutomaticVerifications 不接收 URL、工具参数或预期结论，避免核对入口成为任意工具代理。
func handleAutomaticVerifications(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	actor := identityOf(r.Context())
	if !actor.Can(perm.AuditView) {
		http.Error(w, "无权访问业务核对", 403)
		return
	}
	run, err := db.GetRun(r.Context(), actor.TenantID, r.URL.Query().Get("runId"))
	if err != nil || !visibleRun(actor, run) {
		http.Error(w, "运行不存在或无权访问", 404)
		return
	}
	if r.Method != http.MethodGet && r.Method != http.MethodPost {
		http.Error(w, "请求方法不支持", 405)
		return
	}
	if run.State != execution.Completed {
		http.Error(w, "仅允许核对执行结束且待验证的运行", 409)
		return
	}
	snapshot, err := db.GetRunSnapshot(r.Context(), actor.TenantID, run.ID)
	if err != nil {
		if r.Method == http.MethodGet && errors.Is(err, execution.ErrNotFound) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte("[]"))
			return
		}
		http.Error(w, "无法读取固定流程版本", 503)
		return
	}
	if operations == nil {
		http.Error(w, "工具服务未就绪", 503)
		return
	}
	if r.Method == http.MethodGet {
		type summary struct {
			ID         string `json:"id"`
			Version    string `json:"version"`
			Background bool   `json:"background"`
		}
		items := []summary{}
		for _, rule := range verificationRules {
			def, ok := operations.Registry.GetFor(actor.TenantID, rule.Capability)
			if rule.Matches(run, snapshot) && ok && actor.Can(perm.Point(def.Permission)) {
				items = append(items, summary{rule.ID, rule.Version, rule.Polling != nil})
			}
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(items)
		return
	}
	if actor.UserID == "" || !actor.Can(perm.FlowRun) || !actor.Can(perm.DeviceControl) || !actor.Can(perm.ToolInvoke) {
		http.Error(w, "需要用户登录及流程、设备、工具权限", 403)
		return
	}
	var input struct {
		RuleID  string `json:"ruleId"`
		Version int64  `json:"version"`
		CheckID string `json:"checkId"`
	}
	r.Body = http.MaxBytesReader(w, r.Body, 4096)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if dec.Decode(&input) != nil || dec.Decode(new(any)) != io.EOF || input.Version < 0 || input.Version >= 1000 || !verificationCheckID.MatchString(input.CheckID) {
		http.Error(w, "核对参数无效", 400)
		return
	}
	var chosen *verifiers.Rule
	for i := range verificationRules {
		rule := &verificationRules[i]
		if rule.ID == input.RuleID && rule.Matches(run, snapshot) {
			chosen = rule
			break
		}
	}
	if chosen == nil {
		http.Error(w, "规则不存在或不适用于当前流程版本", 404)
		return
	}
	rule := *chosen
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	principal := actor.OperationPrincipal()
	// 先检查版本，防止已知过期的请求仍占用第三方查询预算。
	previous, err := db.RunVerifications(ctx, actor.TenantID, run.ID)
	if err != nil {
		http.Error(w, "核对记录不可读取", 503)
		return
	}
	current := int64(0)
	if len(previous) > 0 {
		current = previous[0].Version
	}
	if current != input.Version {
		for _, old := range previous {
			if old.Version == input.Version+1 && old.Source == "tool_rule" && old.ActorID == actor.UserID && old.RuleID == rule.ID && old.RuleDigest == rule.Digest() && old.CheckID == input.CheckID {
				w.Header().Set("Content-Type", "application/json")
				_ = json.NewEncoder(w).Encode(old)
				return
			}
		}
		http.Error(w, "核对版本已变化，请刷新", 409)
		return
	}
	value, err := evaluateBusinessVerification(ctx, run, rule, principal, input.CheckID, input.Version)
	if err != nil {
		var failure *verificationQueryError
		if errors.As(err, &failure) {
			http.Error(w, failure.Error(), failure.Status)
		} else {
			http.Error(w, "业务核对暂不可用", 503)
		}
		return
	}
	value, err = db.SaveVerification(ctx, value, input.Version)
	if err != nil {
		http.Error(w, "核对版本或证据已变化，未覆盖原记录；请刷新", 409)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(value)
}
