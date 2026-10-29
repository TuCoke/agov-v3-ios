package store

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"strings"

	"autogov1/v2/core/execution"
	"autogov1/v2/core/operation"
)

func (d *DB) initVerificationJobs(ctx context.Context) error {
	for _, statement := range []string{
		`CREATE TABLE IF NOT EXISTS verification_jobs(tenant_id VARCHAR(64) NOT NULL,id VARCHAR(64) NOT NULL,run_id VARCHAR(96) NOT NULL,rule_id VARCHAR(128) NOT NULL,rule_digest VARCHAR(64) NOT NULL,state VARCHAR(24) NOT NULL,version BIGINT NOT NULL,attempts INT NOT NULL,expected_version BIGINT NOT NULL,next_at BIGINT NOT NULL,deadline BIGINT NOT NULL,created_at BIGINT NOT NULL,updated_at BIGINT NOT NULL,error_code VARCHAR(64) NOT NULL,operation_id VARCHAR(96) NOT NULL,request_key VARCHAR(96) NOT NULL,fingerprint VARCHAR(64) NOT NULL,owner VARCHAR(96) NOT NULL,token VARCHAR(96) NOT NULL,lease_until BIGINT NOT NULL,body LONGBLOB NOT NULL,PRIMARY KEY(tenant_id,id),UNIQUE(tenant_id,run_id,request_key))`,
		`CREATE TABLE IF NOT EXISTS verification_job_events(tenant_id VARCHAR(64) NOT NULL,job_id VARCHAR(64) NOT NULL,sequence BIGINT NOT NULL,state VARCHAR(24) NOT NULL,attempt INT NOT NULL,error_code VARCHAR(64) NOT NULL,operation_id VARCHAR(96) NOT NULL,at_ms BIGINT NOT NULL,PRIMARY KEY(tenant_id,job_id,sequence))`,
	} {
		if _, err := d.db.ExecContext(ctx, statement); err != nil {
			return err
		}
	}
	if err := d.ensureRuntimeIndex(ctx, "verification_jobs", "verification_job_due", "state,next_at,id"); err != nil {
		return err
	}
	if err := d.ensureRuntimeIndex(ctx, "verification_jobs", "verification_job_run", "tenant_id,run_id,state"); err != nil {
		return err
	}
	return d.ensureRuntimeIndex(ctx, "verification_jobs", "verification_job_lease", "state,tenant_id,lease_until")
}

type boundVerificationJob struct {
	Tenant    string
	ID        string
	Run       string
	Principal operation.Principal
	Plan      execution.VerificationPlan
}

const verificationJobColumns = `tenant_id,id,run_id,rule_id,rule_digest,state,version,attempts,expected_version,next_at,deadline,created_at,updated_at,error_code,operation_id,body`

func scanVerificationJob(row interface{ Scan(...any) error }) (execution.VerificationJob, error) {
	var job execution.VerificationJob
	var sealed []byte
	err := row.Scan(&job.TenantID, &job.ID, &job.RunID, &job.RuleID, &job.RuleDigest, &job.State, &job.Version, &job.Attempts, &job.ExpectedVersion, &job.NextAt, &job.Deadline, &job.CreatedAt, &job.UpdatedAt, &job.ErrorCode, &job.LastOperationID, &sealed)
	if err != nil {
		return job, err
	}
	plain, err := OpenSecret(sealed)
	if err != nil {
		return job, err
	}
	var bound boundVerificationJob
	if json.Unmarshal([]byte(plain), &bound) != nil || bound.Tenant != job.TenantID || bound.ID != job.ID || bound.Run != job.RunID || bound.Principal.TenantID != job.TenantID || bound.Principal.ActorID == "" || bound.Plan.RuleID != job.RuleID || bound.Plan.RuleDigest != job.RuleDigest {
		return job, execution.ErrConflict
	}
	if err := validateVerificationPlan(bound.Plan); err != nil {
		return job, err
	}
	job.Principal, job.Plan = bound.Principal, bound.Plan
	return job, nil
}

func validateVerificationPlan(plan execution.VerificationPlan) error {
	if plan.RuleID == "" || len(plan.RuleID) > 128 || len(plan.Rule) > 128<<10 || !json.Valid(plan.Rule) || plan.IntervalSeconds < 5 || plan.IntervalSeconds > 3600 || plan.MaxAttempts < 1 || plan.MaxAttempts > 100 || plan.DeadlineSeconds < 30 || plan.DeadlineSeconds > 7*86400 || plan.DelaySeconds < 0 || plan.DelaySeconds >= plan.DeadlineSeconds {
		return execution.ErrConflict
	}
	sum := sha256.Sum256(plan.Rule)
	if hex.EncodeToString(sum[:]) != plan.RuleDigest {
		return execution.ErrConflict
	}
	return nil
}

func (d *DB) CreateVerificationJob(ctx context.Context, run execution.Run, p operation.Principal, plan execution.VerificationPlan, key string, expected int64) (execution.VerificationJob, error) {
	tx, err := d.db.BeginTx(ctx, nil)
	if err != nil {
		return execution.VerificationJob{}, err
	}
	defer tx.Rollback()
	if err := d.dispatchGuard(ctx, tx); err != nil {
		return execution.VerificationJob{}, err
	}
	now, err := d.dispatchNow(ctx, tx)
	if err != nil {
		return execution.VerificationJob{}, err
	}
	job, err := d.createVerificationJobTx(ctx, tx, run, p, plan, key, expected, now, false)
	if err != nil {
		return job, err
	}
	return job, tx.Commit()
}

func (d *DB) createVerificationJobTx(ctx context.Context, tx *sql.Tx, run execution.Run, p operation.Principal, plan execution.VerificationPlan, key string, expected, now int64, automatic bool) (execution.VerificationJob, error) {
	var job execution.VerificationJob
	if err := validateVerificationPlan(plan); err != nil {
		return job, err
	}
	if p.TenantID != run.TenantID || p.ActorID == "" || p.Anonymous || key == "" || len(key) > 96 || expected < 0 || expected >= 1000 {
		return job, execution.ErrConflict
	}
	fingerprintBody, _ := json.Marshal([]any{p, plan.RuleDigest, expected})
	digest := sha256.Sum256(fingerprintBody)
	fingerprint := hex.EncodeToString(digest[:])
	var previousFingerprint string
	err := tx.QueryRowContext(ctx, `SELECT fingerprint FROM verification_jobs WHERE tenant_id=? AND run_id=? AND request_key=?`, run.TenantID, run.ID, key).Scan(&previousFingerprint)
	if err == nil {
		if fingerprint != previousFingerprint {
			return job, execution.ErrConflict
		}
		return scanVerificationJob(tx.QueryRowContext(ctx, `SELECT `+verificationJobColumns+` FROM verification_jobs WHERE tenant_id=? AND run_id=? AND request_key=?`, run.TenantID, run.ID, key))
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return job, err
	}
	var state execution.State
	var version, current int64
	if err := tx.QueryRowContext(ctx, `SELECT state,version FROM execution_runs WHERE tenant_id=? AND id=?`, run.TenantID, run.ID).Scan(&state, &version); err != nil {
		return job, err
	}
	if state != execution.Completed || version != run.Version {
		return job, execution.ErrConflict
	}
	if err := tx.QueryRowContext(ctx, `SELECT COALESCE(MAX(version),0) FROM execution_verifications WHERE tenant_id=? AND run_id=?`, run.TenantID, run.ID).Scan(&current); err != nil {
		return job, err
	}
	if current != expected {
		return job, execution.ErrConflict
	}
	var active, total, owned int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM verification_jobs WHERE tenant_id=? AND run_id=? AND state IN ('queued','running')`, run.TenantID, run.ID).Scan(&active); err != nil {
		return job, err
	}
	if active > 0 {
		return job, execution.ErrConflict
	}
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*),COALESCE(SUM(CASE WHEN tenant_id=? THEN 1 ELSE 0 END),0) FROM verification_jobs WHERE state IN ('queued','running')`, run.TenantID).Scan(&total, &owned); err != nil {
		return job, err
	}
	job = execution.VerificationJob{ID: "vj" + rand.Text(), TenantID: run.TenantID, RunID: run.ID, RuleID: plan.RuleID, RuleDigest: plan.RuleDigest, State: "queued", Version: 1, ExpectedVersion: expected, NextAt: now + plan.DelaySeconds*1000, Deadline: now + plan.DeadlineSeconds*1000, CreatedAt: now, UpdatedAt: now, Plan: plan, Principal: p}
	if total >= 2000 || owned >= 500 {
		if !automatic {
			return job, execution.ErrDispatchCapacity
		}
		// 后台额度不足不能把已经执行结束的手机任务改判失败；保留明确停止的预约记录。
		job.State, job.ErrorCode = "stopped", "capacity"
	}
	body, err := json.Marshal(boundVerificationJob{job.TenantID, job.ID, job.RunID, p, plan})
	if err != nil {
		return job, err
	}
	sealed := SealSecret(string(body))
	if len(sealed) == 0 {
		return job, execution.ErrConflict
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO verification_jobs(tenant_id,id,run_id,rule_id,rule_digest,state,version,attempts,expected_version,next_at,deadline,created_at,updated_at,error_code,operation_id,request_key,fingerprint,owner,token,lease_until,body) VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,'','',0,?)`, job.TenantID, job.ID, job.RunID, job.RuleID, job.RuleDigest, job.State, job.Version, 0, expected, job.NextAt, job.Deadline, now, now, job.ErrorCode, "", key, fingerprint, sealed)
	if err != nil {
		return job, err
	}
	if err := verificationJobEventTx(ctx, tx, job); err != nil {
		return job, err
	}
	if err := verificationJobAuditTx(ctx, tx, job, p.ActorID, "verification.job.create"); err != nil {
		return job, err
	}
	return job, nil
}

func verificationJobEventTx(ctx context.Context, tx *sql.Tx, job execution.VerificationJob) error {
	_, err := tx.ExecContext(ctx, `INSERT INTO verification_job_events(tenant_id,job_id,sequence,state,attempt,error_code,operation_id,at_ms) VALUES(?,?,?,?,?,?,?,?)`, job.TenantID, job.ID, job.Version, job.State, job.Attempts, job.ErrorCode, job.LastOperationID, job.UpdatedAt)
	return err
}

func verificationJobAuditTx(ctx context.Context, tx *sql.Tx, job execution.VerificationJob, actor, action string) error {
	_, err := tx.ExecContext(ctx, `INSERT INTO interaction_events(tenant_id,id,actor_id,source,action,target_kind,target_id,run_id,phase,at_ms) VALUES(?,?,?,?,?,?,?,?,?,?)`, job.TenantID, "ev"+rand.Text(), actor, "verification", action, "verification_job", job.ID, job.RunID, job.State, job.UpdatedAt)
	return err
}

// enqueueDispatchVerificationsTx 与手机任务终态共用事务，不能依赖易丢失的进程内完成回调。
func (d *DB) enqueueDispatchVerificationsTx(ctx context.Context, tx *sql.Tx, lease execution.DispatchLease, now int64) error {
	var sealed []byte
	if err := tx.QueryRowContext(ctx, `SELECT body FROM execution_dispatches WHERE tenant_id=? AND run_id=? AND token=?`, lease.TenantID, lease.RunID, lease.Token).Scan(&sealed); err != nil {
		return err
	}
	plain, err := OpenSecret(sealed)
	if err != nil {
		return err
	}
	var envelope struct {
		Tenant string
		Run    string
		Spec   execution.DispatchSpec
	}
	if json.Unmarshal([]byte(plain), &envelope) != nil || envelope.Tenant != lease.TenantID || envelope.Run != lease.RunID {
		return execution.ErrConflict
	}
	if len(envelope.Spec.Verifications) == 0 {
		return nil
	}
	if envelope.Spec.Kind != "workflow" || len(envelope.Spec.Verifications) > 1 {
		return execution.ErrConflict
	}
	run, err := scanRun(tx.QueryRowContext(ctx, `SELECT `+runColumns+` FROM execution_runs WHERE tenant_id=? AND id=?`, lease.TenantID, lease.RunID), lease.TenantID)
	if err != nil {
		return err
	}
	_, err = d.createVerificationJobTx(ctx, tx, run, envelope.Spec.Principal, envelope.Spec.Verifications[0], "auto", 0, now, true)
	return err
}

func (d *DB) RunVerificationJobs(ctx context.Context, tenant, run string) ([]execution.VerificationJob, error) {
	items := []execution.VerificationJob{}
	if tenant == "" || run == "" {
		return items, execution.ErrNotFound
	}
	rows, err := d.db.QueryContext(ctx, `SELECT `+verificationJobColumns+` FROM verification_jobs WHERE tenant_id=? AND run_id=? ORDER BY created_at DESC,id DESC LIMIT 100`, tenant, run)
	if err != nil {
		return items, err
	}
	defer rows.Close()
	for rows.Next() {
		job, err := scanVerificationJob(rows)
		if err != nil {
			return items, err
		}
		items = append(items, job)
	}
	return items, rows.Err()
}

func (d *DB) CancelVerificationJob(ctx context.Context, tenant, run, id, actor string, version int64) error {
	if tenant == "" || run == "" || id == "" || actor == "" {
		return execution.ErrConflict
	}
	tx, err := d.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := d.dispatchGuard(ctx, tx); err != nil {
		return err
	}
	job, err := scanVerificationJob(tx.QueryRowContext(ctx, `SELECT `+verificationJobColumns+` FROM verification_jobs WHERE tenant_id=? AND run_id=? AND id=?`, tenant, run, id))
	if err != nil {
		return err
	}
	if job.Version != version || (job.State != "queued" && job.State != "running") {
		return execution.ErrConflict
	}
	now, err := d.dispatchNow(ctx, tx)
	if err != nil {
		return err
	}
	job.State, job.ErrorCode, job.UpdatedAt = "canceled", "user_canceled", now
	job.Version++
	if err := updateVerificationJobTx(ctx, tx, job); err != nil {
		return err
	}
	if err := verificationJobAuditTx(ctx, tx, job, actor, "verification.job.cancel"); err != nil {
		return err
	}
	return tx.Commit()
}

func (d *DB) VerificationJobEvents(ctx context.Context, tenant, run, id string) ([]execution.VerificationJobEvent, error) {
	items := []execution.VerificationJobEvent{}
	if tenant == "" || run == "" || id == "" {
		return items, execution.ErrNotFound
	}
	rows, err := d.db.QueryContext(ctx, `SELECT e.sequence,e.state,e.attempt,e.error_code,e.operation_id,e.at_ms FROM verification_job_events e JOIN verification_jobs j ON j.tenant_id=e.tenant_id AND j.id=e.job_id WHERE j.tenant_id=? AND j.run_id=? AND j.id=? ORDER BY e.sequence LIMIT 256`, tenant, run, id)
	if err != nil {
		return items, err
	}
	defer rows.Close()
	for rows.Next() {
		var item execution.VerificationJobEvent
		if err := rows.Scan(&item.Sequence, &item.State, &item.Attempt, &item.ErrorCode, &item.OperationID, &item.At); err != nil {
			return items, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func updateVerificationJobTx(ctx context.Context, tx *sql.Tx, job execution.VerificationJob) error {
	_, err := tx.ExecContext(ctx, `UPDATE verification_jobs SET state=?,version=?,attempts=?,expected_version=?,next_at=?,updated_at=?,error_code=?,operation_id=?,owner='',token='',lease_until=0 WHERE tenant_id=? AND id=?`, job.State, job.Version, job.Attempts, job.ExpectedVersion, job.NextAt, job.UpdatedAt, job.ErrorCode, job.LastOperationID, job.TenantID, job.ID)
	if err != nil {
		return err
	}
	return verificationJobEventTx(ctx, tx, job)
}

// 外部签署或交互核对与后台停止同事务，不必等到下一轮到点才发现版本变化。
// 这里只读取公共调度元数据，损坏的规则密文不能阻止用户签署人工结论。
func stopSupersededVerificationJobsTx(ctx context.Context, tx *sql.Tx, value execution.Verification) error {
	rows, err := tx.QueryContext(ctx, `SELECT id,version,attempts,expected_version,next_at,deadline,created_at,operation_id FROM verification_jobs WHERE tenant_id=? AND run_id=? AND state IN ('queued','running')`, value.TenantID, value.RunID)
	if err != nil {
		return err
	}
	items := []execution.VerificationJob{}
	for rows.Next() {
		job := execution.VerificationJob{TenantID: value.TenantID, RunID: value.RunID}
		if err := rows.Scan(&job.ID, &job.Version, &job.Attempts, &job.ExpectedVersion, &job.NextAt, &job.Deadline, &job.CreatedAt, &job.LastOperationID); err != nil {
			rows.Close()
			return err
		}
		items = append(items, job)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return err
	}
	for _, job := range items {
		job.Version++
		job.State, job.ErrorCode, job.UpdatedAt = "stopped", "manual_changed", value.CreatedAt
		if err := updateVerificationJobTx(ctx, tx, job); err != nil {
			return err
		}
		if err := verificationJobAuditTx(ctx, tx, job, value.ActorID, "verification.job.superseded"); err != nil {
			return err
		}
	}
	return nil
}

// 只允许固定错误码，禁止把第三方响应、凭据或用户参数写进公开状态。
func verificationErrorCode(code string) string {
	if strings.ContainsAny(code, "\x00\r\n") || len(code) > 64 {
		return "query_failed"
	}
	switch code {
	case "", "query_failed", "permission_revoked", "definition_changed", "run_changed", "manual_changed", "invalid_result", "expired_output", "evidence_failed", "lease_expired", "deadline", "attempts_exhausted":
		return code
	default:
		return "query_failed"
	}
}
