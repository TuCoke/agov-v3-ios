package store

import (
	"context"
	"crypto/rand"
	"database/sql"
	"errors"
	"time"
)

// provisionDeviceTx 保留物理设备栅栏版本，等待目标租户通过认证后激活。
// 归属变更前已检查空闲；未知结果不能通过装机流程自动解除。
func (d *DB) provisionDeviceTx(ctx context.Context, tx *sql.Tx, tenant, device string) error {
	previous, err := scanDeviceHold(tx.QueryRowContext(ctx, `SELECT `+holdColumns+` FROM device_execution_holds WHERE device_id=?`, device))
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	if errors.Is(err, sql.ErrNoRows) {
		_, err = tx.ExecContext(ctx, `INSERT INTO device_execution_holds(`+holdColumns+`) VALUES(?,?,?,?,?,?,?,?,?)`, device, tenant, "pr"+rand.Text(), 1, "provisioning", "ownership_changed", "", "", time.Now().UnixMilli())
	} else {
		_, err = tx.ExecContext(ctx, `UPDATE device_execution_holds SET tenant_id=?,token=?,version=?,state='provisioning',command='ownership_changed',run_id='',operation_id='',updated_at=? WHERE device_id=?`, tenant, "pr"+rand.Text(), previous.Version+1, time.Now().UnixMilli(), device)
	}
	return err
}

// activateProvisionedDeviceTx 只释放本租户的装机屏障，绝不释放 pending 或 unknown。
func (d *DB) activateProvisionedDeviceTx(ctx context.Context, tx *sql.Tx, tenant, device string) error {
	_, err := tx.ExecContext(ctx, `UPDATE device_execution_holds SET state='released',version=version+1,updated_at=? WHERE device_id=? AND tenant_id=? AND state='provisioning'`, time.Now().UnixMilli(), device, tenant)
	return err
}

// requireDeviceOwnerTx 在执行预约事务中复核归属，阻止入口检查后发生转租的竞态。
func (d *DB) requireDeviceOwnerTx(ctx context.Context, tx *sql.Tx, tenant, device string) error {
	var count int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM devices d JOIN tenants t ON t.id=d.tenant_id WHERE d.id=? AND d.tenant_id=? AND t.status='active'`, device, tenant).Scan(&count); err != nil {
		return err
	}
	if count != 1 {
		return ErrForbidden
	}
	return nil
}
