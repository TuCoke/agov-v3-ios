package store

import (
	"context"
	"testing"
	"time"
)

// 任务/会话结束时，它自己留下的锁必须被释放；别人的锁一条都不能动。
func TestReleaseHoldsForRunOnlyTouchesOwnRows(t *testing.T) {
	db := durableRunDB(t)
	ctx := context.Background()
	now := time.Now().UnixMilli()

	insert := func(device, tenant, token, runID, operationID, state string, at int64) {
		t.Helper()
		if _, err := db.db.Exec(`INSERT INTO device_execution_holds(`+holdColumns+`) VALUES(?,?,?,?,?,?,?,?,?)`,
			device, tenant, token, 1, state, "text", runID, operationID, at); err != nil {
			t.Fatal(err)
		}
	}
	insert("phone-a", "t1", "tok-a", "run-1", "", "unknown", now-1000)
	insert("phone-b", "t1", "tok-b", "", "op-1", "pending", now-1000)
	insert("phone-c", "t1", "tok-c", "run-other", "", "unknown", now-1000)

	// 按 run 释放：只动 phone-a
	n, err := db.ReleaseHoldsForRun(ctx, "t1", "run-1", "", "run_end")
	if err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Fatalf("按 run 释放条数 = %d，期望 1", n)
	}
	if got := holdState(t, db, "phone-a"); got != "released" {
		t.Fatalf("phone-a 状态 = %s，期望 released", got)
	}
	if got := holdState(t, db, "phone-b"); got != "pending" {
		t.Fatalf("phone-b 不该被动到，实际 %s", got)
	}
	if got := holdState(t, db, "phone-c"); got != "unknown" {
		t.Fatalf("phone-c（别的 run）不该被动到，实际 %s", got)
	}

	// 按 operation 释放：只动 phone-b
	n, err = db.ReleaseHoldsForRun(ctx, "t1", "", "op-1", "operation_end")
	if err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Fatalf("按 operation 释放条数 = %d，期望 1", n)
	}
	if got := holdState(t, db, "phone-b"); got != "released" {
		t.Fatalf("phone-b 状态 = %s，期望 released", got)
	}

	// 两个标识都为空时不许"放全部"
	n, err = db.ReleaseHoldsForRun(ctx, "t1", "", "", "guess")
	if err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("空标识释放了 %d 条，应该一条都不放", n)
	}
	if got := holdState(t, db, "phone-c"); got != "unknown" {
		t.Fatalf("phone-c 被误放，实际 %s", got)
	}
}

// 兜底回收：只收过了冷却期的 unknown，pending 和新鲜的 unknown 都不动。
func TestReapUnknownHoldsRespectsCooldown(t *testing.T) {
	db := durableRunDB(t)
	ctx := context.Background()
	now := time.Now().UnixMilli()

	insert := func(device, state string, at int64) {
		t.Helper()
		if _, err := db.db.Exec(`INSERT INTO device_execution_holds(`+holdColumns+`) VALUES(?,?,?,?,?,?,?,?,?)`,
			device, "t1", "tok-"+device, 1, state, "text", "", "", at); err != nil {
			t.Fatal(err)
		}
	}
	insert("stale-unknown", "unknown", now-5*60*1000) // 5 分钟前 → 应收
	insert("fresh-unknown", "unknown", now-10*1000)   // 10 秒前 → 不该收
	insert("stale-pending", "pending", now-5*60*1000) // pending 永远不自动收

	n, err := db.ReapUnknownHolds(ctx, 90*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Fatalf("回收条数 = %d，期望 1", n)
	}
	if got := holdState(t, db, "stale-unknown"); got != "released" {
		t.Fatalf("stale-unknown 状态 = %s，期望 released", got)
	}
	if got := holdState(t, db, "fresh-unknown"); got != "unknown" {
		t.Fatalf("fresh-unknown 被提前回收，状态 %s", got)
	}
	if got := holdState(t, db, "stale-pending"); got != "pending" {
		t.Fatalf("pending 被回收了，状态 %s（在途命令会被撞车）", got)
	}
}

func holdState(t *testing.T, db *DB, device string) string {
	t.Helper()
	var state string
	if err := db.db.QueryRow(`SELECT state FROM device_execution_holds WHERE device_id=?`, device).Scan(&state); err != nil {
		t.Fatal(err)
	}
	return state
}
