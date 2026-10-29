package store

import (
	"autogov1/v2/core/execution"
	"context"
	"testing"
)

func TestKernelAcknowledgmentIsNotVerification(t *testing.T) {
	db := durableRunDB(t)
	ctx := context.Background()
	run := createDurableRun(t, db, "tenant", "upgrade-run")
	lease, err := db.ClaimDispatch(ctx, run.TenantID, run.ID, "worker", 32, 8)
	if err != nil {
		t.Fatal(err)
	}
	ctx = execution.WithDispatchLease(ctx, lease)
	record := execution.KernelUpdate{TenantID: run.TenantID, RunID: run.ID, DeviceID: run.DeviceID, OldSession: "old", Version: "1.2.3", Arch: "arm64", SHA256: "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"}
	if err := db.BeginKernelUpdate(ctx, record); err != nil {
		t.Fatal(err)
	}
	if err := db.FinishKernelUpdate(ctx, run.TenantID, run.ID, "acknowledged", ""); err != nil {
		t.Fatal(err)
	}
	current, err := db.GetKernelUpdate(ctx, run.TenantID, run.ID)
	if err != nil || current.State != "acknowledged" {
		t.Fatalf("ACK 状态不正确: %+v %v", current, err)
	}
	if err := db.FinishKernelUpdate(ctx, run.TenantID, run.ID, "verified", "old"); err == nil {
		t.Fatal("旧连接被当作新版重连")
	}
	if err := db.FinishKernelUpdate(ctx, run.TenantID, run.ID, "verified", "new"); err != nil {
		t.Fatal(err)
	}
	if err := db.FinishKernelUpdate(ctx, run.TenantID, run.ID, "unknown", ""); err == nil {
		t.Fatal("迟到结果覆盖已核对升级")
	}
	if _, err := db.GetKernelUpdate(ctx, "other-tenant", run.ID); err == nil {
		t.Fatal("升级记录跨租户可见")
	}
}
