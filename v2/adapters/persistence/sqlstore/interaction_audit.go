package store

import (
	"context"
	"crypto/rand"
	"fmt"
	"time"

	"autogov1/v2/core/audit"
)

func (d *DB) initInteractionAudit(ctx context.Context) error {
	statement := `CREATE TABLE IF NOT EXISTS interaction_events (tenant_id VARCHAR(64) NOT NULL,id VARCHAR(64) NOT NULL,actor_id VARCHAR(128) NOT NULL,source VARCHAR(24) NOT NULL,action VARCHAR(128) NOT NULL,target_kind VARCHAR(24) NOT NULL,target_id VARCHAR(128) NOT NULL,run_id VARCHAR(96) NOT NULL,phase VARCHAR(24) NOT NULL,at_ms BIGINT NOT NULL,PRIMARY KEY(tenant_id,id))`
	if d.driver == "mysql" {
		statement = statement[:len(statement)-1] + `, INDEX interaction_history(tenant_id,at_ms,id))`
	}
	if _, err := d.db.ExecContext(ctx, statement); err != nil {
		return err
	}
	if d.driver == "sqlite" {
		_, err := d.db.ExecContext(ctx, `CREATE INDEX IF NOT EXISTS interaction_history ON interaction_events(tenant_id,at_ms,id)`)
		return err
	}
	return nil
}

// AppendAuditEvents 一次请求涉及多台设备时同事务写入，不会只留下半份授权请求记录。
func (d *DB) AppendAuditEvents(ctx context.Context, events []audit.Event) error {
	if len(events) == 0 {
		return nil
	}
	if len(events) > 2000 {
		return fmt.Errorf("审计批次超过限制")
	}
	tenant := events[0].TenantID
	tx, err := d.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, event := range events {
		if tenant == "" || event.TenantID != tenant || len(tenant) > 64 || len(event.ActorID) > 128 || len(event.Action) > 128 || len(event.TargetID) > 128 || len(event.RunID) > 96 || len(event.Source) > 24 || len(event.Phase) > 24 || len(event.TargetKind) > 24 {
			return fmt.Errorf("审计元数据无效")
		}
		event.ID = "ev" + rand.Text()
		event.At = time.Now().UnixMilli()
		if _, err := tx.ExecContext(ctx, `INSERT INTO interaction_events(tenant_id,id,actor_id,source,action,target_kind,target_id,run_id,phase,at_ms) VALUES(?,?,?,?,?,?,?,?,?,?)`, tenant, event.ID, event.ActorID, event.Source, event.Action, event.TargetKind, event.TargetID, event.RunID, event.Phase, event.At); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (d *DB) AuditEvents(ctx context.Context, tenant, target string, beforeAt int64, beforeID string, limit int) (audit.Page, error) {
	page := audit.Page{Items: []audit.Event{}}
	if tenant == "" {
		return page, ErrForbidden
	}
	if limit < 1 || limit > 500 {
		limit = 100
	}
	query := `SELECT id,actor_id,source,action,target_kind,target_id,run_id,phase,at_ms FROM interaction_events WHERE tenant_id=?`
	args := []any{tenant}
	if target != "" {
		query += ` AND target_kind='device' AND target_id=?`
		args = append(args, target)
	}
	if beforeAt > 0 {
		query += ` AND (at_ms<? OR (at_ms=? AND id<?))`
		args = append(args, beforeAt, beforeAt, beforeID)
	}
	query += ` ORDER BY at_ms DESC,id DESC LIMIT ?`
	args = append(args, limit+1)
	rows, err := d.db.QueryContext(ctx, query, args...)
	if err != nil {
		return page, err
	}
	defer rows.Close()
	for rows.Next() {
		event := audit.Event{TenantID: tenant}
		if err := rows.Scan(&event.ID, &event.ActorID, &event.Source, &event.Action, &event.TargetKind, &event.TargetID, &event.RunID, &event.Phase, &event.At); err != nil {
			return page, err
		}
		page.Items = append(page.Items, event)
	}
	if len(page.Items) > limit {
		page.Items = page.Items[:limit]
		last := page.Items[limit-1]
		page.BeforeAt = last.At
		page.BeforeID = last.ID
	}
	return page, rows.Err()
}
