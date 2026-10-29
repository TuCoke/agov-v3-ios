package store

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"autogov1/v2/capability"
	"autogov1/v2/core/artifact"
	"autogov1/v2/core/execution"
	"autogov1/v2/core/operation"
)

// 仅编写数据库事务、恢复和人工版本保护断言，本轮不运行测试或迁移。
func backgroundPlan() execution.VerificationPlan {
	body := json.RawMessage(`{"id":"publication","version":"1","tenantId":"tenant","flow":"固定流程","flowRevision":"revision","capability":"publication.query","capabilityVersion":"1","maxAgeSeconds":60,"target":{"kind":"http","id":"business"},"input":{},"bindings":{"runId":"runId"},"correlate":{"/runId":"runId"},"success":[{"pointer":"/status","equals":"published"}],"failure":[{"pointer":"/status","equals":"rejected"}],"polling":{"onCompleted":true,"intervalSeconds":5,"maxAttempts":3,"deadlineSeconds":3600,"delaySeconds":0}}`)
	sum := sha256.Sum256(body)
	return execution.VerificationPlan{RuleID: "publication", RuleDigest: hex.EncodeToString(sum[:]), Rule: body, IntervalSeconds: 5, MaxAttempts: 3, DeadlineSeconds: 3600}
}

func completedVerificationRun(t *testing.T, db *DB) execution.Run {
	t.Helper()
	ctx := context.Background()
	run := createDurableRun(t, db, "tenant", "verification-run")
	lease, err := db.ClaimDispatch(ctx, run.TenantID, run.ID, "phone-worker", 32, 8)
	if err != nil {
		t.Fatal(err)
	}
	if err := db.FinishDispatch(ctx, lease, execution.Completed, 1, execution.Outcome{StopReason: "flow_returned", SuccessBy: "none"}); err != nil {
		t.Fatal(err)
	}
	run, err = db.GetRun(ctx, run.TenantID, run.ID)
	if err != nil {
		t.Fatal(err)
	}
	return run
}

func verificationReservation(t *testing.T) (*DB, execution.Run, execution.VerificationJob) {
	t.Helper()
	db := durableRunDB(t)
	run := completedVerificationRun(t, db)
	p := operation.Principal{TenantID: run.TenantID, ActorID: "user", Permissions: []string{"query"}}
	job, err := db.CreateVerificationJob(context.Background(), run, p, backgroundPlan(), "request-abcdefghijkl", 0)
	if err != nil {
		t.Fatal(err)
	}
	return db, run, job
}

func claimedVerification(t *testing.T, db *DB, owner string) execution.VerificationJobLease {
	t.Helper()
	lease, err := db.ClaimVerificationJob(context.Background(), owner)
	if err != nil || lease == nil {
		t.Fatalf("领取核对失败: %v", err)
	}
	return *lease
}

func verificationResult(t *testing.T, db *DB, run execution.Run, lease execution.VerificationJobLease, verdict string) execution.Verification {
	t.Helper()
	ctx := context.Background()
	if err := db.InitOperations(ctx); err != nil {
		t.Fatal(err)
	}
	service := operation.New(db, 2)
	t.Cleanup(func() { _ = service.Shutdown(context.Background()) })
	def := capability.Definition{Name: "publication.query", Version: "1", TargetKind: "http", TargetID: "business", Permission: "query", ReadOnly: true, TimeoutMS: 1000, InputSchema: json.RawMessage(`{"type":"object"}`)}
	if err := service.Register(def, func(json.RawMessage) error { return nil }, func(context.Context, operation.Principal, json.RawMessage) (json.RawMessage, error) {
		return json.RawMessage(`{"status":"pending"}`), nil
	}); err != nil {
		t.Fatal(err)
	}
	check := execution.VerificationAttemptID(lease.Job)
	key := execution.VerificationOperationKey(run.TenantID, run.ID, "user", lease.Job.RuleDigest, lease.Job.ExpectedVersion, check)
	result, err := service.Execute(ctx, lease.Job.Principal, operation.Request{Capability: def.Name, Target: operation.Target{Kind: "http", ID: "business"}, Input: json.RawMessage(`{}`), IdempotencyKey: key})
	if err != nil || result.Operation.State != operation.Succeeded {
		t.Fatalf("模拟只读查询失败: %v", err)
	}
	file, err := (artifact.Service{Repository: db, Blobs: ArtifactBlobs{DB: db}}).Save(ctx, artifact.Metadata{TenantID: run.TenantID, RunID: run.ID, DeviceID: run.DeviceID, ActorID: "user", MediaType: "application/json"}, []byte(`{"status":"pending"}`))
	if err != nil {
		t.Fatal(err)
	}
	return execution.Verification{TenantID: run.TenantID, RunID: run.ID, RunVersion: run.Version, ActorID: "user", Source: "tool_rule", Verdict: verdict, RuleID: lease.Job.RuleID, RuleVersion: "1", RuleDigest: lease.Job.RuleDigest, OperationID: result.Operation.ID, CheckID: check, Note: "只读查询核对", Evidence: []execution.VerificationEvidence{{ID: file.ID, SHA256: file.SHA256}}}
}

func TestVerificationReservationIdempotencyAndTenantScope(t *testing.T) {
	db, run, job := verificationReservation(t)
	ctx := context.Background()
	replayed, err := db.CreateVerificationJob(ctx, run, job.Principal, job.Plan, "request-abcdefghijkl", 0)
	if err != nil || replayed.ID != job.ID {
		t.Fatalf("重复预约未返回原记录: %v", err)
	}
	if _, err := db.CreateVerificationJob(ctx, run, job.Principal, job.Plan, "another-request", 0); !errors.Is(err, execution.ErrConflict) {
		t.Fatalf("同一运行出现并行核对: %v", err)
	}
	items, err := db.RunVerificationJobs(ctx, "other-tenant", run.ID)
	if err != nil || len(items) != 0 {
		t.Fatalf("跨租户读取核对预约: %v", err)
	}
	lease := claimedVerification(t, db, "worker-one")
	if duplicate, err := db.ClaimVerificationJob(ctx, "worker-two"); err != nil || duplicate != nil {
		t.Fatalf("两个执行者持有同一预约: %v", err)
	}
	if err := db.CancelVerificationJob(ctx, run.TenantID, run.ID, job.ID, "operator", lease.Job.Version); err != nil {
		t.Fatal(err)
	}
	if _, err := db.CompleteVerificationAttempt(ctx, lease, nil, "", "query_failed", false); !errors.Is(err, execution.ErrDispatchLeaseLost) {
		t.Fatalf("取消后的执行者写入结果: %v", err)
	}
}

func TestVerificationLeaseExpiryFencesOldWorker(t *testing.T) {
	db, _, job := verificationReservation(t)
	ctx := context.Background()
	old := claimedVerification(t, db, "worker-one")
	if _, err := db.db.Exec(`UPDATE verification_jobs SET lease_until=0 WHERE tenant_id=? AND id=?`, job.TenantID, job.ID); err != nil {
		t.Fatal(err)
	}
	current := claimedVerification(t, db, "worker-two")
	if current.Job.Attempts != 2 || current.Token == old.Token {
		t.Fatal("新轮次未更换租约")
	}
	if _, err := db.CompleteVerificationAttempt(ctx, old, nil, "", "query_failed", false); !errors.Is(err, execution.ErrDispatchLeaseLost) {
		t.Fatalf("旧查询覆盖新执行者: %v", err)
	}
	next, err := db.CompleteVerificationAttempt(ctx, current, nil, "", "query_failed", false)
	if err != nil || next.State != "queued" || next.NextAt <= next.UpdatedAt {
		t.Fatalf("未按间隔重新预约: %+v %v", next, err)
	}
}

func TestVerificationAndPollingStateCommitTogether(t *testing.T) {
	db, run, _ := verificationReservation(t)
	ctx := context.Background()
	lease := claimedVerification(t, db, "worker")
	value := verificationResult(t, db, run, lease, "confirmed")
	if _, err := db.db.Exec(`CREATE TRIGGER reject_verification_complete BEFORE INSERT ON verification_job_events WHEN NEW.state='confirmed' BEGIN SELECT RAISE(ABORT,'模拟核对事件写入失败'); END`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.CompleteVerificationAttempt(ctx, lease, &value, value.OperationID, "", false); err == nil {
		t.Fatal("事件写入失败被忽略")
	}
	versions, err := db.RunVerifications(ctx, run.TenantID, run.ID)
	if err != nil || len(versions) != 0 {
		t.Fatalf("核对结论没有回滚: %v", err)
	}
	if _, err := db.db.Exec(`DROP TRIGGER reject_verification_complete`); err != nil {
		t.Fatal(err)
	}
	job, err := db.CompleteVerificationAttempt(ctx, lease, &value, value.OperationID, "", false)
	if err != nil || job.State != "confirmed" || job.ExpectedVersion != 1 {
		t.Fatalf("核对未原子完成: %+v %v", job, err)
	}
}

func TestManualVerificationStopsPollingWithoutOverwrite(t *testing.T) {
	db, run, _ := verificationReservation(t)
	ctx := context.Background()
	lease := claimedVerification(t, db, "worker")
	value := verificationResult(t, db, run, lease, "inconclusive")
	manual := execution.Verification{TenantID: run.TenantID, RunID: run.ID, RunVersion: run.Version, ActorID: "human", Source: "human", Verdict: "confirmed", Note: "人工核对业务现场", Evidence: value.Evidence}
	if _, err := db.SaveVerification(ctx, manual, 0); err != nil {
		t.Fatal(err)
	}
	jobs, err := db.RunVerificationJobs(ctx, run.TenantID, run.ID)
	if err != nil || len(jobs) != 1 || jobs[0].State != "stopped" || jobs[0].ErrorCode != "manual_changed" {
		t.Fatalf("人工签署没有同步停止后台: %+v %v", jobs, err)
	}
	if _, err := db.CompleteVerificationAttempt(ctx, lease, &value, value.OperationID, "", false); !errors.Is(err, execution.ErrDispatchLeaseLost) {
		t.Fatalf("原执行者仍能覆盖人工结论: %v", err)
	}
	items, err := db.RunVerifications(ctx, run.TenantID, run.ID)
	if err != nil || len(items) != 1 || items[0].ActorID != "human" {
		t.Fatalf("人工版本被改写: %v", err)
	}
}

func TestCompletedDispatchCannotLoseAutomaticVerification(t *testing.T) {
	db := durableRunDB(t)
	ctx := context.Background()
	run := execution.Run{TenantID: "tenant", ID: "auto-run", BatchID: "auto-batch", DeviceID: "shared-phone", Flow: "固定流程", Steps: 1, Dispatch: &execution.DispatchSpec{Kind: "workflow", Owner: "origin", Principal: operation.Principal{TenantID: "tenant", ActorID: "user"}, Payload: json.RawMessage(`{}`), ExpiresAt: time.Now().Add(time.Hour).UnixMilli(), Verifications: []execution.VerificationPlan{backgroundPlan()}}}
	if _, _, err := db.CreateBatch(ctx, []execution.Run{run}, "auto-batch", strings.Repeat("a", 64)); err != nil {
		t.Fatal(err)
	}
	lease, err := db.ClaimDispatch(ctx, run.TenantID, run.ID, "phone-worker", 32, 8)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.db.Exec(`CREATE TRIGGER reject_auto_reservation BEFORE INSERT ON verification_jobs BEGIN SELECT RAISE(ABORT,'模拟后台预约失败'); END`); err != nil {
		t.Fatal(err)
	}
	outcome := execution.Outcome{StopReason: "flow_returned", SuccessBy: "none"}
	if err := db.FinishDispatch(ctx, lease, execution.Completed, 1, outcome); err == nil {
		t.Fatal("预约失败仍提交手机任务终态")
	}
	current, err := db.GetRun(ctx, run.TenantID, run.ID)
	if err != nil || current.State != execution.Running {
		t.Fatalf("运行状态未回滚: %v", err)
	}
	if _, err := db.db.Exec(`DROP TRIGGER reject_auto_reservation`); err != nil {
		t.Fatal(err)
	}
	if err := db.FinishDispatch(ctx, lease, execution.Completed, 1, outcome); err != nil {
		t.Fatal(err)
	}
	jobs, err := db.RunVerificationJobs(ctx, run.TenantID, run.ID)
	if err != nil || len(jobs) != 1 || jobs[0].State != "queued" {
		t.Fatalf("完成后核对预约缺失: %v", err)
	}
}
