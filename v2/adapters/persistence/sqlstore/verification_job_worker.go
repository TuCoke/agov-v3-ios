package store

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"errors"

	"autogov1/v2/core/execution"
	"autogov1/v2/core/operation"
)

// ClaimVerificationJob 按数据库时间领取，只读查询最多同时运行 8 个、每租户 2 个。
// 租约 90 秒，调用方单轮总时限必须小于租约，最终提交仍检查 token 和期限。
func (d *DB) ClaimVerificationJob(ctx context.Context, owner string) (*execution.VerificationJobLease, error) {
	if owner == "" || len(owner) > 96 {
		return nil, execution.ErrConflict
	}
	tx, err := d.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	if err := d.dispatchGuard(ctx, tx); err != nil {
		return nil, err
	}
	now, err := d.dispatchNow(ctx, tx)
	if err != nil {
		return nil, err
	}
	if err := d.reapVerificationJobsTx(ctx, tx, now); err != nil {
		return nil, err
	}
	var active int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM verification_jobs WHERE state='running'`).Scan(&active); err != nil {
		return nil, err
	}
	if active >= 8 {
		return nil, tx.Commit()
	}
	var tenant, id string
	err = tx.QueryRowContext(ctx, `SELECT q.tenant_id,q.id FROM verification_jobs q WHERE q.state='queued' AND q.next_at<=? AND (SELECT COUNT(*) FROM verification_jobs inflight WHERE inflight.tenant_id=q.tenant_id AND inflight.state='running')<2 ORDER BY q.next_at,q.id LIMIT 1`, now).Scan(&tenant, &id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, tx.Commit()
	}
	if err != nil {
		return nil, err
	}
	job, err := scanVerificationJob(tx.QueryRowContext(ctx, `SELECT `+verificationJobColumns+` FROM verification_jobs WHERE tenant_id=? AND id=?`, tenant, id))
	if err != nil {
		return nil, err
	}
	job.UpdatedAt = now
	job.Version++
	if job.Deadline <= now || job.Attempts >= job.Plan.MaxAttempts || job.ExpectedVersion >= 1000 {
		job.State, job.ErrorCode = "exhausted", "attempts_exhausted"
		if job.Deadline <= now {
			job.ErrorCode = "deadline"
		}
		if err := updateVerificationJobTx(ctx, tx, job); err != nil {
			return nil, err
		}
		return nil, tx.Commit()
	}
	job.State = "running"
	job.ErrorCode = ""
	job.Attempts++
	lease := &execution.VerificationJobLease{Job: job, Owner: owner, Token: "vjl" + rand.Text()}
	if _, err := tx.ExecContext(ctx, `UPDATE verification_jobs SET state='running',error_code='',version=?,attempts=?,updated_at=?,owner=?,token=?,lease_until=? WHERE tenant_id=? AND id=?`, job.Version, job.Attempts, now, owner, lease.Token, now+90000, tenant, id); err != nil {
		return nil, err
	}
	if err := verificationJobEventTx(ctx, tx, job); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return lease, nil
}

func (d *DB) reapVerificationJobsTx(ctx context.Context, tx *sql.Tx, now int64) error {
	rows, err := tx.QueryContext(ctx, `SELECT `+verificationJobColumns+` FROM verification_jobs WHERE state='running' AND lease_until<=? ORDER BY lease_until,id LIMIT 50`, now)
	if err != nil {
		return err
	}
	items := []execution.VerificationJob{}
	for rows.Next() {
		job, err := scanVerificationJob(rows)
		if err != nil {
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
		job.State, job.ErrorCode, job.NextAt, job.UpdatedAt = "queued", "lease_expired", now, now
		if job.Deadline <= now || job.Attempts >= job.Plan.MaxAttempts {
			job.State = "exhausted"
			job.ErrorCode = "attempts_exhausted"
			if job.Deadline <= now {
				job.ErrorCode = "deadline"
			}
		}
		if err := updateVerificationJobTx(ctx, tx, job); err != nil {
			return err
		}
	}
	return nil
}

// CompleteVerificationAttempt 将核对版本和下一次预约同事务提交。
// 人工修改或别的核对请求改变版本后停止，不覆盖已经签署的结论。
func (d *DB) CompleteVerificationAttempt(ctx context.Context, lease execution.VerificationJobLease, value *execution.Verification, observedOperation, code string, stop bool) (execution.VerificationJob, error) {
	job := lease.Job
	if observedOperation != "" {
		record, err := d.GetOperation(ctx, job.TenantID, observedOperation)
		var query struct {
			Capability string           `json:"capability"`
			Version    string           `json:"capabilityVersion"`
			Target     operation.Target `json:"target"`
		}
		if json.Unmarshal(job.Plan.Rule, &query) != nil || err != nil || !record.ReadOnly || record.ActorID != job.Principal.ActorID || record.Capability != query.Capability || record.CapabilityVersion != query.Version || record.Target != query.Target {
			return job, execution.ErrConflict
		}
	}
	if value != nil {
		if value.TenantID != job.TenantID || value.RunID != job.RunID || value.RuleID != job.RuleID || value.RuleDigest != job.RuleDigest || value.ActorID != job.Principal.ActorID || value.Source != "tool_rule" || value.CheckID != execution.VerificationAttemptID(job) || value.OperationID != observedOperation {
			return job, execution.ErrConflict
		}
		if err := d.validateVerification(ctx, *value, job.ExpectedVersion); err != nil {
			return job, err
		}
	}
	tx, err := d.db.BeginTx(ctx, nil)
	if err != nil {
		return job, err
	}
	defer tx.Rollback()
	if err := d.dispatchGuard(ctx, tx); err != nil {
		return job, err
	}
	now, err := d.dispatchNow(ctx, tx)
	if err != nil {
		return job, err
	}
	var matches int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM verification_jobs WHERE tenant_id=? AND id=? AND state='running' AND version=? AND owner=? AND token=? AND lease_until>?`, job.TenantID, job.ID, job.Version, lease.Owner, lease.Token, now).Scan(&matches); err != nil {
		return job, err
	}
	if matches != 1 {
		return job, execution.ErrDispatchLeaseLost
	}
	stored, err := scanVerificationJob(tx.QueryRowContext(ctx, `SELECT `+verificationJobColumns+` FROM verification_jobs WHERE tenant_id=? AND id=?`, job.TenantID, job.ID))
	if err != nil {
		return job, err
	}
	if stored.RunID != job.RunID || stored.RuleDigest != job.RuleDigest || stored.RuleID != job.RuleID || stored.ExpectedVersion != job.ExpectedVersion || stored.Attempts != job.Attempts || stored.Principal.ActorID != job.Principal.ActorID {
		return job, execution.ErrConflict
	}
	job = stored
	if observedOperation != "" {
		key := execution.VerificationOperationKey(job.TenantID, job.RunID, job.Principal.ActorID, job.RuleDigest, job.ExpectedVersion, execution.VerificationAttemptID(job))
		var linked int
		if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM operations WHERE tenant_id=? AND id=? AND idem_key=?`, job.TenantID, observedOperation, key).Scan(&linked); err != nil {
			return job, err
		}
		if linked != 1 {
			return job, execution.ErrConflict
		}
	}
	var current int64
	if err := tx.QueryRowContext(ctx, `SELECT COALESCE(MAX(version),0) FROM execution_verifications WHERE tenant_id=? AND run_id=?`, job.TenantID, job.RunID).Scan(&current); err != nil {
		return job, err
	}
	if current != job.ExpectedVersion {
		value = nil
		code = "manual_changed"
		stop = true
	}
	if now >= job.Deadline {
		value = nil
		code = "deadline"
		stop = true
	}
	job.Version++
	job.UpdatedAt = now
	job.ErrorCode = verificationErrorCode(code)
	if observedOperation != "" {
		job.LastOperationID = observedOperation
	}
	job.State = "queued"
	job.NextAt = now + job.Plan.IntervalSeconds*1000
	if value != nil {
		result, err := d.saveVerificationTx(ctx, tx, *value, job.ExpectedVersion)
		if err != nil {
			return job, err
		}
		job.ExpectedVersion = result.Version
		job.LastOperationID = result.OperationID
		job.ErrorCode = ""
		if result.Verdict == "confirmed" || result.Verdict == "rejected" {
			job.State = result.Verdict
		}
	}
	if stop {
		job.State = "stopped"
	}
	if job.State == "queued" && (job.Attempts >= job.Plan.MaxAttempts || job.NextAt >= job.Deadline || job.ExpectedVersion >= 1000) {
		job.State = "exhausted"
		if job.ErrorCode == "" {
			job.ErrorCode = "attempts_exhausted"
		}
	}
	if err := updateVerificationJobTx(ctx, tx, job); err != nil {
		return job, err
	}
	if err := verificationJobAuditTx(ctx, tx, job, job.Principal.ActorID, "verification.job.attempt"); err != nil {
		return job, err
	}
	return job, tx.Commit()
}
