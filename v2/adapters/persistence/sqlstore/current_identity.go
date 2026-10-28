package store

import (
	"context"
	"time"

	"autogov1/v2/core/identity/access"
)

// IdentityByID 供已绑定执行身份的后台任务重新核对权限，不把会话快照当作永久授权。
func (d *DB) IdentityByID(ctx context.Context, userID string) (perm.Identity, error) {
	var username, tenant, scope string
	var platform int
	err := d.db.QueryRowContext(ctx, `SELECT u.username,u.tenant_id,u.scope,u.is_platform_admin FROM users u JOIN tenants t ON t.id=u.tenant_id WHERE u.id=? AND u.status='active' AND t.status='active'`, userID).Scan(&username, &tenant, &scope, &platform)
	if err != nil {
		return perm.Identity{}, ErrForbidden
	}
	return d.identityOf(ctx, userID, username, tenant, scope, platform == 1)
}

func (d *DB) CredentialActive(ctx context.Context, tenant, hash string) bool {
	if tenant == "" || hash == "" {
		return false
	}
	var count int
	err := d.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM tokens k JOIN tenants t ON t.id=k.tenant_id WHERE k.tenant_id=? AND k.key_hash=? AND k.status='active' AND t.status='active' AND (k.expires_at IS NULL OR k.expires_at=0 OR k.expires_at>=?)`, tenant, hash, time.Now().Unix()).Scan(&count)
	return err == nil && count == 1
}

func (d *DB) TenantActive(ctx context.Context, tenant string) bool {
	var status string
	return tenant != "" && d.db.QueryRowContext(ctx, `SELECT status FROM tenants WHERE id=?`, tenant).Scan(&status) == nil && status == "active"
}
