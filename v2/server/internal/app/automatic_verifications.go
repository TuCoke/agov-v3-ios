package app

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"regexp"
	"time"

	"autogov1/v2/business/verifiers"
	"autogov1/v2/core/artifact"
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
	for _, rule := range rules {
		if err := rule.Validate(); err != nil {
			return err
		}
		key := rule.TenantID + "\x00" + rule.ID
		if seen[key] {
			return fmt.Errorf("同一租户不能重复注册核对规则")
		}
		seen[key] = true
		def, ok := operations.Registry.GetFor(rule.TenantID, rule.Capability)
		if !ok || !def.ReadOnly || def.DynamicTarget || def.Version != rule.CapabilityVersion || def.TargetKind != rule.Target.Kind || def.TargetID != rule.Target.ID || rule.Target.Kind == "device" {
			return fmt.Errorf("核对规则需要固定版本、只读且非设备目标的已注册工具")
		}
	}
	verificationRules = rules
	return nil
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
			ID      string `json:"id"`
			Version string `json:"version"`
		}
		items := []summary{}
		for _, rule := range verificationRules {
			def, ok := operations.Registry.GetFor(actor.TenantID, rule.Capability)
			if rule.Matches(run, snapshot) && ok && actor.Can(perm.Point(def.Permission)) {
				items = append(items, summary{rule.ID, rule.Version})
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
	// 工具预约使用确定性键；相同 checkId、规则及前置版本的请求重试复用操作。
	keyBody, _ := json.Marshal([]any{actor.TenantID, run.ID, actor.UserID, rule.Digest(), input.Version, input.CheckID})
	sum := sha256.Sum256(keyBody)
	key := "verify:" + hex.EncodeToString(sum[:])
	request, err := rule.Query(run, key)
	if err != nil {
		http.Error(w, "无法绑定核对参数", 400)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	principal := actor.OperationPrincipal()
	ctx = operation.WithPrincipal(ctx, principal)
	def, ok := operations.Registry.GetFor(actor.TenantID, rule.Capability)
	if !ok || !def.ReadOnly || def.Version != rule.CapabilityVersion {
		http.Error(w, "工具版本已变化", 409)
		return
	}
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
	result, err := operations.Execute(ctx, principal, request)
	if err != nil || result.Operation.State != operation.Succeeded {
		http.Error(w, "查询尚未成功返回，未保存业务结论；请查看工具操作记录", 503)
		return
	}
	if age := time.Now().UnixMilli() - result.Operation.UpdatedAt; age < 0 || age > int64(rule.MaxAgeSeconds)*1000 {
		http.Error(w, "查询结果已超过规则有效期，请发起新的核对请求", 409)
		return
	}
	verdict, err := rule.Judge(ctx, run, result.Output)
	if err != nil {
		http.Error(w, "工具结果不符合核对契约，未保存业务结论", 422)
		return
	}
	// 查询结束后重新读取权限，不能使用请求开始时的权限签署延迟返回的结论。
	fresh, err := currentPrincipal(ctx, principal)
	if err != nil || !visibleRun(fresh, run) || !fresh.Can(perm.AuditView) || !fresh.Can(perm.FlowRun) || !fresh.Can(perm.DeviceControl) || !fresh.Can(perm.ToolInvoke) || !fresh.Can(perm.Point(def.Permission)) {
		http.Error(w, "权限已变化", 403)
		return
	}
	// 证据保存脱敏快照；原始工具输出仍由 Operation 加密存储，不复制凭据到文件。
	evidence, err := execution.NewSnapshot("business_verification", rule, result.Output, map[string]string{"operationId": result.Operation.ID, "ruleDigest": rule.Digest(), "verdict": verdict})
	if err != nil {
		http.Error(w, "核对证据快照创建失败", 503)
		return
	}
	body, err := json.Marshal(evidence)
	if err != nil {
		http.Error(w, "核对证据编码失败", 503)
		return
	}
	metadata, err := artifacts.Save(ctx, artifact.Metadata{TenantID: actor.TenantID, ActorID: actor.UserID, RunID: run.ID, DeviceID: run.DeviceID, MediaType: "application/json"}, body)
	if err != nil {
		http.Error(w, "核对证据保存失败，未登记结论", 503)
		return
	}
	value := execution.Verification{TenantID: actor.TenantID, RunID: run.ID, RunVersion: run.Version, ActorID: actor.UserID, Source: "tool_rule", Verdict: verdict, RuleID: rule.ID, RuleVersion: rule.Version, RuleDigest: rule.Digest(), OperationID: result.Operation.ID, CheckID: input.CheckID, Note: "已按固定版本规则核对工具查询结果", Evidence: []execution.VerificationEvidence{{ID: metadata.ID, SHA256: metadata.SHA256}}}
	value, err = db.SaveVerification(ctx, value, input.Version)
	if err != nil {
		http.Error(w, "核对版本或证据已变化，未覆盖原记录；请刷新", 409)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(value)
}
