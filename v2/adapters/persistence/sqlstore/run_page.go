package store

import (
	"autogov1/v2/core/execution"
	"context"
)

func (d *DB) RunEventsPage(ctx context.Context, tenant, id string, after, through int64, limit int) (execution.EventPage, error) {
	page := execution.EventPage{Items: []execution.Event{}}
	run, err := d.GetRun(ctx, tenant, id)
	if err != nil {
		return page, err
	}
	if after < 0 || through < 0 || through > run.Version {
		return page, execution.ErrConflict
	}
	if through == 0 {
		through = run.Version
	}
	if after > through {
		return page, execution.ErrConflict
	}
	if limit < 1 || limit > 500 {
		limit = 100
	}
	page.ThroughSequence = through
	page.NextSequence = after
	rows, err := d.db.QueryContext(ctx, `SELECT seq,state,step_no,at_ms FROM execution_events WHERE tenant_id=? AND run_id=? AND seq>? AND seq<=? ORDER BY seq LIMIT ?`, tenant, id, after, through, limit+1)
	if err != nil {
		return page, err
	}
	defer rows.Close()
	for rows.Next() {
		event := execution.Event{RunID: id}
		if err := rows.Scan(&event.Sequence, &event.State, &event.Step, &event.At); err != nil {
			return page, err
		}
		if len(page.Items) == limit {
			page.HasMore = true
			break
		}
		if event.Sequence == run.Version && execution.Terminal(event.State) {
			event.Outcome = run.Outcome
		}
		page.Items = append(page.Items, event)
		page.NextSequence = event.Sequence
	}
	return page, rows.Err()
}

// ListRunsPage 的游标取自数据库原始页，授权过滤后空页也能继续读取。
func (d *DB) ListRunsPage(ctx context.Context, tenant string, beforeAt int64, beforeID string, limit int) (execution.RunPage, error) {
	page := execution.RunPage{Items: []execution.Run{}}
	if tenant == "" {
		return page, execution.ErrNotFound
	}
	if limit < 1 || limit > 500 {
		limit = 100
	}
	query := `SELECT ` + runColumns + `,o.body FROM execution_runs r LEFT JOIN execution_run_outcomes o ON o.tenant_id=r.tenant_id AND o.run_id=r.id WHERE r.tenant_id=?`
	args := []any{tenant}
	if beforeAt > 0 {
		query += ` AND (r.created_at<? OR (r.created_at=? AND r.id<?))`
		args = append(args, beforeAt, beforeAt, beforeID)
	}
	query += ` ORDER BY r.created_at DESC,r.id DESC LIMIT ?`
	args = append(args, limit+1)
	rows, err := d.db.QueryContext(ctx, query, args...)
	if err != nil {
		return page, err
	}
	defer rows.Close()
	for rows.Next() {
		run, err := scanRun(rows, tenant, true)
		if err != nil {
			return page, err
		}
		if len(page.Items) == limit {
			page.HasMore = true
			break
		}
		page.Items = append(page.Items, run)
		page.BeforeAt = run.CreatedAt
		page.BeforeID = run.ID
	}
	return page, rows.Err()
}
