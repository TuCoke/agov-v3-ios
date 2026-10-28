package store

import (
	"autogov1/v2/core/integration"
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"errors"
	"time"
)

type credentialBody struct {
	Tenant  string `json:"tenant"`
	Ref     string `json:"ref"`
	Version int64  `json:"version"`
	Secret  string `json:"secret"`
}

func (d *DB) initCredentials(ctx context.Context) error {
	_, err := d.db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS integration_credentials(tenant_id VARCHAR(64) NOT NULL,ref VARCHAR(96) NOT NULL,version BIGINT NOT NULL,enabled INT NOT NULL,body LONGBLOB NOT NULL,updated_at BIGINT NOT NULL,PRIMARY KEY(tenant_id,ref))`)
	return err
}

func (d *DB) ResolveCredential(ctx context.Context, tenant, ref string) (string, error) {
	if tenant == "" || !integration.ValidCredentialRef(ref) {
		return "", integration.ErrCredential
	}
	var cipher []byte
	var version int64
	if err := d.db.QueryRowContext(ctx, `SELECT body,version FROM integration_credentials WHERE tenant_id=? AND ref=? AND enabled=1`, tenant, ref).Scan(&cipher, &version); err != nil {
		return "", integration.ErrCredential
	}
	plain, err := OpenSecret(cipher)
	if err != nil {
		return "", integration.ErrCredential
	}
	var body credentialBody
	if json.Unmarshal([]byte(plain), &body) != nil || body.Tenant != tenant || body.Ref != ref || body.Version != version || body.Secret == "" {
		return "", integration.ErrCredential
	}
	return body.Secret, nil
}

// RotateCredential 使用版本比较并将审计与修改放在同一事务；撤销时清除加密正文。
func (d *DB) RotateCredential(ctx context.Context, tenant, ref, secret, actor string, expected int64, enabled bool) (integration.Credential, error) {
	result := integration.Credential{Ref: ref, Version: expected + 1, Enabled: enabled, UpdatedAt: time.Now().UnixMilli()}
	if tenant == "" || len(tenant) > 64 || actor == "" || len(actor) > 128 || expected < 0 || !integration.ValidCredentialRef(ref) || len(secret) > 64<<10 || (enabled && secret == "") {
		return result, integration.ErrCredential
	}
	tx, err := d.db.BeginTx(ctx, nil)
	if err != nil {
		return result, err
	}
	defer tx.Rollback()
	var previous int64
	err = tx.QueryRowContext(ctx, `SELECT version FROM integration_credentials WHERE tenant_id=? AND ref=?`+d.forUpdate(), tenant, ref).Scan(&previous)
	exists := err == nil
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return result, err
	}
	if (exists && previous != expected) || (!exists && expected != 0) {
		return result, integration.ErrCredential
	}
	var sealed []byte
	if enabled {
		body, _ := json.Marshal(credentialBody{tenant, ref, result.Version, secret})
		sealed = SealSecret(string(body))
		if len(sealed) == 0 {
			return result, integration.ErrCredential
		}
	} else {
		sealed = []byte{}
	}
	flag := 0
	if enabled {
		flag = 1
	}
	if exists {
		res, updateErr := tx.ExecContext(ctx, `UPDATE integration_credentials SET version=?,enabled=?,body=?,updated_at=? WHERE tenant_id=? AND ref=? AND version=?`, result.Version, flag, sealed, result.UpdatedAt, tenant, ref, expected)
		if updateErr != nil {
			return result, updateErr
		}
		n, e := res.RowsAffected()
		if e != nil || n != 1 {
			return result, integration.ErrCredential
		}
	} else {
		_, err = tx.ExecContext(ctx, `INSERT INTO integration_credentials(tenant_id,ref,version,enabled,body,updated_at) VALUES(?,?,?,?,?,?)`, tenant, ref, result.Version, flag, sealed, result.UpdatedAt)
		if err != nil {
			return result, integration.ErrCredential
		}
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO interaction_events(tenant_id,id,actor_id,source,action,target_kind,target_id,run_id,phase,at_ms) VALUES(?,?,?,?,?,?,?,?,?,?)`, tenant, "ev"+rand.Text(), actor, "credentials", "credential.rotate", "credential", ref, "", "returned", result.UpdatedAt)
	if err != nil {
		return result, err
	}
	return result, tx.Commit()
}

func (d *DB) ListCredentials(ctx context.Context, tenant string) ([]integration.Credential, error) {
	items := []integration.Credential{}
	if tenant == "" {
		return items, ErrForbidden
	}
	rows, err := d.db.QueryContext(ctx, `SELECT ref,version,enabled,updated_at FROM integration_credentials WHERE tenant_id=? ORDER BY ref LIMIT 1000`, tenant)
	if err != nil {
		return items, err
	}
	defer rows.Close()
	for rows.Next() {
		var item integration.Credential
		var enabled int
		if err := rows.Scan(&item.Ref, &item.Version, &enabled, &item.UpdatedAt); err != nil {
			return items, err
		}
		item.Enabled = enabled == 1
		items = append(items, item)
	}
	return items, rows.Err()
}
