package dispatch

import (
	"context"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"autogov1/v2/adapters/persistence/sqlstore"
	"autogov1/v2/core/execution"
	"autogov1/v2/core/identity/access"
	"autogov1/v2/core/workflow/engine"
)

func TestWorkQueueJournalsCompletionWithoutPublishing(t *testing.T) {
	db, err := store.Open(filepath.Join(t.TempDir(), "work.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := db.InitRuns(context.Background()); err != nil {
		t.Fatal(err)
	}
	q := NewQueue(nil)
	q.Journal = db
	var executed, published atomic.Int32
	q.OnDone = func(*Item) { published.Add(1) }
	job := WorkJob{DeviceID: "phone", MaterialID: "material", Title: "学习", Steps: 3, Run: func(ctx context.Context, gate flows.Gate) (execution.Outcome, error) {
		executed.Add(1)
		if err := gate(1, 3); err != nil {
			return execution.Outcome{}, err
		}
		return execution.Outcome{StopReason: "finished", SuccessBy: "model"}, nil
	}}
	actor := perm.Identity{TenantID: "a", Role: perm.RoleOwner, Scope: perm.ScopeAll}
	resolve := func(string) (string, string) { return "a", "" }
	digest := "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	first, err := q.SubmitWorkForKey(actor, resolve, "学习", []WorkJob{job}, "key", digest)
	if err != nil {
		t.Fatal(err)
	}
	waitIdle(t, q, "phone")
	second, err := q.SubmitWorkForKey(actor, resolve, "学习", []WorkJob{job}, "key", digest)
	if err != nil || first.ID != second.ID || executed.Load() != 1 || published.Load() != 0 {
		t.Fatal("重复执行或错误发布", err)
	}
	runs, err := db.ListRuns(context.Background(), "a", 100)
	if err != nil || len(runs) != 1 || runs[0].State != execution.Completed || runs[0].Outcome == nil || runs[0].Outcome.SuccessBy != "model" {
		t.Fatal("结果未原样持久化", runs, err)
	}
	if q.Batches()[0].Items[0].State != Completed {
		t.Fatal("待验证状态丢失")
	}
}

func TestManualCancelStopsWorkAndPendingDeviceRequests(t *testing.T) {
	q := NewQueue(nil)
	actor := perm.Identity{TenantID: "a", Role: perm.RoleOwner, Scope: perm.ScopeAll}
	resolve := func(string) (string, string) { return "a", "" }
	started := make(chan struct{})
	var calls atomic.Int32
	work := WorkJob{DeviceID: "phone", Steps: 3, Run: func(ctx context.Context, gate flows.Gate) (execution.Outcome, error) {
		calls.Add(1)
		close(started)
		<-ctx.Done()
		return execution.Outcome{StopReason: "canceled"}, ctx.Err()
	}}
	if _, err := q.SubmitWorkForKey(actor, resolve, "学习", []WorkJob{work, work}, "key", "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"); err != nil {
		t.Fatal(err)
	}
	select {
	case <-started:
	case <-time.After(5 * time.Second):
		t.Fatal("任务未启动")
	}
	if err := q.CancelDeviceRequests(perm.Identity{TenantID: "b", Role: perm.RoleOwner, Scope: perm.ScopeAll}, resolve, "phone"); err == nil {
		t.Fatal("跨租户取消")
	}
	if err := q.CancelDeviceRequests(actor, resolve, "phone"); err != nil {
		t.Fatal(err)
	}
	waitIdle(t, q, "phone")
	if calls.Load() != 1 {
		t.Fatal("人工接管后仍执行后续项")
	}
	for _, it := range q.Batches()[0].Items {
		if it.State != Canceled {
			t.Fatal("取消状态错误", it.State)
		}
	}
}
