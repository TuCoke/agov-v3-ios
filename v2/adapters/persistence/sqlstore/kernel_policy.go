package store

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"autogov1/v2/core/execution"
)

// initKernelPolicy 建立"全局目标内核版本"与"每台设备当前内核状态"两张表。
//
// 【为什么目标版本不分租户】运维要的是"全平台统一到某一版",按租户分别配置会把
// 一次升级变成 N 次决策;真需要分批时用推送接口的 deviceIds 手工选设备就够。
func (d *DB) initKernelPolicy(ctx context.Context) error {
	if _, err := d.db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS kernel_policy(
		arch VARCHAR(16) NOT NULL,
		desired_version VARCHAR(96) NOT NULL,
		updated_by VARCHAR(128) NOT NULL,
		updated_at BIGINT NOT NULL,
		PRIMARY KEY(arch))`); err != nil {
		return err
	}
	if _, err := d.db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS device_kernel_state(
		device_id VARCHAR(128) NOT NULL,
		tenant_id VARCHAR(64) NOT NULL,
		arch VARCHAR(16) NOT NULL,
		version VARCHAR(96) NOT NULL,
		sha256 VARCHAR(64) NOT NULL,
		state VARCHAR(24) NOT NULL,
		fail_count INT NOT NULL,
		updated_at BIGINT NOT NULL,
		PRIMARY KEY(device_id))`); err != nil {
		return err
	}
	return d.ensureRuntimeIndex(ctx, "device_kernel_state", "device_kernel_state_state", "tenant_id,state")
}

// KernelPolicy 读全局目标版本(arch -> version)。没配的架构不出现。
func (d *DB) KernelPolicy(ctx context.Context) (map[string]string, error) {
	rows, err := d.db.QueryContext(ctx, `SELECT arch,desired_version FROM kernel_policy`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]string{}
	for rows.Next() {
		var arch, version string
		if err := rows.Scan(&arch, &version); err != nil {
			return nil, err
		}
		out[arch] = version
	}
	return out, rows.Err()
}

// SetKernelPolicy 设置某个架构的目标版本。
func (d *DB) SetKernelPolicy(ctx context.Context, arch, version, actor string) error {
	if arch == "" || version == "" {
		return execution.ErrConflict
	}
	if _, err := d.db.ExecContext(ctx, `INSERT INTO kernel_policy(arch,desired_version,updated_by,updated_at)
		VALUES(?,?,?,?) ON DUPLICATE KEY UPDATE desired_version=VALUES(desired_version),
		updated_by=VALUES(updated_by), updated_at=VALUES(updated_at)`,
		arch, version, actor, time.Now().UnixMilli()); err != nil {
		return err
	}
	return nil
}

// ClearKernelPolicy 取消某个架构的目标版本(停止自动升级)。
func (d *DB) ClearKernelPolicy(ctx context.Context, arch string) error {
	_, err := d.db.ExecContext(ctx, `DELETE FROM kernel_policy WHERE arch=?`, arch)
	return err
}

// RecordDeviceKernel 记录/更新一台设备的内核状态。
//
// 【失败次数不能被这次上报冲掉】设备重连时也会走这里,如果每次都把 fail_count 归零,
// "连续失败 3 次转 blocked"就永远触发不了。所以:
//   - 版本变了(说明升级成功) → fail_count 归零
//   - 版本没变 → 保留原 fail_count
func (d *DB) RecordDeviceKernel(ctx context.Context, st execution.KernelUpgradeState) error {
	if st.DeviceID == "" || st.TenantID == "" {
		return execution.ErrConflict
	}
	if st.UpdatedAt == 0 {
		st.UpdatedAt = time.Now().UnixMilli()
	}
	_, err := d.db.ExecContext(ctx, `INSERT INTO device_kernel_state
		(device_id,tenant_id,arch,version,sha256,state,fail_count,updated_at)
		VALUES(?,?,?,?,?,?,?,?)
		ON DUPLICATE KEY UPDATE tenant_id=VALUES(tenant_id), arch=VALUES(arch),
			fail_count=IF(version=VALUES(version), fail_count, 0),
			version=VALUES(version), sha256=VALUES(sha256), state=VALUES(state),
			updated_at=VALUES(updated_at)`,
		st.DeviceID, st.TenantID, st.Arch, st.Version, st.SHA256, st.State, st.FailCount, st.UpdatedAt)
	return err
}

// BumpKernelFailure 记一次自动升级失败,达到上限直接转 blocked。
// 返回更新后的状态,便于调用方打日志。
func (d *DB) BumpKernelFailure(ctx context.Context, deviceID string) (string, int, error) {
	tx, err := d.db.BeginTx(ctx, nil)
	if err != nil {
		return "", 0, err
	}
	defer tx.Rollback()
	var count int
	err = tx.QueryRowContext(ctx, `SELECT fail_count FROM device_kernel_state WHERE device_id=? FOR UPDATE`, deviceID).Scan(&count)
	if errors.Is(err, sql.ErrNoRows) {
		return execution.KernelStateUnknown, 0, nil
	}
	if err != nil {
		return "", 0, err
	}
	count++
	state := execution.KernelStateOutdated
	if count >= execution.MaxKernelAutoFailures {
		state = execution.KernelStateBlocked
	}
	if _, err := tx.ExecContext(ctx, `UPDATE device_kernel_state SET fail_count=?, state=?, updated_at=? WHERE device_id=?`,
		count, state, time.Now().UnixMilli(), deviceID); err != nil {
		return "", 0, err
	}
	return state, count, tx.Commit()
}

// DeviceKernelStates 列出某租户下所有设备的内核状态。
func (d *DB) DeviceKernelStates(ctx context.Context, tenant string) ([]execution.KernelUpgradeState, error) {
	rows, err := d.db.QueryContext(ctx, `SELECT device_id,tenant_id,arch,version,sha256,state,fail_count,updated_at
		FROM device_kernel_state WHERE tenant_id=? ORDER BY updated_at DESC`, tenant)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []execution.KernelUpgradeState
	for rows.Next() {
		var st execution.KernelUpgradeState
		if err := rows.Scan(&st.DeviceID, &st.TenantID, &st.Arch, &st.Version, &st.SHA256, &st.State, &st.FailCount, &st.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, st)
	}
	return out, rows.Err()
}

// DeviceKernelState 读一台设备的内核状态(没有记录时返回 false)。
func (d *DB) DeviceKernelState(ctx context.Context, deviceID string) (execution.KernelUpgradeState, bool, error) {
	var st execution.KernelUpgradeState
	err := d.db.QueryRowContext(ctx, `SELECT device_id,tenant_id,arch,version,sha256,state,fail_count,updated_at
		FROM device_kernel_state WHERE device_id=?`, deviceID).
		Scan(&st.DeviceID, &st.TenantID, &st.Arch, &st.Version, &st.SHA256, &st.State, &st.FailCount, &st.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return execution.KernelUpgradeState{}, false, nil
	}
	if err != nil {
		return execution.KernelUpgradeState{}, false, err
	}
	return st, true, nil
}

// OutdatedKernelDevices 取出所有"该升级但还没升"的设备(含过期 blocked 的查询另做)。
func (d *DB) OutdatedKernelDevices(ctx context.Context, state string) ([]execution.KernelUpgradeState, error) {
	rows, err := d.db.QueryContext(ctx, `SELECT device_id,tenant_id,arch,version,sha256,state,fail_count,updated_at
		FROM device_kernel_state WHERE state=? ORDER BY updated_at ASC`, state)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []execution.KernelUpgradeState
	for rows.Next() {
		var st execution.KernelUpgradeState
		if err := rows.Scan(&st.DeviceID, &st.TenantID, &st.Arch, &st.Version, &st.SHA256, &st.State, &st.FailCount, &st.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, st)
	}
	return out, rows.Err()
}

// DeviceBusy 判断一台设备上是否还有未跑完的任务(排队/运行/等待都算)。
//
// 【自动升级不许打断任务】升级要重启内核,设备正在跑任务时重启等于把任务撕掉。
// 这里和 dispatch 的取消逻辑用同一组状态,口径保持一致。
func (d *DB) DeviceBusy(ctx context.Context, tenant, deviceID string) (bool, error) {
	var n int
	err := d.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM execution_runs
		WHERE tenant_id=? AND device_id=? AND state IN ('queued','running','waiting','canceling')`,
		tenant, deviceID).Scan(&n)
	if err != nil {
		return false, err
	}
	return n > 0, nil
}

// AllDeviceKernelStates 列出全部租户的设备内核状态(自动升级是全局的,不分租户判断)。
func (d *DB) AllDeviceKernelStates(ctx context.Context) ([]execution.KernelUpgradeState, error) {
	rows, err := d.db.QueryContext(ctx, `SELECT device_id,tenant_id,arch,version,sha256,state,fail_count,updated_at
		FROM device_kernel_state ORDER BY updated_at ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []execution.KernelUpgradeState
	for rows.Next() {
		var st execution.KernelUpgradeState
		if err := rows.Scan(&st.DeviceID, &st.TenantID, &st.Arch, &st.Version, &st.SHA256, &st.State, &st.FailCount, &st.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, st)
	}
	return out, rows.Err()
}
