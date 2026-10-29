package store

import (
	"context"
	"errors"
	"strings"
	"testing"

	"autogov1/v2/core/devices"
	"autogov1/v2/core/execution"
	"autogov1/v2/core/workflow"
)

// 本组只编写恢复边界断言，不在本轮运行数据库或测试。
func parkedWorkflow(t *testing.T) (*DB, execution.Run, execution.DispatchLease, workflow.Wait) {
	t.Helper()
	db := durableRunDB(t)
	ctx := context.Background()
	run := createDurableRun(t, db, "tenant", "wait-run")
	lease, err := db.ClaimDispatch(ctx, run.TenantID, run.ID, "first", 32, 8)
	if err != nil {
		t.Fatal(err)
	}
	w, _, err := (workflow.WaitService{Repository: db}).Open(execution.WithDispatchLease(ctx, lease), run.TenantID, run.ID, 0, workflow.WaitSpec{Kind: "human", SaveAs: "approval", TimeoutSeconds: 600})
	if err != nil {
		t.Fatal(err)
	}
	saved := execution.WorkflowCheckpoint{TenantID: run.TenantID, RunID: run.ID, DeviceID: run.DeviceID, DefinitionDigest: strings.Repeat("a", 64), Step: 0, WaitID: w.ID, Phase: "waiting", Values: map[string]string{"私有结果": "保留内容"}}
	if err := db.ParkWorkflow(ctx, lease, saved); err != nil {
		t.Fatal(err)
	}
	return db, run, lease, w
}

func TestWaitingWorkflowReleasesSlotButReservesDevice(t *testing.T) {
	db, run, old, _ := parkedWorkflow(t)
	ctx := context.Background()
	current, err := db.GetRun(ctx, run.TenantID, run.ID)
	if err != nil || current.State != execution.Waiting {
		t.Fatalf("未挂起: %v %v", current.State, err)
	}
	var active int
	if err := db.db.QueryRow(`SELECT COUNT(*) FROM execution_device_leases WHERE token<>''`).Scan(&active); err != nil || active != 0 {
		t.Fatalf("等待仍占用执行槽: %d %v", active, err)
	}
	other := createDurableRun(t, db, "tenant", "later-run")
	if _, err := db.ClaimDispatch(ctx, other.TenantID, other.ID, "other", 32, 8); !errors.Is(err, execution.ErrDispatchBusy) {
		t.Fatalf("其他任务抢走等待现场: %v", err)
	}
	if err := db.CheckDispatchAccess(ctx, run.DeviceID); !errors.Is(err, execution.ErrDispatchBusy) {
		t.Fatalf("无租约入口绕过等待预约: %v", err)
	}
	if err := db.Transition(execution.WithDispatchLease(ctx, old), run.TenantID, run.ID, execution.Running, 0); !errors.Is(err, execution.ErrDispatchLeaseLost) {
		t.Fatalf("旧租约能恢复运行: %v", err)
	}
}

func TestWaitingWorkflowRestoresValuesAfterHumanReturns(t *testing.T) {
	db, run, old, w := parkedWorkflow(t)
	ctx := context.Background()
	items, err := db.PendingDispatches(ctx, "second", run.DeviceID, 20)
	if err != nil || len(items) != 0 {
		t.Fatalf("未返回的等待被重复领取: %d %v", len(items), err)
	}
	if _, err := db.ResolveWait(ctx, run.TenantID, w.ID, w.Version, []byte(`{"approved":true}`), "operator"); err != nil {
		t.Fatal(err)
	}
	items, err = db.PendingDispatches(ctx, "second", run.DeviceID, 20)
	if err != nil || len(items) != 1 {
		t.Fatalf("等待返回没有进入恢复队列: %d %v", len(items), err)
	}
	lease, err := db.ClaimDispatch(ctx, run.TenantID, run.ID, "second", 32, 8)
	if err != nil {
		t.Fatal(err)
	}
	saved, err := db.LoadWorkflowCheckpoint(ctx, lease)
	if err != nil || saved.Values["私有结果"] != "保留内容" || saved.WaitID != w.ID {
		t.Fatalf("恢复变量或等待标识丢失: %v", err)
	}
	if err := db.ConsumeWorkflowCheckpoint(ctx, old); !errors.Is(err, execution.ErrDispatchLeaseLost) {
		t.Fatalf("旧执行者消费了新租约的检查点: %v", err)
	}
	if err := db.ConsumeWorkflowCheckpoint(ctx, lease); err != nil {
		t.Fatal(err)
	}
	if _, err := db.db.Exec(`UPDATE execution_dispatches SET lease_until=0 WHERE run_id=?`, run.ID); err != nil {
		t.Fatal(err)
	}
	if err := db.ReapDispatches(ctx, 50); err != nil {
		t.Fatal(err)
	}
	current, err := db.GetRun(ctx, run.TenantID, run.ID)
	if err != nil || current.State != execution.Interrupted {
		t.Fatalf("消费后失联不能重放: %v %v", current.State, err)
	}
	if err := db.CheckDeviceHold(ctx, run.DeviceID); !errors.Is(err, devices.ErrDeviceHeld) {
		t.Fatalf("在途结果没有隔离: %v", err)
	}
}

func TestReclaimedWaitingBeforeConsumptionCanParkAgain(t *testing.T) {
	db, run, _, w := parkedWorkflow(t)
	ctx := context.Background()
	if _, err := db.ResolveWait(ctx, run.TenantID, w.ID, w.Version, []byte(`{"approved":true}`), "operator"); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ClaimDispatch(ctx, run.TenantID, run.ID, "second", 32, 8); err != nil {
		t.Fatal(err)
	}
	if _, err := db.db.Exec(`UPDATE execution_dispatches SET lease_until=0 WHERE run_id=?`, run.ID); err != nil {
		t.Fatal(err)
	}
	if err := db.ReapDispatches(ctx, 50); err != nil {
		t.Fatal(err)
	}
	current, err := db.GetRun(ctx, run.TenantID, run.ID)
	if err != nil || current.State != execution.Waiting {
		t.Fatalf("尚未消费的等待未保留: %v %v", current.State, err)
	}
	if err := db.CheckDeviceHold(ctx, run.DeviceID); err != nil {
		t.Fatalf("纯等待恢复被误判为动作未知: %v", err)
	}
	if _, err := db.ClaimDispatch(ctx, run.TenantID, run.ID, "third", 32, 8); err != nil {
		t.Fatal(err)
	}
}

func TestCancelParkedWorkflowInvalidatesConfirmation(t *testing.T) {
	db, run, _, w := parkedWorkflow(t)
	ctx := context.Background()
	if err := db.RequestCancelDispatch(ctx, run.TenantID, run.ID, "operator"); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ResolveWait(ctx, run.TenantID, w.ID, w.Version, []byte(`{"approved":true}`), "operator"); !errors.Is(err, workflow.ErrWait) {
		t.Fatalf("取消后仍接受等待结果: %v", err)
	}
	current, err := db.GetRun(ctx, run.TenantID, run.ID)
	if err != nil || current.State != execution.Canceled {
		t.Fatalf("等待任务未取消: %v %v", current.State, err)
	}
	if err := db.CheckDispatchAccess(ctx, run.DeviceID); err != nil {
		t.Fatalf("取消后仍保留预约: %v", err)
	}
}
