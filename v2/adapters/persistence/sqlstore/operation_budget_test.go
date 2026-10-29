package store

import (
	"context"
	"errors"
	"strings"
	"testing"

	"autogov1/v2/core/operation"
)

// 本轮仅编写，不运行；失联调用不能被后续迟到结果伪装成成功。
func TestOperationBudgetExpiryRetainsUncertainTarget(t *testing.T) {
	db := runDB(t)
	ctx := context.Background()
	if err := db.InitOperations(ctx); err != nil {
		t.Fatal(err)
	}
	record := operation.Record{TenantID: "tenant", ID: "request", Target: operation.Target{Kind: "http", ID: "business"}, State: operation.Queued, Version: 1, TimeoutMS: 1000}
	if _, _, err := db.ReserveOperation(ctx, record, "key", strings.Repeat("a", 64)); err != nil {
		t.Fatal(err)
	}
	if claimed, err := db.AcquireOperationTarget(ctx, record); err != nil || !claimed {
		t.Fatal(err)
	}
	if _, err := db.ChangeOperation(ctx, "tenant", record.ID, operation.Queued, operation.Running, ""); err != nil {
		t.Fatal(err)
	}
	if _, err := db.db.Exec(`UPDATE operation_slots SET expires_at=0`); err != nil {
		t.Fatal(err)
	}
	if err := db.ReapOperationBudget(ctx, 50); err != nil {
		t.Fatal(err)
	}
	stored, err := db.GetOperation(ctx, "tenant", record.ID)
	if err != nil || stored.State != operation.Unknown {
		t.Fatal("失联没有变成结果未知", err)
	}
	if _, err := db.ChangeOperation(ctx, "tenant", record.ID, operation.Running, operation.Succeeded, ""); !errors.Is(err, operation.ErrConflict) {
		t.Fatal("迟到完成覆盖未知结果", err)
	}
	var owner string
	if err := db.db.QueryRow(`SELECT operation_id FROM operation_targets WHERE tenant_id='tenant' AND target_kind='http' AND target_id='business'`).Scan(&owner); err != nil || owner != record.ID {
		t.Fatal("未知调用提前释放目标", err)
	}
}
