package store

import (
	"autogov1/v2/core/devices"
	"autogov1/v2/core/identity/access"
	"context"
	"errors"
	"testing"
)

// 本组只编写断言，本批不执行测试或连接真实设备。
func claimFixture(t *testing.T) (*DB, string, string, perm.Identity) {
	t.Helper()
	db := durableRunDB(t)
	old := seedTenantCard(t, db, "claim-a", "claim-card-a", 20)
	target := seedTenantCard(t, db, "claim-b", "claim-card-b", 20)
	if err := db.EnsureDevice(context.Background(), "claim-a", old, "claim-phone", "旧设备", "model"); err != nil {
		t.Fatal(err)
	}
	actor := perm.Identity{TenantID: "claim-b", UserID: "operator", Role: perm.RoleOwner, Scope: perm.ScopeAll, PlatformAdmin: true}
	return db, old, target, actor
}

func TestClaimReadOnlyAndOrdinaryTenantCannotTransfer(t *testing.T) {
	db, _, _, actor := claimFixture(t)
	ctx := context.Background()
	status, err := db.ClaimDevice(ctx, actor, "claim-phone", false, false)
	if err != nil || !status.Transfer || status.Changed {
		t.Fatalf("只读查询: %+v %v", status, err)
	}
	var owner string
	if err := db.db.QueryRowContext(ctx, `SELECT tenant_id FROM devices WHERE id=?`, "claim-phone").Scan(&owner); err != nil || owner != "claim-a" {
		t.Fatalf("查询改变归属: %s %v", owner, err)
	}
	actor.PlatformAdmin = false
	if _, err := db.ClaimDevice(ctx, actor, "claim-phone", true, true); !errors.Is(err, ErrNotFound) {
		t.Fatalf("普通租户越权转移: %v", err)
	}
}

func TestClaimReservesOwnerAndOnlyAuthenticatedTargetActivates(t *testing.T) {
	db, old, target, actor := claimFixture(t)
	ctx := context.Background()
	status, err := db.ClaimDevice(ctx, actor, "claim-phone", true, true)
	if err != nil || !status.Changed {
		t.Fatalf("转移失败: %+v %v", status, err)
	}
	hold, err := db.DeviceHold(ctx, "claim-phone")
	if err != nil || hold.State != "provisioning" || hold.TenantID != "claim-b" {
		t.Fatalf("缺少装机屏障: %+v %v", hold, err)
	}
	if err := db.EnsureDevice(ctx, "claim-a", old, "claim-phone", "", "model"); !errors.Is(err, ErrForbidden) {
		t.Fatalf("旧卡抢回归属: %v", err)
	}
	if err := db.CheckDeviceHold(ctx, "claim-phone"); !errors.Is(err, devices.ErrDeviceHeld) {
		t.Fatalf("装机前可执行: %v", err)
	}
	if err := db.EnsureDevice(ctx, "claim-b", target, "claim-phone", "", "model"); err != nil {
		t.Fatal(err)
	}
	if _, err := db.AcquireControlLease(ctx, "claim-a", "claim-phone", "old-instance", "late-session"); !errors.Is(err, ErrForbidden) {
		t.Fatalf("转租后旧租户仍可预约控制: %v", err)
	}
	activated, err := db.DeviceHold(ctx, "claim-phone")
	if err != nil || activated.State != "released" || activated.Version <= hold.Version {
		t.Fatalf("未按版本激活: %+v %v", activated, err)
	}
}

func TestClaimDoesNotClearUncertainEffect(t *testing.T) {
	db, _, _, actor := claimFixture(t)
	ctx := context.Background()
	if _, err := db.db.ExecContext(ctx, `INSERT INTO device_execution_holds(`+holdColumns+`) VALUES(?,?,?,?,?,?,?,?,?)`, "claim-phone", "claim-a", "uncertain", 19, "unknown", "tap", "", "", 1); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ClaimDevice(ctx, actor, "claim-phone", true, true); !errors.Is(err, devices.ErrDeviceHeld) {
		t.Fatalf("转移清除了未知结果: %v", err)
	}
	h, err := db.DeviceHold(ctx, "claim-phone")
	if err != nil || h.Version != 19 || h.State != "unknown" || h.TenantID != "claim-a" {
		t.Fatalf("隔离被改写: %+v %v", h, err)
	}
}

func TestClaimQuotaFailurePreservesPreviousOwner(t *testing.T) {
	db, _, _, actor := claimFixture(t)
	ctx := context.Background()
	if _, err := db.db.ExecContext(ctx, `UPDATE tenants SET max_devices=1 WHERE id=?`, actor.TenantID); err != nil {
		t.Fatal(err)
	}
	if err := db.EnsureDevice(ctx, actor.TenantID, "", "target-full", "", "model"); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ClaimDevice(ctx, actor, "claim-phone", true, true); !errors.Is(err, ErrQuotaFull) {
		t.Fatalf("未限制目标名额: %v", err)
	}
	var owner string
	if err := db.db.QueryRowContext(ctx, `SELECT tenant_id FROM devices WHERE id=?`, "claim-phone").Scan(&owner); err != nil || owner != "claim-a" {
		t.Fatalf("失败转移破坏旧归属: %s %v", owner, err)
	}
}
