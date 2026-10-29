package app

import (
	"context"
	"encoding/json"
	"time"

	"autogov1/v2/business/verifiers"
	"autogov1/v2/core/artifact"
	"autogov1/v2/core/execution"
	"autogov1/v2/core/identity/access"
	"autogov1/v2/core/operation"
)

type verificationQueryError struct {
	Code   string
	Status int
	Retry  bool
}

func (e *verificationQueryError) Error() string {
	switch e.Code {
	case "permission_revoked":
		return "当前身份或资源权限已变化，未登记业务结论"
	case "definition_changed":
		return "核对规则或工具版本已变化，未登记业务结论"
	case "run_changed":
		return "运行状态或固定流程版本不符，未登记业务结论"
	case "invalid_result":
		return "工具结果不符合核对契约，未登记业务结论"
	case "expired_output":
		return "查询结果已超过有效期，请发起新的核对请求"
	case "evidence_failed":
		return "核对证据保存失败，未登记业务结论"
	default:
		return "查询尚未成功返回，未登记业务结论，请查看工具操作记录"
	}
}

// evaluateBusinessVerification 供交互查询和后台轮询共用，统一授权、工具调用和证据边界。
// 它只准备核对值；调用方负责把结论与自己的状态变更一同提交。
func evaluateBusinessVerification(ctx context.Context, run execution.Run, rule verifiers.Rule, p operation.Principal, checkID string, expected int64) (execution.Verification, error) {
	var empty execution.Verification
	if err := rule.Validate(); err != nil {
		return empty, &verificationQueryError{"definition_changed", 409, false}
	}
	if operations == nil {
		return empty, &verificationQueryError{"query_failed", 503, true}
	}
	def, ok := operations.Registry.GetFor(p.TenantID, rule.Capability)
	if !ok || !def.ReadOnly || def.DynamicTarget || def.Version != rule.CapabilityVersion || def.TargetKind != rule.Target.Kind || def.TargetID != rule.Target.ID || rule.Target.Kind == "device" {
		return empty, &verificationQueryError{"definition_changed", 409, false}
	}
	authorized := func() bool {
		actor, err := currentPrincipal(ctx, p)
		return err == nil && actor.UserID != "" && visibleRun(actor, run) && actor.Can(perm.AuditView) && actor.Can(perm.FlowRun) && actor.Can(perm.DeviceControl) && actor.Can(perm.ToolInvoke) && actor.Can(perm.Point(def.Permission))
	}
	if !authorized() {
		return empty, &verificationQueryError{"permission_revoked", 403, false}
	}
	snapshot, err := db.GetRunSnapshot(ctx, run.TenantID, run.ID)
	if err != nil {
		return empty, &verificationQueryError{"query_failed", 503, true}
	}
	if p.TenantID != run.TenantID || !rule.Matches(run, snapshot) {
		return empty, &verificationQueryError{"run_changed", 409, false}
	}
	request, err := rule.Query(run, execution.VerificationOperationKey(p.TenantID, run.ID, p.ActorID, rule.Digest(), expected, checkID))
	if err != nil {
		return empty, &verificationQueryError{"invalid_result", 422, false}
	}
	ctx = execution.WithRun(operation.WithPrincipal(ctx, p), run.TenantID, run.ID)
	result, err := operations.Execute(ctx, p, request)
	empty.OperationID = result.Operation.ID
	if err != nil || result.Operation.State != operation.Succeeded {
		return empty, &verificationQueryError{"query_failed", 503, true}
	}
	if age := time.Now().UnixMilli() - result.Operation.UpdatedAt; age < 0 || age > int64(rule.MaxAgeSeconds)*1000 {
		return empty, &verificationQueryError{"expired_output", 409, true}
	}
	verdict, err := rule.Judge(ctx, run, result.Output)
	if err != nil {
		return empty, &verificationQueryError{"invalid_result", 422, false}
	}
	if !authorized() {
		return empty, &verificationQueryError{"permission_revoked", 403, false}
	}
	evidence, err := execution.NewSnapshot("business_verification", rule, result.Output, map[string]string{"operationId": result.Operation.ID, "ruleDigest": rule.Digest(), "verdict": verdict})
	if err != nil {
		return empty, &verificationQueryError{"evidence_failed", 503, true}
	}
	body, err := json.Marshal(evidence)
	if err != nil {
		return empty, &verificationQueryError{"evidence_failed", 503, true}
	}
	metadata, err := artifacts.Save(ctx, artifact.Metadata{TenantID: run.TenantID, ActorID: p.ActorID, RunID: run.ID, DeviceID: run.DeviceID, MediaType: "application/json"}, body)
	if err != nil {
		return empty, &verificationQueryError{"evidence_failed", 503, true}
	}
	return execution.Verification{TenantID: run.TenantID, RunID: run.ID, RunVersion: run.Version, ActorID: p.ActorID, Source: "tool_rule", Verdict: verdict, RuleID: rule.ID, RuleVersion: rule.Version, RuleDigest: rule.Digest(), OperationID: result.Operation.ID, CheckID: checkID, Note: "已按固定版本规则核对工具查询结果", Evidence: []execution.VerificationEvidence{{ID: metadata.ID, SHA256: metadata.SHA256}}}, nil
}
