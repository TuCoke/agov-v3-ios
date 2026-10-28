package dispatch

import (
	"context"
	"errors"
	"path/filepath"
	"sync/atomic"
	"testing"

	"autogov1/v2/adapters/persistence/sqlstore"
	"autogov1/v2/core/execution"
	"autogov1/v2/core/identity/access"
)

func TestQueueJournalPreventsDuplicateExecution(t *testing.T) {
	db, err := store.Open(filepath.Join(t.TempDir(), "queue.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := db.InitRuns(context.Background()); err != nil {
		t.Fatal(err)
	}
	q := NewQueue(nil)
	q.Journal = db
	var count atomic.Int32
	q.exec = func(*Item) error { count.Add(1); return nil }
	actor := perm.Identity{TenantID: "a", Role: perm.RoleOperator, Scope: perm.ScopeAll}
	resolve := func(string) (string, string) { return "a", "sales" }
	digest := "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	first, err := q.SubmitForKey(actor, resolve, "f", []Job{{DeviceID: "phone"}}, "same", digest)
	if err != nil {
		t.Fatal(err)
	}
	waitIdle(t, q, "phone")
	second, err := q.SubmitForKey(actor, resolve, "f", []Job{{DeviceID: "phone"}}, "same", digest)
	if err != nil {
		t.Fatal(err)
	}
	if first.ID != second.ID || count.Load() != 1 {
		t.Fatal("重复提交重复执行")
	}
	runs, err := db.ListRuns(context.Background(), "a", 100)
	if err != nil || len(runs) != 1 || runs[0].State != execution.Succeeded {
		t.Fatal("执行结果未持久化", runs, err)
	}
	if _, _, err := db.CreateBatch(context.Background(), []execution.Run{{TenantID: "b", ID: "other", BatchID: "other", DeviceID: "phone"}}, "same", digest); err != nil {
		t.Fatal(err)
	}
}

type failingJournal struct {
	execution.Store
	failCreate bool
	failState  execution.State
}

func (s failingJournal) CreateBatch(ctx context.Context, runs []execution.Run, key, fingerprint string) (string, bool, error) {
	if s.failCreate {
		return "", false, errors.New("模拟创建失败")
	}
	return s.Store.CreateBatch(ctx, runs, key, fingerprint)
}

func (s failingJournal) Transition(ctx context.Context, tenant, id string, state execution.State, step int) error {
	if state == s.failState {
		return errors.New("模拟状态保存失败")
	}
	return s.Store.Transition(ctx, tenant, id, state, step)
}

func TestJournalFailureBlocksExecutionOrSuccess(t *testing.T) {
	for _, failure := range []string{"create", "claim", "finish"} {
		t.Run(failure, func(t *testing.T) {
			db, err := store.Open(filepath.Join(t.TempDir(), "failure.db"))
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			if err := db.InitRuns(context.Background()); err != nil {
				t.Fatal(err)
			}
			journal := failingJournal{Store: db, failCreate: failure == "create"}
			if failure == "claim" {
				journal.failState = execution.Running
			}
			if failure == "finish" {
				journal.failState = execution.Succeeded
			}
			q := NewQueue(nil)
			q.Journal = journal
			var executed, published atomic.Int32
			q.exec = func(*Item) error { executed.Add(1); return nil }
			q.OnDone = func(*Item) { published.Add(1) }
			actor := perm.Identity{TenantID: "a", Role: perm.RoleOperator, Scope: perm.ScopeAll}
			batch, err := q.SubmitForKey(actor, func(string) (string, string) { return "a", "" }, "f", []Job{{DeviceID: "phone"}}, "key", "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa")
			if failure == "create" {
				if err == nil || batch != nil || executed.Load() != 0 || len(q.Batches()) != 0 {
					t.Fatal("创建失败仍安排执行")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			waitIdle(t, q, "phone")
			if failure == "claim" && executed.Load() != 0 {
				t.Fatal("领取保存失败仍操作设备")
			}
			if failure == "finish" && executed.Load() != 1 {
				t.Fatal("未进入执行器")
			}
			if published.Load() != 0 || q.Batches()[0].Items[0].State != Failed {
				t.Fatal("持久失败仍登记成功")
			}
		})
	}
}

func TestJournalCancellationKeepsOrderedEvents(t *testing.T) {
	db, err := store.Open(filepath.Join(t.TempDir(), "cancel.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := db.InitRuns(context.Background()); err != nil {
		t.Fatal(err)
	}
	q := NewQueue(nil)
	q.Journal = db
	started, release := make(chan struct{}), make(chan struct{})
	var executed atomic.Int32
	q.exec = func(*Item) error {
		executed.Add(1)
		close(started)
		<-release
		return nil
	}
	actor := perm.Identity{TenantID: "a", Role: perm.RoleOperator, Scope: perm.ScopeAll}
	resolve := func(string) (string, string) { return "a", "" }
	batch, err := q.SubmitForKey(actor, resolve, "f", []Job{{DeviceID: "phone"}, {DeviceID: "phone"}}, "key", "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa")
	if err != nil {
		t.Fatal(err)
	}
	<-started
	if err := q.CancelFor(actor, resolve, batch.ID); err != nil {
		close(release)
		t.Fatal(err)
	}
	close(release)
	waitIdle(t, q, "phone")
	if executed.Load() != 1 {
		t.Fatal("排队项取消后仍执行")
	}
	for index, item := range batch.Items {
		events, err := db.RunEvents(context.Background(), "a", item.ID)
		if err != nil || len(events) == 0 || events[len(events)-1].State != execution.Canceled {
			t.Fatal("取消终态没有保存", events, err)
		}
		if index == 0 && (len(events) != 4 || events[2].State != execution.Canceling) {
			t.Fatal("取消请求事件缺失", events)
		}
		if index == 1 && len(events) != 2 {
			t.Fatal("已取消排队项进入执行状态", events)
		}
	}
}
