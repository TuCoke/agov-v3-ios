package app

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"sync"
	"time"

	"autogov1/v2/business/verifiers"
	"autogov1/v2/core/execution"
	"autogov1/v2/core/identity/access"
)

func handleVerificationJobs(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	actor := identityOf(r.Context())
	if !actor.Can(perm.AuditView) {
		http.Error(w, "无权查看后台核对", 403)
		return
	}
	run, err := db.GetRun(r.Context(), actor.TenantID, r.URL.Query().Get("runId"))
	if err != nil || !visibleRun(actor, run) {
		http.Error(w, "运行不存在或无权访问", 404)
		return
	}
	if r.Method == http.MethodGet {
		if id := r.URL.Query().Get("jobId"); id != "" {
			items, err := db.VerificationJobEvents(r.Context(), actor.TenantID, run.ID, id)
			if err != nil {
				http.Error(w, "后台核对历史暂不可读", 503)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(items)
			return
		}
		items, err := db.RunVerificationJobs(r.Context(), actor.TenantID, run.ID)
		if err != nil {
			http.Error(w, "后台核对记录暂不可读", 503)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(items)
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "请求方法不支持", 405)
		return
	}
	if actor.UserID == "" || !actor.Can(perm.FlowRun) || !actor.Can(perm.DeviceControl) || !actor.Can(perm.ToolInvoke) {
		http.Error(w, "需要实名用户及流程、设备、工具权限", 403)
		return
	}
	var input struct {
		Action    string `json:"action"`
		RuleID    string `json:"ruleId"`
		RequestID string `json:"requestId"`
		ID        string `json:"id"`
		Version   int64  `json:"version"`
	}
	r.Body = http.MaxBytesReader(w, r.Body, 4096)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if dec.Decode(&input) != nil || dec.Decode(new(any)) != io.EOF {
		http.Error(w, "核对预约参数无效", 400)
		return
	}
	if input.Action == "cancel" {
		if err := db.CancelVerificationJob(r.Context(), actor.TenantID, run.ID, input.ID, actor.UserID, input.Version); err != nil {
			http.Error(w, "核对预约已结束或版本变化，请刷新", 409)
			return
		}
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if input.Action != "create" || !verificationCheckID.MatchString(input.RequestID) || input.Version < 0 || input.Version >= 1000 {
		http.Error(w, "核对预约参数无效", 400)
		return
	}
	snapshot, err := db.GetRunSnapshot(r.Context(), actor.TenantID, run.ID)
	if err != nil {
		http.Error(w, "运行快照不可读取", 503)
		return
	}
	var selected *verifiers.Rule
	for i := range verificationRules {
		rule := &verificationRules[i]
		if rule.ID == input.RuleID && rule.Polling != nil && rule.Matches(run, snapshot) {
			selected = rule
			break
		}
	}
	if selected == nil {
		http.Error(w, "规则未配置后台核对或不适用于当前运行", 404)
		return
	}
	if operations == nil {
		http.Error(w, "工具服务尚未就绪", 503)
		return
	}
	def, ok := operations.Registry.GetFor(actor.TenantID, selected.Capability)
	if !ok || !actor.Can(perm.Point(def.Permission)) {
		http.Error(w, "无权使用核对工具", 403)
		return
	}
	plan, err := selected.Plan()
	if err != nil {
		http.Error(w, "核对策略无效", 409)
		return
	}
	job, err := db.CreateVerificationJob(r.Context(), run, actor.OperationPrincipal(), plan, input.RequestID, input.Version)
	if err != nil {
		if errors.Is(err, execution.ErrConflict) || errors.Is(err, execution.ErrDispatchCapacity) {
			http.Error(w, "已有核对在处理、版本变化或预约容量已满，请刷新", 409)
		} else {
			http.Error(w, "后台核对预约未完成，请使用相同 requestId 重试", 503)
		}
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(job)
}

// startVerificationJobs 不依赖手机在线；只读业务查询仍复核当前设备归属和用户权限。
func startVerificationJobs(ctx context.Context) <-chan struct{} {
	done := make(chan struct{})
	go func() {
		defer close(done)
		var workers sync.WaitGroup
		for i := 0; i < 2; i++ {
			workers.Add(1)
			go func() { defer workers.Done(); verificationJobLoop(ctx) }()
		}
		workers.Wait()
	}()
	return done
}

func verificationJobLoop(ctx context.Context) {
	owner := "verification-worker-" + rand.Text()
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()
	for {
		if ctx.Err() != nil {
			return
		}
		claimCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
		lease, err := db.ClaimVerificationJob(claimCtx, owner)
		cancel()
		if err != nil && ctx.Err() == nil {
			log.Print("后台核对领取未完成，将稍后重试")
		}
		if err == nil && lease != nil {
			processVerificationJob(ctx, *lease)
			continue
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func processVerificationJob(parent context.Context, lease execution.VerificationJobLease) {
	defer func() {
		if recover() != nil {
			log.Print("后台核对本轮异常，保留持久预约待恢复")
		}
	}()
	budget := time.Duration(lease.Job.Deadline-lease.Job.UpdatedAt) * time.Millisecond
	if budget > 45*time.Second {
		budget = 45 * time.Second
	}
	ctx, cancel := context.WithTimeout(parent, budget)
	defer cancel()
	job := lease.Job
	observedOperation := ""
	complete := func(value *execution.Verification, code string, stop bool) {
		if ctx.Err() != nil {
			return
		} // 留待租约到期回收，不能绕过停机取消继续调用。
		if _, err := db.CompleteVerificationAttempt(ctx, lease, value, observedOperation, code, stop); err != nil {
			log.Print("后台核对本轮提交未完成，保留持久预约待恢复")
		}
	}
	var rule verifiers.Rule
	if json.Unmarshal(job.Plan.Rule, &rule) != nil || rule.Digest() != job.RuleDigest {
		complete(nil, "definition_changed", true)
		return
	}
	current := false
	for _, configured := range verificationRules {
		if configured.TenantID == job.TenantID && configured.ID == job.RuleID && configured.Digest() == job.RuleDigest {
			current = true
			break
		}
	}
	if !current {
		complete(nil, "definition_changed", true)
		return
	}
	run, err := db.GetRun(ctx, job.TenantID, job.RunID)
	if err != nil {
		complete(nil, "query_failed", false)
		return
	}
	if run.State != execution.Completed {
		complete(nil, "run_changed", true)
		return
	}
	previous, err := db.RunVerifications(ctx, job.TenantID, job.RunID)
	if err != nil {
		complete(nil, "query_failed", false)
		return
	}
	version := int64(0)
	if len(previous) > 0 {
		version = previous[0].Version
	}
	if version != job.ExpectedVersion {
		complete(nil, "manual_changed", true)
		return
	}
	// 每轮查询使用独立且可追溯的逻辑标识，过期轮次不会复用上一轮的旧业务结果。
	checkID := execution.VerificationAttemptID(job)
	value, err := evaluateBusinessVerification(ctx, run, rule, job.Principal, checkID, job.ExpectedVersion)
	observedOperation = value.OperationID
	if err != nil {
		var failure *verificationQueryError
		if errors.As(err, &failure) {
			complete(nil, failure.Code, !failure.Retry)
		} else {
			complete(nil, "query_failed", false)
		}
		return
	}
	complete(&value, "", false)
}
