package store

import (
	"context"
	"errors"
	"testing"

	"autogov1/v2/core/devices"
	"autogov1/v2/core/execution"
)

// 明确失败可以交接同设备下一任务，旧任务不能再使用已经交接的执行权。
func TestSessionDefiniteFailureHandsOffWithoutQuarantine(t *testing.T) {
	db := durableRunDB(t)
	ctx := context.Background()
	first := createDurableRun(t, db, "tenant", "session-first")
	second := createDurableRun(t, db, "tenant", "session-second")
	lease, err := db.ClaimDispatch(ctx, first.TenantID, first.ID, "worker", 32, 8)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.ClaimDispatch(ctx, second.TenantID, second.ID, "worker", 32, 8); !errors.Is(err, execution.ErrDispatchBusy) {
		t.Fatal("前一任务尚未结束就交接设备", err)
	}
	if err := db.FinishDispatch(ctx, lease, execution.Failed, 0, execution.Outcome{StopReason: "setup_failed", SuccessBy: "none"}); err != nil {
		t.Fatal(err)
	}
	if err := db.CheckDeviceHold(ctx, first.DeviceID); err != nil {
		t.Fatal("明确失败遗留隔离", err)
	}
	next, err := db.ClaimDispatch(ctx, second.TenantID, second.ID, "worker", 32, 8)
	if err != nil {
		t.Fatal("后一任务无法领取", err)
	}
	if err := db.CheckDispatchAccess(execution.WithDispatchLease(ctx, lease), first.DeviceID); !errors.Is(err, execution.ErrDispatchLeaseLost) {
		t.Fatal("旧任务仍有执行权", err)
	}
	if err := db.CheckDispatchAccess(execution.WithDispatchLease(ctx, next), second.DeviceID); err != nil {
		t.Fatal("新任务执行权不可用", err)
	}
}

// 取消期间只有受限收尾可使用原租约，不能借收尾标记继续点击。
func TestCancelingSessionAllowsOnlyRestrictedCleanup(t *testing.T) {
	db := durableRunDB(t)
	ctx := context.Background()
	run := createDurableRun(t, db, "tenant", "session-cancel")
	lease, err := db.ClaimDispatch(ctx, run.TenantID, run.ID, "worker", 32, 8)
	if err != nil {
		t.Fatal(err)
	}
	if err := db.RequestCancelDispatch(ctx, run.TenantID, run.ID, "user"); err != nil {
		t.Fatal(err)
	}
	owned := execution.WithDispatchLease(ctx, lease)
	if err := db.CheckDispatchAccess(owned, run.DeviceID); !errors.Is(err, execution.ErrDispatchLeaseLost) {
		t.Fatal("停止后普通写入未被阻止", err)
	}
	cleanup := devices.WithCleanup(owned, run.DeviceID)
	if err := db.CheckDispatchAccess(cleanup, run.DeviceID); err != nil {
		t.Fatal("有效租约不能收尾", err)
	}
	if _, err := db.BeginDeviceCommand(cleanup, run.TenantID, run.DeviceID, "tap", run.ID, ""); !errors.Is(err, ErrForbidden) {
		t.Fatal("收尾标记允许任意写入", err)
	}
}
