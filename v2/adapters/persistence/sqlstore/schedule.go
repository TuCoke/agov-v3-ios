package store

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"strings"
	"time"

	"autogov1/v2/core/operation"
	"autogov1/v2/core/scheduling"
)

func (d *DB) initSchedules(ctx context.Context) error {
	for _, statement := range []string{
		`CREATE TABLE IF NOT EXISTS schedule_creation_keys(tenant_id VARCHAR(64) NOT NULL,idem_key VARCHAR(96) NOT NULL,fingerprint VARCHAR(64) NOT NULL,schedule_id VARCHAR(64) NOT NULL,PRIMARY KEY(tenant_id,idem_key))`,
		`CREATE TABLE IF NOT EXISTS schedules(tenant_id VARCHAR(64) NOT NULL,id VARCHAR(64) NOT NULL,name VARCHAR(128) NOT NULL,version BIGINT NOT NULL,enabled INTEGER NOT NULL,every_seconds BIGINT NOT NULL,next_at BIGINT NOT NULL,updated_at BIGINT NOT NULL,body LONGBLOB NOT NULL,PRIMARY KEY(tenant_id,id))`,
		`CREATE TABLE IF NOT EXISTS schedule_occurrences(tenant_id VARCHAR(64) NOT NULL,id VARCHAR(64) NOT NULL,schedule_id VARCHAR(64) NOT NULL,due_at BIGINT NOT NULL,state VARCHAR(24) NOT NULL,operation_id VARCHAR(96) NOT NULL,batch_id VARCHAR(96) NOT NULL DEFAULT '',updated_at BIGINT NOT NULL,schedule_version BIGINT NOT NULL,PRIMARY KEY(tenant_id,id),UNIQUE(tenant_id,schedule_id,due_at))`,
	} {
		if d.driver == "mysql" && strings.HasPrefix(statement, "CREATE TABLE IF NOT EXISTS schedules(") {
			statement = statement[:len(statement)-1] + `,INDEX schedule_due(enabled,next_at))`
		}
		if _, err := d.db.ExecContext(ctx, statement); err != nil {
			return err
		}
	}
	if d.driver == "sqlite" {
		_, err := d.db.ExecContext(ctx, `CREATE INDEX IF NOT EXISTS schedule_due ON schedules(enabled,next_at)`)
		if err != nil {
			return err
		}
	}
	return nil
}

type scheduleBody struct {
	Cron              string
	TimeZone          string
	Calendar          scheduling.Calendar
	TenantID          string
	ID                string
	Principal         operation.Principal
	Request           operation.Request
	CapabilityVersion string
}

func scanSchedule(row interface{ Scan(...any) error }) (scheduling.Definition, error) {
	var schedule scheduling.Definition
	var body []byte
	var enabled int
	if err := row.Scan(&schedule.TenantID, &schedule.ID, &schedule.Name, &schedule.Version, &enabled, &schedule.EverySeconds, &schedule.NextAt, &schedule.UpdatedAt, &body); err != nil {
		return schedule, err
	}
	schedule.Enabled = enabled != 0
	plain, err := OpenSecret(body)
	if err != nil {
		return schedule, err
	}
	var secret scheduleBody
	if json.Unmarshal([]byte(plain), &secret) != nil || secret.TenantID != schedule.TenantID || secret.ID != schedule.ID || secret.Principal.TenantID != schedule.TenantID {
		return schedule, scheduling.ErrConflict
	}
	schedule.Principal = secret.Principal
	schedule.Request = secret.Request
	schedule.CapabilityVersion = secret.CapabilityVersion
	schedule.Cron = secret.Cron
	schedule.TimeZone = secret.TimeZone
	schedule.Calendar = secret.Calendar
	return schedule, nil
}

const scheduleColumns = `tenant_id,id,name,version,enabled,every_seconds,next_at,updated_at,body`

func (d *DB) GetSchedule(ctx context.Context, tenant, id string) (scheduling.Definition, error) {
	return scanSchedule(d.db.QueryRowContext(ctx, `SELECT `+scheduleColumns+` FROM schedules WHERE tenant_id=? AND id=?`, tenant, id))
}

func (d *DB) SaveSchedule(ctx context.Context, schedule scheduling.Definition, expected int64) (scheduling.Definition, error) {
	return d.saveSchedule(ctx, schedule, expected, schedule.Principal.ActorID)
}

// SaveScheduleAs 将实际修改人写入同一事务的审计记录，不改变计划的执行身份。
func (d *DB) SaveScheduleAs(ctx context.Context, schedule scheduling.Definition, expected int64, editor string) (scheduling.Definition, error) {
	if editor == "" {
		return schedule, scheduling.ErrConflict
	}
	return d.saveSchedule(ctx, schedule, expected, editor)
}

func (d *DB) saveSchedule(ctx context.Context, schedule scheduling.Definition, expected int64, editor string) (scheduling.Definition, error) {
	if err := schedule.ValidateRule(); err != nil {
		return schedule, err
	}
	if schedule.TenantID == "" || schedule.ID == "" || len(schedule.ID) > 64 || len(schedule.Name) > 128 || schedule.Principal.TenantID != schedule.TenantID || expected < 0 || schedule.NextAt < 1 || schedule.EverySeconds < 0 || (schedule.EverySeconds > 0 && schedule.EverySeconds < 60) || schedule.EverySeconds > 366*24*3600 {
		return schedule, scheduling.ErrConflict
	}
	body, err := json.Marshal(scheduleBody{TenantID: schedule.TenantID, ID: schedule.ID, Principal: schedule.Principal, Request: schedule.Request, CapabilityVersion: schedule.CapabilityVersion, Cron: schedule.Cron, TimeZone: schedule.TimeZone, Calendar: schedule.Calendar})
	if err != nil || len(body) > 2<<20 {
		return schedule, scheduling.ErrConflict
	}
	sealed := SealSecret(string(body))
	if len(sealed) == 0 {
		return schedule, scheduling.ErrConflict
	}
	schedule.Version = expected + 1
	schedule.UpdatedAt = time.Now().UnixMilli()
	enabled := 0
	if schedule.Enabled {
		enabled = 1
	}
	tx, err := d.db.BeginTx(ctx, nil)
	if err != nil {
		return schedule, err
	}
	defer tx.Rollback()
	if expected == 0 && schedule.CreationKey != "" {
		if len(schedule.CreationKey) > 96 || len(schedule.CreationFingerprint) != 64 {
			return schedule, scheduling.ErrConflict
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO schedule_creation_keys(tenant_id,idem_key,fingerprint,schedule_id) VALUES(?,?,?,?)`, schedule.TenantID, schedule.CreationKey, schedule.CreationFingerprint, schedule.ID); err != nil {
			_ = tx.Rollback()
			var id, fingerprint string
			if readErr := d.db.QueryRowContext(ctx, `SELECT schedule_id,fingerprint FROM schedule_creation_keys WHERE tenant_id=? AND idem_key=?`, schedule.TenantID, schedule.CreationKey).Scan(&id, &fingerprint); readErr != nil {
				return schedule, err
			}
			if fingerprint != schedule.CreationFingerprint {
				return schedule, scheduling.ErrConflict
			}
			return d.GetSchedule(ctx, schedule.TenantID, id)
		}
	}
	if expected == 0 {
		_, err = tx.ExecContext(ctx, `INSERT INTO schedules(`+scheduleColumns+`) VALUES(?,?,?,?,?,?,?,?,?)`, schedule.TenantID, schedule.ID, schedule.Name, schedule.Version, enabled, schedule.EverySeconds, schedule.NextAt, schedule.UpdatedAt, sealed)
	} else {
		var result sql.Result
		result, err = tx.ExecContext(ctx, `UPDATE schedules SET name=?,version=?,enabled=?,every_seconds=?,next_at=?,updated_at=?,body=? WHERE tenant_id=? AND id=? AND version=?`, schedule.Name, schedule.Version, enabled, schedule.EverySeconds, schedule.NextAt, schedule.UpdatedAt, sealed, schedule.TenantID, schedule.ID, expected)
		if err == nil {
			n, e := result.RowsAffected()
			err = e
			if err == nil && n != 1 {
				err = scheduling.ErrConflict
			}
		}
	}
	if err != nil {
		return schedule, err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO interaction_events(tenant_id,id,actor_id,source,action,target_kind,target_id,run_id,phase,at_ms) VALUES(?,?,?,?,?,?,?,?,?,?)`, schedule.TenantID, "ev"+rand.Text(), editor, "scheduler", "schedule.save", "schedule", schedule.ID, "", "saved", schedule.UpdatedAt)
	if err != nil {
		return schedule, err
	}
	return schedule, tx.Commit()
}

func (d *DB) ListSchedules(ctx context.Context, tenant string) ([]scheduling.Definition, error) {
	rows, err := d.db.QueryContext(ctx, `SELECT `+scheduleColumns+` FROM schedules WHERE tenant_id=? ORDER BY updated_at DESC,id DESC LIMIT 200`, tenant)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []scheduling.Definition{}
	for rows.Next() {
		item, err := scanSchedule(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

// DueSchedules 排除尚未完成的预约，避免同一定时任务重叠。多实例通过后续版本认领竞争。
func (d *DB) DueSchedules(ctx context.Context, now int64, limit int) ([]scheduling.Definition, error) {
	if limit < 1 || limit > 20 {
		limit = 4
	}
	rows, err := d.db.QueryContext(ctx, `SELECT `+scheduleColumns+` FROM schedules s WHERE enabled=1 AND next_at<=? AND NOT EXISTS(SELECT 1 FROM schedule_occurrences o WHERE o.tenant_id=s.tenant_id AND o.schedule_id=s.id AND o.state='claimed') ORDER BY next_at,tenant_id,id LIMIT ?`, now, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []scheduling.Definition{}
	for rows.Next() {
		item, err := scanSchedule(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

// ClaimSchedule 同事务保存唯一触发和推进下一时间；错过多次只领取一次，不补发历史动作。
func (d *DB) ClaimSchedule(ctx context.Context, schedule scheduling.Definition, now int64) (scheduling.Definition, scheduling.Occurrence, error) {
	occurrence := scheduling.Occurrence{ID: "tick" + rand.Text(), TenantID: schedule.TenantID, ScheduleID: schedule.ID, DueAt: schedule.NextAt, State: "claimed", UpdatedAt: now, ScheduleVersion: schedule.Version + 1}
	if !schedule.Enabled || schedule.NextAt > now {
		return schedule, occurrence, scheduling.ErrConflict
	}
	enabled, next := 0, schedule.NextAt
	if schedule.EverySeconds > 0 || schedule.Cron != "" {
		enabled = 1
		var err error
		next, err = schedule.Next(time.UnixMilli(now))
		if err != nil {
			return schedule, occurrence, err
		}
	}
	tx, err := d.db.BeginTx(ctx, nil)
	if err != nil {
		return schedule, occurrence, err
	}
	defer tx.Rollback()
	result, err := tx.ExecContext(ctx, `UPDATE schedules SET enabled=?,next_at=?,version=version+1,updated_at=? WHERE tenant_id=? AND id=? AND version=? AND enabled=1 AND next_at=? AND NOT EXISTS(SELECT 1 FROM schedule_occurrences o WHERE o.tenant_id=? AND o.schedule_id=? AND o.state='claimed')`, enabled, next, now, schedule.TenantID, schedule.ID, schedule.Version, schedule.NextAt, schedule.TenantID, schedule.ID)
	if err != nil {
		return schedule, occurrence, err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return schedule, occurrence, err
	}
	if n != 1 {
		return schedule, occurrence, scheduling.ErrConflict
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO schedule_occurrences(tenant_id,id,schedule_id,due_at,state,operation_id,updated_at,schedule_version) VALUES(?,?,?,?,?,?,?,?)`, occurrence.TenantID, occurrence.ID, occurrence.ScheduleID, occurrence.DueAt, occurrence.State, "", now, occurrence.ScheduleVersion)
	if err != nil {
		return schedule, occurrence, err
	}
	schedule.Version++
	schedule.NextAt = next
	schedule.Enabled = enabled != 0
	schedule.UpdatedAt = now
	return schedule, occurrence, tx.Commit()
}

func (d *DB) FinishScheduleOccurrence(ctx context.Context, occurrence scheduling.Occurrence, state, operationID string) error {
	if state != "succeeded" && state != "failed" && state != "unknown" {
		return scheduling.ErrConflict
	}
	tx, err := d.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	now := time.Now().UnixMilli()
	result, err := tx.ExecContext(ctx, `UPDATE schedule_occurrences SET state=?,operation_id=?,batch_id=?,updated_at=? WHERE tenant_id=? AND id=? AND state='claimed'`, state, operationID, occurrence.BatchID, now, occurrence.TenantID, occurrence.ID)
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if n != 1 {
		return scheduling.ErrConflict
	}
	// 【失败不再一次就停用】原来只要有一次不是 succeeded 就把 enabled 置 0：
	// 设备掉线两秒、一次超时、一次临时隔离，都会让"每 5 分钟亮屏"这类任务被永久关掉，
	// 而用户毫无感知 —— 隔天只会发现"定时任务自己没了"。
	// 现在改为：连续 5 次失败才停用（成功一次即清零），既不掩盖问题，也不误杀。
	if state != "succeeded" {
		streak, countErr := consecutiveFailures(ctx, tx, occurrence.TenantID, occurrence.ScheduleID, 5)
		if countErr != nil {
			return countErr
		}
		if streak >= 5 {
			if _, err := tx.ExecContext(ctx, `UPDATE schedules SET enabled=0,version=version+1,updated_at=? WHERE tenant_id=? AND id=? AND version=?`, now, occurrence.TenantID, occurrence.ScheduleID, occurrence.ScheduleVersion); err != nil {
				return err
			}
		}
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO interaction_events(tenant_id,id,actor_id,source,action,target_kind,target_id,run_id,phase,at_ms) VALUES(?,?,?,?,?,?,?,?,?,?)`, occurrence.TenantID, "ev"+rand.Text(), "scheduler", "scheduler", "schedule.fire", "schedule", occurrence.ScheduleID, "", state, now)
	if err != nil {
		return err
	}
	return tx.Commit()
}

func (d *DB) ScheduleOccurrences(ctx context.Context, tenant, id string) ([]scheduling.Occurrence, error) {
	idemExpression := `'schedule:' || o.id`
	if d.driver == "mysql" {
		idemExpression = `CONCAT('schedule:',o.id)`
	}
	rows, err := d.db.QueryContext(ctx, `SELECT o.id,o.schedule_id,o.due_at,o.state,COALESCE(NULLIF(o.operation_id,''),p.id,''),o.batch_id,o.updated_at,o.schedule_version FROM schedule_occurrences o LEFT JOIN operations p ON p.tenant_id=o.tenant_id AND p.idem_key=`+idemExpression+` WHERE o.tenant_id=? AND o.schedule_id=? ORDER BY o.due_at DESC LIMIT 100`, tenant, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []scheduling.Occurrence{}
	for rows.Next() {
		item := scheduling.Occurrence{TenantID: tenant}
		if err := rows.Scan(&item.ID, &item.ScheduleID, &item.DueAt, &item.State, &item.OperationID, &item.BatchID, &item.UpdatedAt, &item.ScheduleVersion); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (d *DB) RecoverScheduleOccurrences(ctx context.Context) error {
	tx, err := d.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	now := time.Now().UnixMilli()
	if _, err := tx.ExecContext(ctx, `UPDATE schedules SET enabled=0,version=version+1,updated_at=? WHERE EXISTS(SELECT 1 FROM schedule_occurrences o WHERE o.tenant_id=schedules.tenant_id AND o.schedule_id=schedules.id AND o.state='claimed')`, now); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE schedule_occurrences SET state='unknown',updated_at=? WHERE state='claimed'`, now); err != nil {
		return err
	}
	return tx.Commit()
}

// consecutiveFailures 返回该调度最近连续失败了几次（从最新一次往前数）。
// limit 是"最多数几次"，用来做阈值判断（例如连续 5 次才停用）。
func consecutiveFailures(ctx context.Context, tx *sql.Tx, tenant, scheduleID string, limit int) (int, error) {
	rows, err := tx.QueryContext(ctx, `SELECT state FROM schedule_occurrences WHERE tenant_id=? AND schedule_id=? ORDER BY due_at DESC LIMIT ?`, tenant, scheduleID, limit)
	if err != nil {
		return 0, err
	}
	defer rows.Close()
	streak := 0
	for rows.Next() {
		var state string
		if err := rows.Scan(&state); err != nil {
			return 0, err
		}
		if state == "succeeded" {
			break
		}
		streak++
	}
	return streak, rows.Err()
}

// DeleteSchedule 删掉一条调度及其触发记录。
//
// 【为什么连触发记录一起删】触发记录没有独立价值：它只描述"这条调度什么时候跑过"，
// 调度没了它就是一串无主的孤儿行，界面上也查不到。审计结论在 audit_logs 里，不在这儿。
func (d *DB) DeleteSchedule(ctx context.Context, tenant, id string) error {
	return d.deleteSchedule(ctx, tenant, id, -1, "scheduler")
}

// DeleteScheduleAs 按用户读取的版本删除，实际操作人与删除结果在同一事务中保存。
func (d *DB) DeleteScheduleAs(ctx context.Context, tenant, id string, expected int64, editor string) error {
	if expected < 1 || editor == "" {
		return scheduling.ErrConflict
	}
	return d.deleteSchedule(ctx, tenant, id, expected, editor)
}

func (d *DB) deleteSchedule(ctx context.Context, tenant, id string, expected int64, editor string) error {
	tx, err := d.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `DELETE FROM schedule_occurrences WHERE tenant_id=? AND schedule_id=?`, tenant, id); err != nil {
		return err
	}
	res, err := tx.ExecContext(ctx, `DELETE FROM schedules WHERE tenant_id=? AND id=? AND (? < 0 OR version=?)`, tenant, id, expected, expected)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n != 1 {
		if expected < 0 {
			return ErrNotFound
		}
		return scheduling.ErrConflict
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO interaction_events(tenant_id,id,actor_id,source,action,target_kind,target_id,run_id,phase,at_ms) VALUES(?,?,?,?,?,?,?,?,?,?)`, tenant, "ev"+rand.Text(), editor, "scheduler", "schedule.delete", "schedule", id, "", "deleted", time.Now().UnixMilli()); err != nil {
		return err
	}
	return tx.Commit()
}
