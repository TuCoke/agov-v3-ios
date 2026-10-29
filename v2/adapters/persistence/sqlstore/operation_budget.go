package store

import (
	"autogov1/v2/core/execution"
	"context"
	"database/sql"
	"encoding/json"

	"autogov1/v2/core/operation"
)

func executionLeaseForOperation(record operation.Record) execution.DispatchLease {
	return execution.DispatchLease{TenantID: record.TenantID, DeviceID: record.Target.ID, RunID: "operation:" + record.ID}
}

func (d *DB) CheckOperationStart(ctx context.Context, tenant, id string, version int64) error {
	tx, err := d.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	now, err := d.dispatchNow(ctx, tx)
	if err != nil {
		return err
	}
	var valid int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM operations r JOIN operation_slots s ON s.tenant_id=r.tenant_id AND s.operation_id=r.id WHERE r.tenant_id=? AND r.id=? AND r.version=? AND r.state='running' AND s.expires_at>?`, tenant, id, version, now).Scan(&valid); err != nil {
		return err
	}
	if valid != 1 {
		return operation.ErrConflict
	}
	return nil
}

func (d *DB) initOperationBudget(ctx context.Context) error {
	_, err := d.db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS operation_slots(tenant_id VARCHAR(64) NOT NULL,operation_id VARCHAR(96) NOT NULL,expires_at BIGINT NOT NULL,PRIMARY KEY(tenant_id,operation_id))`)
	if err != nil {
		return err
	}
	return d.ensureRuntimeIndex(ctx, "operation_slots", "operation_slot_expiry", "expires_at")
}

func (d *DB) reserveOperationBudgetTx(ctx context.Context, tx *sql.Tx, record operation.Record) error {
	if err := d.dispatchGuard(ctx, tx); err != nil {
		return err
	}
	var total, owned int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*),COALESCE(SUM(CASE WHEN tenant_id=? THEN 1 ELSE 0 END),0) FROM operation_slots`, record.TenantID).Scan(&total, &owned); err != nil {
		return err
	}
	if total >= 2000 || owned >= 500 {
		return operation.ErrCapacity
	}
	now, err := d.dispatchNow(ctx, tx)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO operation_slots(tenant_id,operation_id,expires_at) VALUES(?,?,?)`, record.TenantID, record.ID, now+30000)
	return err
}

func (d *DB) startOperationBudgetTx(ctx context.Context, tx *sql.Tx, record operation.Record) error {
	var total, owned int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*),COALESCE(SUM(CASE WHEN r.tenant_id=? THEN 1 ELSE 0 END),0) FROM operation_slots s JOIN operations r ON r.tenant_id=s.tenant_id AND r.id=s.operation_id WHERE r.state='running'`, record.TenantID).Scan(&total, &owned); err != nil {
		return err
	}
	if total >= 64 || owned >= 16 {
		return operation.ErrCapacity
	}
	now, err := d.dispatchNow(ctx, tx)
	if err != nil {
		return err
	}
	timeout := record.TimeoutMS
	if timeout < 1 || timeout > 300000 {
		timeout = 300000
	}
	result, err := tx.ExecContext(ctx, `UPDATE operation_slots SET expires_at=? WHERE tenant_id=? AND operation_id=? AND expires_at>?`, now+int64(timeout)+5000, record.TenantID, record.ID, now)
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if n != 1 {
		return operation.ErrConflict
	}
	return nil
}

// ReapOperationBudget 将已过执行期限的调用记为未知并保留目标隔离，不能自动重试第三方副作用。
func (d *DB) ReapOperationBudget(ctx context.Context, limit int) error {
	if limit < 1 || limit > 100 {
		limit = 50
	}
	tx, err := d.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := d.dispatchGuard(ctx, tx); err != nil {
		return err
	}
	now, err := d.dispatchNow(ctx, tx)
	if err != nil {
		return err
	}
	rows, err := tx.QueryContext(ctx, `SELECT s.tenant_id,s.operation_id FROM operation_slots s WHERE s.expires_at<=? ORDER BY s.expires_at LIMIT ?`, now, limit)
	if err != nil {
		return err
	}
	type item struct{ tenant, id string }
	pending := []item{}
	for rows.Next() {
		var value item
		if err := rows.Scan(&value.tenant, &value.id); err != nil {
			rows.Close()
			return err
		}
		pending = append(pending, value)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return err
	}
	for _, value := range pending {
		record, err := decodeOperation(tx.QueryRowContext(ctx, `SELECT body FROM operations WHERE tenant_id=? AND id=?`, value.tenant, value.id), value.tenant)
		if err != nil {
			return err
		}
		if record.State == operation.Queued || record.State == operation.Running {
			previous := record.State
			record.State = operation.Unknown
			if previous == operation.Queued || record.ReadOnly {
				record.State = operation.Failed
			}
			record.Version++
			record.ErrorCode = "executor_deadline_expired"
			record.UpdatedAt = now
			body, err := json.Marshal(record)
			if err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, `UPDATE operations SET body=?,state=?,version=? WHERE tenant_id=? AND id=?`, string(body), record.State, record.Version, value.tenant, value.id); err != nil {
				return err
			}
			if err := insertOperationEvent(ctx, tx, record); err != nil {
				return err
			}
			// 【超时的结束:释放并发独占,但不把设备锁死】
			//
			// 目标独占回答的是"同一台设备上能不能并发两个操作",执行器一旦结束
			// (哪怕是超时结束),这个问题的答案就已经用完了,必须释放;
			// 而"设备上到底发生了什么"是另一回事 —— 那由设备隔离表达,人工核对。
			// 原来这里对超时的写操作既保留独占、又隔离设备,后果是一次超时就把
			// 整台设备永久挡死:后续所有命令立刻 target_busy,连人工按键都进不去。
			if _, err := tx.ExecContext(ctx, `DELETE FROM operation_targets WHERE tenant_id=? AND operation_id=?`, value.tenant, value.id); err != nil {
				return err
			}
			// 不再 quarantineDispatchTx:那会把这台设备隔离,而超时只说明
			// "这一次没等到结果",不代表设备状态不可信 —— 设备若离线,连接层
			// 自己会发现;设备在线时继续隔离只会把操作者挡在门外。
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM operation_slots WHERE tenant_id=? AND operation_id=?`, value.tenant, value.id); err != nil {
			return err
		}
	}
	return tx.Commit()
}
