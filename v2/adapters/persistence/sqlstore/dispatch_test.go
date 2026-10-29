package store

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"autogov1/v2/core/devices"
	"autogov1/v2/core/execution"
	"autogov1/v2/core/operation"
)

// 本组覆盖持久执行权和故障恢复的不变量；按用户要求仅编写，不在本轮运行。
func durableRunDB(t *testing.T) *DB {
	t.Helper()
	previous := secretAEAD
	previousReaders := secretReaders
	t.Cleanup(func() { secretAEAD = previous; secretReaders = previousReaders })
	t.Setenv("AUTOGO_V2_TOKEN_KEY", strings.Repeat("12", 32))
	t.Setenv("AUTOGO_V2_TOKEN_DECRYPT_KEYS", "")
	if err := InitSecretKey(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	return runDB(t)
}

func createDurableRun(t *testing.T, db *DB, tenant, id string) execution.Run {
	t.Helper()
	run := execution.Run{TenantID: tenant, ID: id, BatchID: "batch-" + id, DeviceID: "shared-phone", Flow: "固定流程", Steps: 1,
		Dispatch: &execution.DispatchSpec{Kind: "workflow", Owner: "origin", Principal: operation.Principal{TenantID: tenant, ActorID: "user"}, Payload: []byte(`{"steps":[]}`), ExpiresAt: time.Now().Add(time.Hour).UnixMilli()}}
	if _, created, err := db.CreateBatch(context.Background(), []execution.Run{run}, id, strings.Repeat("a", 64)); err != nil || !created {
		t.Fatalf("预约失败: %v", err)
	}
	return run
}

func TestDurableDispatchProtectsPhysicalDeviceAcrossTenants(t *testing.T) {
	db := durableRunDB(t)
	ctx := context.Background()
	a := createDurableRun(t, db, "tenant-a", "run-a")
	b := createDurableRun(t, db, "tenant-b", "run-b")
	lease, err := db.ClaimDispatch(ctx, a.TenantID, a.ID, "worker-a", 32, 8)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.ClaimDispatch(ctx, b.TenantID, b.ID, "worker-b", 32, 8); !errors.Is(err, execution.ErrDispatchBusy) {
		t.Fatalf("物理设备被两个租户同时领取: %v", err)
	}
	if err := db.Transition(ctx, a.TenantID, a.ID, execution.Canceled, 0); !errors.Is(err, execution.ErrDispatchLeaseLost) {
		t.Fatalf("没有租约的调用方覆盖了运行: %v", err)
	}
	if err := db.CheckDispatchAccess(ctx, a.DeviceID); !errors.Is(err, execution.ErrDispatchLeaseLost) {
		t.Fatal("未持有租约的写入口未被阻止", err)
	}
	if err := db.CheckDispatchAccess(execution.WithDispatchLease(ctx, lease), a.DeviceID); err != nil {
		t.Fatal(err)
	}
}

func TestDurableDispatchExpiredOwnerCannotFinishOrReplay(t *testing.T) {
	db := durableRunDB(t)
	ctx := context.Background()
	run := createDurableRun(t, db, "tenant", "run")
	lease, err := db.ClaimDispatch(ctx, run.TenantID, run.ID, "worker", 32, 8)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.db.Exec(`UPDATE execution_dispatches SET lease_until=0 WHERE run_id=?`, run.ID); err != nil {
		t.Fatal(err)
	}
	if err := db.ReapDispatches(ctx, 50); err != nil {
		t.Fatal(err)
	}
	saved, err := db.GetRun(ctx, run.TenantID, run.ID)
	if err != nil || saved.State != execution.Interrupted {
		t.Fatal("失联任务没有保留中断记录", err)
	}
	if err := db.FinishDispatch(ctx, lease, execution.Completed, 1, execution.Outcome{StopReason: "late", SuccessBy: "none"}); !errors.Is(err, execution.ErrDispatchLeaseLost) {
		t.Fatal("迟到执行者覆盖了终态", err)
	}
	if err := db.CheckDeviceHold(ctx, run.DeviceID); !errors.Is(err, devices.ErrDeviceHeld) {
		t.Fatal("失联后未隔离设备", err)
	}
	if _, err := db.ClaimDispatch(ctx, run.TenantID, run.ID, "replacement", 32, 8); !errors.Is(err, execution.ErrConflict) {
		t.Fatal("已开始任务被自动重播", err)
	}
}

func TestDurableDispatchCancelBeforeClaimDoesNotStart(t *testing.T) {
	db := durableRunDB(t)
	ctx := context.Background()
	run := createDurableRun(t, db, "tenant", "run")
	if err := db.RequestCancelDispatch(ctx, run.TenantID, run.ID, "user"); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ClaimDispatch(ctx, run.TenantID, run.ID, "worker", 32, 8); !errors.Is(err, execution.ErrConflict) {
		t.Fatal("已取消任务仍被领取", err)
	}
	items, err := db.PendingDispatches(ctx, "worker", run.DeviceID, 20)
	if err != nil || len(items) != 0 {
		t.Fatal("已取消任务仍进入恢复列表", err)
	}
}

func TestSharedControlLeaseBlocksDispatchAndReceivesTakeover(t *testing.T) {
	db := durableRunDB(t)
	ctx := context.Background()
	card := seedTenantCard(t, db, "tenant", "shared-control-card", 10)
	if err := db.EnsureDevice(ctx, "tenant", card, "shared-phone", "", "model"); err != nil {
		t.Fatal(err)
	}
	run := createDurableRun(t, db, "tenant", "run")
	control, err := db.AcquireControlLease(ctx, "tenant", run.DeviceID, "other-instance", "session")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.ClaimDispatch(ctx, run.TenantID, run.ID, "dispatcher", 32, 8); !errors.Is(err, execution.ErrDispatchBusy) {
		t.Fatal("普通控制会话与派发并发持有设备", err)
	}
	if err := db.CancelDispatchesForDevice(ctx, "tenant", run.DeviceID, "operator"); err != nil {
		t.Fatal(err)
	}
	requested, err := db.RenewControlLease(ctx, control)
	if err != nil || !requested {
		t.Fatal("另一实例未收到人工接管取消", err)
	}
	if err := db.CheckDispatchAccess(execution.WithDispatchLease(ctx, control), run.DeviceID); !errors.Is(err, context.Canceled) {
		t.Fatal("取消后仍允许新写命令", err)
	}
	if err := db.ReleaseControlLease(ctx, control); err != nil {
		t.Fatal(err)
	}
}
