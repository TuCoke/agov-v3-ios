package store

import (
	"autogov1/v2/core/operation"
	"context"
	"crypto/rand"
	"database/sql"
	"time"
)

// materialAuditTx 与素材变更同事务，诊断日志队列不能替代此审计。
func (d *DB) materialAuditTx(ctx context.Context, tx *sql.Tx, tenant, target, kind, action, run string) error {
	actor := "system:material-store"
	if p, ok := operation.PrincipalFromContext(ctx); ok {
		if p.TenantID != tenant {
			return ErrForbidden
		}
		if p.ActorID != "" {
			actor = p.ActorID
		} else if p.CredentialID != "" {
			actor = "card:" + p.CredentialID
		}
	}
	_, err := tx.ExecContext(ctx, `INSERT INTO interaction_events(tenant_id,id,actor_id,source,action,target_kind,target_id,run_id,phase,at_ms) VALUES(?,?,?,?,?,?,?,?,?,?)`, tenant, "ev"+rand.Text(), actor, "materials", action, kind, target, run, "returned", time.Now().UnixMilli())
	return err
}
