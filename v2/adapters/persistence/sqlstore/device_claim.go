package store

import (
	"context"
	"crypto/rand"
	"database/sql"
	"errors"
	"strings"
	"time"

	"autogov1/v2/core/devices"
	"autogov1/v2/core/identity/access"
)

type DeviceClaimStatus struct {
	Available bool `json:"ok"`
	Reinstall bool `json:"reinstallRequired,omitempty"`
	Transfer  bool `json:"transferRequired,omitempty"`
	Changed   bool `json:"-"`
}

func (d *DB) deviceIdleTx(ctx context.Context, tx *sql.Tx, device string) error {
	var n int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM execution_device_leases WHERE device_id=? AND token<>''`, device).Scan(&n); err != nil {
		return err
	}
	if n > 0 {
		return devices.ErrDeviceHeld
	}
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM device_execution_holds WHERE device_id=? AND state<>'released'`, device).Scan(&n); err != nil {
		return err
	}
	if n > 0 {
		return devices.ErrDeviceHeld
	}
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM execution_dispatches WHERE device_id=?`, device).Scan(&n); err != nil {
		return err
	}
	if n > 0 {
		return devices.ErrDeviceHeld
	}
	return nil
}

// ClaimDevice 将查询与写入分开；普通租户不能用“装机”名义删除其他租户的记录。
func (d *DB) ClaimDevice(ctx context.Context, actor perm.Identity, device string, mutate, force bool) (DeviceClaimStatus, error) {
	result := DeviceClaimStatus{}
	if actor.TenantID == "" || !actor.Can(perm.DeviceRemove) || device == "" || len(device) > 64 || strings.ContainsAny(device, "\x00\r\n\t") {
		return result, ErrForbidden
	}
	tx, err := d.db.BeginTx(ctx, nil)
	if err != nil {
		return result, err
	}
	defer tx.Rollback()
	if mutate {
		if err := d.dispatchGuard(ctx, tx); err != nil {
			return result, err
		}
	}
	var owner, removed, group string
	err = tx.QueryRowContext(ctx, `SELECT tenant_id,COALESCE(removed_from,''),COALESCE(grp,'') FROM devices WHERE id=?`, device).Scan(&owner, &removed, &group)
	if errors.Is(err, sql.ErrNoRows) {
		result.Available = true
		return result, nil
	}
	if err != nil {
		return result, err
	}
	previous := owner
	if previous == "" {
		previous = removed
	}
	if previous != actor.TenantID && (!actor.PlatformAdmin || actor.UserID == "") {
		return result, ErrNotFound
	}
	if previous == actor.TenantID && !actor.CanTouchDevice(previous, group) {
		return result, ErrNotFound
	}
	if owner == actor.TenantID {
		result.Available = true
		return result, nil
	}
	result.Transfer = previous != actor.TenantID
	result.Reinstall = owner == "" && !result.Transfer
	result.Available = result.Reinstall
	if !mutate {
		return result, nil
	}
	if result.Transfer && (!force || !actor.PlatformAdmin || actor.UserID == "") {
		return result, ErrForbidden
	}
	if err := d.deviceIdleTx(ctx, tx, device); err != nil {
		return result, err
	}
	// 直接预约给目标租户，不能先删行让旧卡在重连时抢回归属。
	if err := d.tenantRoomTx(ctx, tx, actor.TenantID, true); err != nil {
		return result, err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE devices SET tenant_id=?,removed_from='',token_hash=NULL,name='',grp='',note='',updated_at=? WHERE id=?`, actor.TenantID, time.Now().Unix(), device); err != nil {
		return result, err
	}
	if err := d.provisionDeviceTx(ctx, tx, actor.TenantID, device); err != nil {
		return result, err
	}
	actorID := actor.UserID
	if actorID == "" {
		actorID = "card:" + actor.CredentialID
	}
	if actorID == "card:" {
		return result, ErrForbidden
	}
	action := "device.reinstall"
	if result.Transfer {
		action = "device.transfer"
	}
	now, err := d.dispatchNow(ctx, tx)
	if err != nil {
		return result, err
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO interaction_events(tenant_id,id,actor_id,source,action,target_kind,target_id,run_id,phase,at_ms) VALUES(?,?,?,?,?,?,?,?,?,?)`, actor.TenantID, "ev"+rand.Text(), actorID, "provisioning", action, "device", device, "", "returned", now); err != nil {
		return result, err
	}
	result.Changed = true
	result.Available = true
	result.Reinstall = false
	result.Transfer = false
	return result, tx.Commit()
}
