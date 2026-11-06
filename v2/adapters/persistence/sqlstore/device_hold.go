package store

import (
	"context"
	"crypto/rand"
	"database/sql"
	"errors"
	"time"

	"autogov1/v2/core/devices"
)

func (d *DB) initDeviceHolds(ctx context.Context) error {
	_, err := d.db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS device_execution_holds(device_id VARCHAR(128) PRIMARY KEY,tenant_id VARCHAR(64) NOT NULL,token VARCHAR(64) NOT NULL,version BIGINT NOT NULL,state VARCHAR(24) NOT NULL,command VARCHAR(128) NOT NULL,run_id VARCHAR(96) NOT NULL,operation_id VARCHAR(96) NOT NULL,updated_at BIGINT NOT NULL)`)
	return err
}

func scanDeviceHold(row interface{ Scan(...any) error }) (devices.Hold, error) {
	var hold devices.Hold
	err := row.Scan(&hold.DeviceID, &hold.TenantID, &hold.Token, &hold.Version, &hold.State, &hold.Command, &hold.RunID, &hold.OperationID, &hold.UpdatedAt)
	return hold, err
}

const holdColumns = `device_id,tenant_id,token,version,state,command,run_id,operation_id,updated_at`

// DeviceHold 按物理设备检查，转租不应清除旧执行仍可能影响设备的事实。
func (d *DB) DeviceHold(ctx context.Context, device string) (devices.Hold, error) {
	return scanDeviceHold(d.db.QueryRowContext(ctx, `SELECT `+holdColumns+` FROM device_execution_holds WHERE device_id=?`, device))
}

func (d *DB) CheckDeviceHold(ctx context.Context, device string) error {
	hold, err := d.DeviceHold(ctx, device)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	if hold.State != "released" {
		return devices.ErrDeviceHeld
	}
	return nil
}

// CheckDeviceAdmission 只检查能否预约下一任务。pending 表示前一命令尚在执行，
// 允许排队，但绝不授予执行权；领取任务及下发命令仍使用原有严格检查。
// 即使 pending 来自崩溃，后续任务也只能等待，不会越过它操作手机。
func (d *DB) CheckDeviceAdmission(ctx context.Context, device string) error {
	hold, err := d.DeviceHold(ctx, device)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	if hold.State == "released" || hold.State == "pending" {
		return nil
	}
	return devices.ErrDeviceHeld
}

// BeginDeviceCommand 先保存不确定性再发命令。崩溃遗留 pending，禁止按时间自动清理。
func (d *DB) BeginDeviceCommand(ctx context.Context, tenant, device, command, run, operationID string) (devices.Hold, error) {
	// 收尾标记不能被复用为任意写命令的取消绕过入口。
	if devices.IsCleanup(ctx, device) && command != "ime_on" && command != "ime_off" {
		return devices.Hold{}, ErrForbidden
	}
	if tenant == "" || device == "" || len(tenant) > 64 || len(device) > 128 || len(command) > 128 || len(run) > 96 || len(operationID) > 96 {
		return devices.Hold{}, ErrForbidden
	}
	tx, err := d.db.BeginTx(ctx, nil)
	if err != nil {
		return devices.Hold{}, err
	}
	defer tx.Rollback()
	if err := d.dispatchGuard(ctx, tx); err != nil {
		return devices.Hold{}, err
	}
	if err := d.requireDeviceOwnerTx(ctx, tx, tenant, device); err != nil {
		return devices.Hold{}, err
	}
	if err := d.checkDispatchAccessTx(ctx, tx, device); err != nil {
		return devices.Hold{}, err
	}
	previous, err := scanDeviceHold(tx.QueryRowContext(ctx, `SELECT `+holdColumns+` FROM device_execution_holds WHERE device_id=?`+d.forUpdate(), device))
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return devices.Hold{}, err
	}
	exists := err == nil
	if exists && previous.State != "released" {
		return devices.Hold{}, devices.ErrDeviceHeld
	}
	hold := devices.Hold{DeviceID: device, TenantID: tenant, Token: "dc" + rand.Text(), Version: previous.Version + 1, State: "pending", Command: command, RunID: run, OperationID: operationID, UpdatedAt: time.Now().UnixMilli()}
	if exists {
		var result sql.Result
		result, err = tx.ExecContext(ctx, `UPDATE device_execution_holds SET tenant_id=?,token=?,version=?,state=?,command=?,run_id=?,operation_id=?,updated_at=? WHERE device_id=? AND version=? AND state='released'`, hold.TenantID, hold.Token, hold.Version, hold.State, hold.Command, hold.RunID, hold.OperationID, hold.UpdatedAt, device, previous.Version)
		if err == nil {
			var n int64
			n, err = result.RowsAffected()
			if err == nil && n != 1 {
				err = devices.ErrDeviceHeld
			}
		}
	} else {
		_, err = tx.ExecContext(ctx, `INSERT INTO device_execution_holds(`+holdColumns+`) VALUES(?,?,?,?,?,?,?,?,?)`, device, tenant, hold.Token, hold.Version, hold.State, command, run, operationID, hold.UpdatedAt)
	}
	if err != nil {
		return devices.Hold{}, err
	}
	return hold, tx.Commit()
}

// FinishDeviceCommand 只有匹配本次 token 的回执能清除 pending，迟到结果不能解除新隔离。
func (d *DB) FinishDeviceCommand(ctx context.Context, hold devices.Hold, unknown bool) error {
	state := "released"
	if unknown {
		state = "unknown"
	}
	result, err := d.db.ExecContext(ctx, `UPDATE device_execution_holds SET state=?,version=version+1,updated_at=? WHERE device_id=? AND tenant_id=? AND token=? AND version=? AND state='pending'`, state, time.Now().UnixMilli(), hold.DeviceID, hold.TenantID, hold.Token, hold.Version)
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err == nil && n != 1 {
		return devices.ErrDeviceHeld
	}
	return err
}

// RecoverPendingDeviceCommands 只能在运维保证独占时执行；只转为未知，不重放动作。
func (d *DB) RecoverPendingDeviceCommands(ctx context.Context) error {
	_, err := d.db.ExecContext(ctx, `UPDATE device_execution_holds SET state='unknown',version=version+1,updated_at=? WHERE state='pending'`, time.Now().UnixMilli())
	return err
}

// ResolveDeviceHold 与解除审计同事务，版本过期或仍在执行的 pending 一律拒绝。
func (d *DB) ResolveDeviceHold(ctx context.Context, tenant, device, actor string, version int64, memoryOnly bool) error {
	if tenant == "" || device == "" || actor == "" || version < 0 || (version == 0 && !memoryOnly) {
		return ErrForbidden
	}
	tx, err := d.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if version == 0 {
		_, err = tx.ExecContext(ctx, `INSERT INTO device_execution_holds(`+holdColumns+`) VALUES(?,?,?,?,?,?,?,?,?)`, device, tenant, "manual"+rand.Text(), 1, "released", "unpersisted_result", "", "", time.Now().UnixMilli())
		if err != nil {
			return err
		}
	} else {
		condition := `state='unknown'`
		if memoryOnly {
			condition = `state IN ('unknown','released')`
		}
		result, err := tx.ExecContext(ctx, `UPDATE device_execution_holds SET state='released',version=version+1,updated_at=? WHERE device_id=? AND tenant_id=? AND version=? AND `+condition, time.Now().UnixMilli(), device, tenant, version)
		if err != nil {
			return err
		}
		n, err := result.RowsAffected()
		if err != nil {
			return err
		}
		if n != 1 {
			return devices.ErrDeviceHeld
		}
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO interaction_events(tenant_id,id,actor_id,source,action,target_kind,target_id,run_id,phase,at_ms) VALUES(?,?,?,?,?,?,?,?,?,?)`, tenant, "ev"+rand.Text(), actor, "admin", "device.hold.resolve", "device", device, "", "confirmed", time.Now().UnixMilli())
	if err != nil {
		return err
	}
	return tx.Commit()
}

// UnresolvedHolds 列出"未核对"的隔离记录。
//
// 【为什么需要】服务重启会打断在途运行，执行器把租约丢失记成一条 unknown 隔离
// （command=control_lease_lost）。这类隔离没有任何设备侧副作用 —— 命令根本没下发过，
// 但按通用规则它会把整台设备挡住，直到有人手动确认。无人值守场景下这就是死锁：
// 每次部署/重启都要人工解一次。启动时用这个方法把这一类自动收掉。
func (d *DB) UnresolvedHolds(ctx context.Context) ([]devices.Hold, error) {
	rows, err := d.db.QueryContext(ctx, `SELECT `+holdColumns+` FROM device_execution_holds WHERE state <> 'released'`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []devices.Hold
	for rows.Next() {
		hold, err := scanDeviceHold(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, hold)
	}
	return out, rows.Err()
}
