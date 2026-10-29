package store

import (
	"context"
	"crypto/rand"
	"database/sql"
	"errors"

	"autogov1/v2/core/devices"
	"autogov1/v2/core/operation"
)

// MarkDeviceUncertain 只补记已发生的不确定性，不认领新动作；取消/租约失效不能阻止风险落库。
func (d *DB) MarkDeviceUncertain(ctx context.Context, tenant, device, runID, operationID, actor string) error {
	if tenant == "" || device == "" || actor == "" {
		return devices.ErrDeviceHeld
	}
	tx, err := d.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := d.dispatchGuard(ctx, tx); err != nil {
		return err
	}
	if operationID != "" {
		record, err := decodeOperation(tx.QueryRowContext(ctx, `SELECT body FROM operations WHERE tenant_id=? AND id=?`, tenant, operationID), tenant)
		if err != nil && !errors.Is(err, operation.ErrNotFound) {
			return err
		}
		if err == nil && record.ResolvedBy != "" {
			return devices.ErrHoldResolved
		}
	}
	previous, err := scanDeviceHold(tx.QueryRowContext(ctx, `SELECT `+holdColumns+` FROM device_execution_holds WHERE device_id=?`, device))
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	if err == nil && previous.State == "unknown" {
		return nil
	}
	now, clockErr := d.dispatchNow(ctx, tx)
	if clockErr != nil {
		return clockErr
	}
	if errors.Is(err, sql.ErrNoRows) {
		_, err = tx.ExecContext(ctx, `INSERT INTO device_execution_holds(`+holdColumns+`) VALUES(?,?,?,?,?,?,?,?,?)`, device, tenant, "du"+rand.Text(), 1, "unknown", "unconfirmed_result", runID, operationID, now)
	} else {
		// 新的不确定结果不能被较早预约的迟到完成函数解除。
		_, err = tx.ExecContext(ctx, `UPDATE device_execution_holds SET tenant_id=?,token=?,state='unknown',command='unconfirmed_result',run_id=?,operation_id=?,version=version+1,updated_at=? WHERE device_id=?`, tenant, "du"+rand.Text(), runID, operationID, now, device)
	}
	if err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO interaction_events(tenant_id,id,actor_id,source,action,target_kind,target_id,run_id,phase,at_ms) VALUES(?,?,?,?,?,?,?,?,?,?)`, tenant, "ev"+rand.Text(), actor, "device", "device.result.unknown", "device", device, runID, "unknown", now); err != nil {
		return err
	}
	return tx.Commit()
}
