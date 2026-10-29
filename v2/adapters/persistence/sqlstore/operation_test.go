package store

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"autogov1/v2/core/operation"
)

func TestOperationJournalAtomicityAndManualResolution(t *testing.T) {
	db, err := Open(filepath.Join(t.TempDir(), "operations.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx := context.Background()
	if err := db.InitOperations(ctx); err != nil {
		t.Fatal(err)
	}
	r := operation.Record{ID: "one", TenantID: "a", ActorID: "creator", Capability: "call", Target: operation.Target{Kind: "http", ID: "erp"}, State: operation.Queued, Version: 1}
	if _, created, err := db.ReserveOperation(ctx, r, "key", strings.Repeat("a", 64)); err != nil || !created {
		t.Fatal(err)
	}
	if claimed, err := db.AcquireOperationTarget(ctx, r); err != nil || !claimed {
		t.Fatal(err)
	}
	other := r
	other.ID = "two"
	if _, created, err := db.ReserveOperation(ctx, other, "other-key", strings.Repeat("b", 64)); err != nil || !created {
		t.Fatal("另一操作预约失败", err)
	}
	if claimed, err := db.AcquireOperationTarget(ctx, other); err != nil || claimed {
		t.Fatal("不同操作并发占用目标", err)
	}
	if _, err := db.ChangeOperation(ctx, "a", r.ID, operation.Queued, operation.Running, ""); err != nil {
		t.Fatal(err)
	}
	// 事件表写失败时，状态与控制权释放均不能提前提交。
	if _, err := db.db.Exec(`CREATE TRIGGER fail_op_event BEFORE INSERT ON operation_events WHEN NEW.seq=3 BEGIN SELECT RAISE(ABORT,'模拟事件失败'); END`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ChangeOperation(ctx, "a", r.ID, operation.Running, operation.Succeeded, ""); err == nil {
		t.Fatal("事件失败被忽略")
	}
	if current, err := db.GetOperation(ctx, "a", r.ID); err != nil || current.State != operation.Running || current.Version != 2 {
		t.Fatal("状态未回滚", current, err)
	}
	if claimed, err := db.AcquireOperationTarget(ctx, other); err != nil || claimed {
		t.Fatal("失败事务提前释放控制权", err)
	}
	if _, err := db.db.Exec(`DROP TRIGGER fail_op_event`); err != nil {
		t.Fatal(err)
	}
	unknown, err := db.ChangeOperation(ctx, "a", r.ID, operation.Running, operation.Unknown, "uncertain")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.ResolveOperation(ctx, "b", r.ID, unknown.Version, operation.Failed, "admin", "已核对"); !errors.Is(err, operation.ErrNotFound) {
		t.Fatal("跨租户核对", err)
	}
	if _, err := db.ResolveOperation(ctx, "a", r.ID, unknown.Version-1, operation.Failed, "admin", "已核对"); !errors.Is(err, operation.ErrConflict) {
		t.Fatal("过期版本覆盖状态", err)
	}
	resolved, err := db.ResolveOperation(ctx, "a", r.ID, unknown.Version, operation.Succeeded, "admin", "已在业务系统确认成功")
	if err != nil || resolved.ResolvedBy != "admin" || resolved.ActorID != "creator" {
		t.Fatal("核对归属错误", resolved, err)
	}
	if claimed, err := db.AcquireOperationTarget(ctx, other); err != nil || !claimed {
		t.Fatal("核对后控制权未释放", err)
	}
	events, err := db.OperationEvents(ctx, "a", r.ID)
	if err != nil || len(events) != 4 || events[3].ActorID != "admin" || events[3].Note == "" {
		t.Fatal("核对审计缺失", events, err)
	}
}
