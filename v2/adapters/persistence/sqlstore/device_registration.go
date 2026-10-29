package store

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"
)

func (d *DB) tenantRoomTx(ctx context.Context, tx *sql.Tx, tenant string, growing bool) error {
	var max, used int
	var status string
	if err := tx.QueryRowContext(ctx, `SELECT COALESCE(max_devices,999),status FROM tenants WHERE id=?`, tenant).Scan(&max, &status); err != nil {
		return err
	}
	if status != "active" {
		return ErrForbidden
	}
	if !growing {
		return nil
	}
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM devices WHERE tenant_id=?`, tenant).Scan(&used); err != nil {
		return err
	}
	if !IsUnlimited(max) && used >= max {
		return ErrQuotaFull
	}
	return nil
}

func (d *DB) cardRoomTx(ctx context.Context, tx *sql.Tx, tenant, token, device string, growing bool) error {
	if token == "" {
		return nil
	}
	var max, used int
	var owner, status string
	var expiry sql.NullInt64
	if err := tx.QueryRowContext(ctx, `SELECT tenant_id,status,expires_at,COALESCE(max_devices,0) FROM tokens WHERE key_hash=?`, token).Scan(&owner, &status, &expiry, &max); err != nil {
		return err
	}
	if owner != tenant || status != "active" || (expiry.Valid && expiry.Int64 > 0 && expiry.Int64 <= time.Now().Unix()) {
		return ErrForbidden
	}
	if !growing {
		return nil
	}
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM devices WHERE token_hash=? AND id<>?`, token, device).Scan(&used); err != nil {
		return err
	}
	if !IsUnlimited(max) && used >= max {
		return ErrQuotaFull
	}
	return nil
}

// ensureDeviceTx 让归属判定、租户/卡名额与登记共用事务，数据库故障不能放行。
func (d *DB) ensureDeviceTx(ctx context.Context, tenant, token, id, name, model string) error {
	if tenant == "" || id == "" || len(id) > 64 || strings.ContainsAny(id, "\x00\r\n\t") {
		return ErrForbidden
	}
	tx, err := d.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := d.dispatchGuard(ctx, tx); err != nil {
		return err
	}
	var owner, previousToken string
	err = tx.QueryRowContext(ctx, `SELECT tenant_id,COALESCE(token_hash,'') FROM devices WHERE id=?`, id).Scan(&owner, &previousToken)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	exists := err == nil
	if exists && owner == "" {
		return ErrRemoved
	}
	if exists && owner != tenant {
		return ErrForbidden
	}
	if err := d.tenantRoomTx(ctx, tx, tenant, !exists); err != nil {
		return err
	}
	if err := d.cardRoomTx(ctx, tx, tenant, token, id, !exists || previousToken != token); err != nil {
		return err
	}
	now := time.Now().Unix()
	if exists {
		if token != "" {
			if _, err := tx.ExecContext(ctx, `UPDATE devices SET token_hash=?,updated_at=? WHERE id=? AND tenant_id=?`, token, now, id, tenant); err != nil {
				return err
			}
		}
	} else {
		if _, err := tx.ExecContext(ctx, `INSERT INTO devices(id,tenant_id,token_hash,name,model,created_at,updated_at) VALUES(?,?,?,?,?,?,?)`, id, tenant, token, name, model, now, now); err != nil {
			return err
		}
	}
	if err := d.activateProvisionedDeviceTx(ctx, tx, tenant, id); err != nil {
		return err
	}
	return tx.Commit()
}
