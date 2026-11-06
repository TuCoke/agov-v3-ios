package store

import (
	"context"
	"errors"
	"testing"

	"autogov1/v2/core/devices"
)

// 入队和执行是两种权限：预约不能绕过在途命令或未知结果的保护。
func TestPendingAllowsAdmissionButNeverExecution(t *testing.T) {
	db := durableRunDB(t)
	ctx := context.Background()
	_, err := db.db.Exec(`INSERT INTO device_execution_holds(`+holdColumns+`) VALUES(?,?,?,?,?,?,?,?,?)`, "phone", "tenant", "token", 1, "pending", "tap", "run", "op", 1)
	if err != nil {
		t.Fatal(err)
	}
	if err := db.CheckDeviceAdmission(ctx, "phone"); err != nil {
		t.Fatal("在途命令阻止排队", err)
	}
	if err := db.CheckDeviceHold(ctx, "phone"); !errors.Is(err, devices.ErrDeviceHeld) {
		t.Fatal("在途命令被绕过", err)
	}
	if _, err := db.db.Exec(`UPDATE device_execution_holds SET state='unknown' WHERE device_id='phone'`); err != nil {
		t.Fatal(err)
	}
	if err := db.CheckDeviceAdmission(ctx, "phone"); !errors.Is(err, devices.ErrDeviceHeld) {
		t.Fatal("未知结果仍允许预约", err)
	}
}
